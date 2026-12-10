package semanticquery

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// MembershipLoopIndexFix preserves the loop and replaces only the predicate.
// Its private state retains scalar keys, never the source array or its cells.
func MembershipLoopIndexFix(ctx *analysis.Context, loop syntax.Node, call *syntax.FuncCall, message string, eligible func(*syntax.FuncCall) bool) (diagnostic.Fix, bool) {
	ruleID := ctx.RuleID()
	// Prepare immutable suppression data during serial analysis, before lazy
	// edit requests may run concurrently. Eligibility is decided after analysis.
	ctx.Suppressed(ruleID, call.Span(), message)
	group := ctx.Shared(membershipGroupKey{loop, ruleID}, func() any {
		result := &membershipGroup{sites: map[*syntax.FuncCall]bool{}}
		var candidates []membershipCandidate
		root := loop
		if foreach, ok := loop.(*syntax.Foreach); ok {
			root = foreach.Body
		}
		syntax.Inspect(root, func(n syntax.Node) bool {
			if n != root {
				switch n.(type) {
				case *syntax.Foreach, *syntax.For, *syntax.While, *syntax.DoWhile:
					return false
				}
				if syntax.IsFuncLike(n) {
					return false
				}
			}
			site, ok := n.(*syntax.FuncCall)
			if !ok {
				return true
			}
			if !eligible(site) {
				return true
			}
			if fix, ok := membershipLoopSiteFix(ctx, loop, site); ok {
				edits := fix.Edits()
				candidates = append(candidates, membershipCandidate{site, edits})
				result.sites[site] = true
				return false
			}
			return true
		})
		result.fix = diagnostic.Fix{Title: "Index membership without changing loop evaluation", Risky: true, Edits: func() []diagnostic.TextEdit {
			// Baseline ordinals depend on all earlier findings, which are only
			// complete after analysis. Never inspect future-site suppression
			// while the first site is still being checked.
			var before, after strings.Builder
			var replacements []diagnostic.TextEdit
			for _, candidate := range candidates {
				if ctx.Suppressed(ruleID, candidate.call.Span(), message) {
					continue
				}
				before.WriteString(candidate.edits[0].NewText)
				replacements = append(replacements, candidate.edits[1])
				after.WriteString(candidate.edits[2].NewText)
			}
			if len(replacements) == 0 {
				return nil
			}
			out := []diagnostic.TextEdit{{Span: syntax.Span{Start: loop.Span().Start, End: loop.Span().Start}, NewText: before.String()}}
			out = append(out, replacements...)
			return append(out, diagnostic.TextEdit{Span: syntax.Span{Start: loop.Span().End, End: loop.Span().End}, NewText: after.String()})
		}}
		return result
	}).(*membershipGroup)
	return group.fix, group.sites[call]
}

type (
	membershipCandidate struct {
		call  *syntax.FuncCall
		edits []diagnostic.TextEdit
	}
	membershipGroupKey struct {
		loop syntax.Node
		rule string
	}
	membershipGroup struct {
		fix   diagnostic.Fix
		sites map[*syntax.FuncCall]bool
	}
)

func membershipLoopSiteFix(ctx *analysis.Context, loop syntax.Node, call *syntax.FuncCall) (diagnostic.Fix, bool) {
	args := StrictMembershipArguments(ctx, call)
	if MembershipSourceLineSensitive(ctx.File) || ctx.PHP.Below(phpversion.PHP80) || len(args) != 3 || !LoopInvariantLocalExcept(ctx, loop, args[1].Value, LoopContentStable, call) || astquery.HasComment(ctx.File, call.Span()) {
		return diagnostic.Fix{}, false
	}
	hay, ok := args[1].Value.(*syntax.Variable)
	if !ok || !MembershipHaystackDefined(ctx, loop, hay) {
		return diagnostic.Fix{}, false
	}
	invalid := false
	syntax.Inspect(args[0].Value, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && v.Name == hay.Name {
			invalid = true
		}
		return !invalid
	})
	scope := syntax.EnclosingVariableScopeIn(ctx.File, loop)
	if invalid || scope == nil {
		return diagnostic.Fix{}, false
	}
	// Inserting statements requires a braced statement list.
	if _, ok := loop.Parent().(*syntax.Block); !ok {
		return diagnostic.Fix{}, false
	}
	p := MembershipIndexPrefix(ctx, scope, call.Span().Start)
	build, match := MembershipIndexHelpers(p)
	before := p + "State = null;\n" + build + match
	source := func(n syntax.Node) string { return string(ctx.File.Src[n.Span().Start:n.Span().End]) }
	replacement := p + "Match(" + source(args[0].Value) + ", " + source(args[1].Value) + ", (" + p + "State ??= " + p + "Build(" + source(args[1].Value) + ")))"
	return diagnostic.Fix{Title: "Index membership without changing loop evaluation", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{
			{Span: syntax.Span{Start: loop.Span().Start, End: loop.Span().Start}, NewText: before},
			{Span: call.Span(), NewText: replacement},
			{Span: syntax.Span{Start: loop.Span().End, End: loop.Span().End}, NewText: "\nunset(" + p + "State, " + p + "Build, " + p + "Match);"},
		}
	}}, true
}

type membershipNamesKey struct{ scope syntax.Node }

// MembershipIndexPrefix selects collision-free private names for index adapters.
func MembershipIndexPrefix(ctx *analysis.Context, scope syntax.Node, site uint32) string {
	names := ctx.Shared(membershipNamesKey{scope}, func() any {
		out := map[string]bool{}
		syntax.Inspect(scope, func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok {
				out[v.Name] = true
			}
			return true
		})
		return out
	}).(map[string]bool)
	for i := 0; ; i++ {
		stem := "__custosMembership" + strconv.FormatUint(uint64(site), 10) + "_" + strconv.Itoa(i)
		found := false
		for _, s := range []string{"Items", "State", "Build", "Match", "Values", "Key", "Value", "Index", "Needle"} {
			if names[stem+s] {
				found = true
			}
		}
		if !found {
			return "$" + stem
		}
	}
}

// MembershipIndexHelpers renders shared scalar-only index builder and matcher closures.
func MembershipIndexHelpers(p string) (string, string) {
	build := `@P@Build = static function (@P@Values) {
if (!\is_array(@P@Values)) {return array(false, array());}
@P@Index = array();
foreach (@P@Values as @P@Key => @P@Value) {
if ((!\is_int(@P@Value) && !\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@P@Values, @P@Key) !== null) {return array(false, array());}
@P@Index[(\is_int(@P@Value) ? 'i:' : 's:') . @P@Value] = true;
}
return array(true, @P@Index);
};
`
	match := `@P@Match = static function (@P@Needle, @P@Values, @P@State) {
if (!@P@State[0] || (!\is_int(@P@Needle) && !\is_string(@P@Needle))) {return \in_array(@P@Needle, @P@Values, true);}
return isset(@P@State[1][(\is_int(@P@Needle) ? 'i:' : 's:') . @P@Needle]);
};
`
	return strings.ReplaceAll(build, "@P@", p), strings.ReplaceAll(match, "@P@", p)
}

// StrictMembershipArguments accepts the positional, strict builtin form only.
func StrictMembershipArguments(ctx *analysis.Context, call *syntax.FuncCall) []*syntax.Arg {
	native, _ := GlobalCall(ctx, call, "in_array")
	if native == nil {
		return nil
	}
	args := astquery.WrittenArguments(native.Args)
	if len(args) != 3 {
		return nil
	}
	for _, arg := range args {
		if arg.Name != nil || arg.ByRef || arg.Unpack {
			return nil
		}
	}
	strict, ok := args[2].Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(string(ctx.File.Src[strict.Span().Start:strict.Span().End]), "true") {
		return nil
	}
	return args
}

// MembershipFixedLocalList identifies a literal-sized haystack initialized
// immediately before the repeated region. Its search dimension is bounded by
// the source text, so it does not establish an asymptotic indexing benefit.
func MembershipFixedLocalList(ctx *analysis.Context, region syntax.Stmt, hay syntax.Expr) bool {
	variable, ok := hay.(*syntax.Variable)
	if !ok {
		return false
	}
	previous, ok := astquery.PrevStmtNoDoc(ctx.File, region)
	if !ok {
		return false
	}
	statement, ok := previous.(*syntax.ExprStmt)
	if !ok {
		return false
	}
	assignment, ok := statement.Expr.(*syntax.Assign)
	if !ok || assignment.ByRef || assignment.Op.Kind != syntax.TEqual {
		return false
	}
	target, ok := assignment.Var.(*syntax.Variable)
	if !ok || target.Name != variable.Name {
		return false
	}
	values, ok := assignment.Value.(*syntax.Array)
	if !ok {
		return false
	}
	for _, item := range values.Items {
		if item == nil || item.Unpack {
			return false
		}
	}
	return true
}

type membershipLineKey struct{}

// MembershipSourceLineSensitive rejects newline-changing rewrites in a file
// whose explicit line constants would consequently produce different values.
func MembershipSourceLineSensitive(file *syntax.File) bool {
	return file.Memo(membershipLineKey{}, func() any {
		for _, token := range file.Tokens {
			if token.Kind == syntax.TLine {
				return true
			}
		}
		return false
	}).(bool)
}

// MembershipHaystackDefined reports whether hay holds a value on every path
// to at: written on each, a parameter, or a closure use. A PHPDoc type proves
// neither an implicit arrow capture nor a loop's haystack was initialized, and
// an adapter that reads an undefined haystack twice warns twice.
func MembershipHaystackDefined(ctx *analysis.Context, at syntax.Node, hay *syntax.Variable) bool {
	scope := syntax.EnclosingVariableScopeIn(ctx.File, at)
	if scope == nil {
		return false
	}
	facts := ctx.Shared(haystackFactsKey{scope}, func() any {
		facts := &haystackFacts{accesses: flowquery.VarAccessesByName(ctx.File, scope)}
		syntax.Inspect(scope, func(n syntax.Node) bool {
			if n != scope && syntax.IsVariableScope(n) {
				return false
			}
			switch node := n.(type) {
			case *syntax.Eval, *syntax.Include:
				facts.barriers = append(facts.barriers, n.Span().Start)
			case *syntax.Variable:
				if node.NameExpr != nil {
					facts.barriers = append(facts.barriers, n.Span().Start)
				}
			}
			return true
		})
		return facts
	}).(*haystackFacts)
	for _, position := range facts.barriers {
		if position < at.Span().Start {
			return false
		}
	}
	for _, access := range facts.accesses[hay.Name] {
		if _, unset := access.By.(*syntax.Unset); unset && access.Write && access.Var.Span().Start < at.Span().Start {
			return false
		}
	}
	// A write on every path to at, such as an assignment or the binding of an
	// enclosing foreach, leaves a value: unset was excluded above.
	if _, entry := flowquery.ReachingAssignmentsIn(ctx.File, scope, at, hay.Name); !entry {
		return true
	}
	for _, param := range syntax.FuncLikeParams(scope) {
		if param.Var != nil && param.Var.Name == hay.Name {
			return true
		}
	}
	if closure, ok := scope.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.Var.Name == hay.Name {
				return true
			}
		}
	}
	return false
}

type (
	haystackFactsKey struct{ scope syntax.Node }
	haystackFacts    struct {
		accesses map[string][]flowquery.VarAccess
		barriers []uint32
	}
)
