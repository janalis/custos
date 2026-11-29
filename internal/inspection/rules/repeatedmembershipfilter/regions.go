package repeatedmembershipfilter

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func checkRegion(ctx *analysis.Context, call *syntax.FuncCall) {
	if filter, _ := semanticquery.GlobalCall(ctx, call, "array_filter"); filter != nil {
		checkArrow(ctx, filter)
		return
	}
	loop := filterLoopCandidate(ctx, call)
	if loop == nil {
		return
	}
	var fixes []diagnostic.Fix
	if fix, ok := semanticquery.MembershipLoopIndexFix(ctx, loop, call, message, func(site *syntax.FuncCall) bool { return filterLoopCandidate(ctx, site) == loop }); ok {
		fixes = append(fixes, fix)
	}
	ctx.ReportNode(call, message, fixes...)
}

func filterLoopCandidate(ctx *analysis.Context, call *syntax.FuncCall) *syntax.Foreach {
	args := semanticquery.StrictMembershipArguments(ctx, call)
	if len(args) != 3 || !ctx.TypeOf(args[1].Value).IsArrayLike() {
		return nil
	}
	var loop *syntax.Foreach
	for p := call.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if x, ok := p.(*syntax.Foreach); ok {
			loop = x
			break
		}
	}
	if loop == nil || loop.ByRef {
		return nil
	}
	for p := loop.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.Case:
			return nil
		}
	}

	// The original canonical function dispatch owns its existing finding/fix.
	if fn, ok := syntax.EnclosingFuncLike(loop).(*syntax.Function); ok {
		if old, _, yes := recognize(ctx, fn); yes && old == loop {
			return nil
		}
	}
	cond := syntax.Node(call)
	if unary, ok := call.Parent().(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		cond = unary
	}
	test, ok := cond.Parent().(*syntax.If)
	if !ok || test.Cond != cond || len(test.ElseIfs) != 0 || test.Else != nil {
		return nil
	}
	addition := assignment(sole(test.Body))
	if addition == nil || variable(addition.Value) != variable(loop.Value) {
		return nil
	}
	dst, ok := addition.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || variable(dst.Var) == "" {
		return nil
	}
	hay := variable(args[1].Value)
	if hay == "" || hay == variable(loop.Value) || hay == variable(loop.Key) || hay == variable(loop.Expr) || hay == variable(dst.Var) {
		return nil
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, args[1].Value, nil) {
		return nil
	}
	if semanticquery.MembershipFixedLocalList(ctx, loop, args[1].Value) {
		return nil
	}
	return loop
}

func checkArrow(ctx *analysis.Context, filter *syntax.FuncCall) {
	outer := astquery.WrittenArguments(filter.Args)
	if len(outer) != 2 {
		return
	}
	for _, arg := range outer {
		if arg.Name != nil || arg.Unpack || arg.ByRef {
			return
		}
	}
	callback := outer[1].Value
	params := syntax.FuncLikeParams(callback)
	if len(params) != 1 || params[0].Var == nil || params[0].ByRef {
		return
	}
	var expr syntax.Expr
	switch fn := callback.(type) {
	case *syntax.ArrowFunction:
		if fn.ByRef {
			return
		}
		expr = fn.Expr
	case *syntax.Closure:
		if fn.ByRef || fn.Body == nil {
			return
		}
		ret, ok := sole(fn.Body).(*syntax.Return)
		if !ok || ret.Expr == nil {
			return
		}
		expr = ret.Expr
	}
	if unary, ok := expr.(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		expr = unary.Expr
	}
	member, ok := expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	args := semanticquery.StrictMembershipArguments(ctx, member)
	if len(args) != 3 || variable(args[1].Value) == "" || !ctx.TypeOf(args[1].Value).IsArrayLike() {
		return
	}
	for parent := filter.Parent(); parent != nil && !syntax.IsFuncLike(parent); parent = parent.Parent() {
		if statement, ok := parent.(syntax.Stmt); ok {
			if semanticquery.MembershipFixedLocalList(ctx, statement, args[1].Value) {
				return
			}
			break
		}
	}
	var fixes []diagnostic.Fix
	if fix, ok := membershipFilterIndexFix(ctx, filter, callback, member); ok {
		fixes = append(fixes, fix)
	}
	ctx.ReportNode(member, message, fixes...)
}

// membershipFilterIndexFix indexes a directly captured haystack while retaining
// array_filter's callback order, result keys, and original predicate evaluation.
func membershipFilterIndexFix(ctx *analysis.Context, filter *syntax.FuncCall, callback syntax.Node, member *syntax.FuncCall) (diagnostic.Fix, bool) {
	args := semanticquery.StrictMembershipArguments(ctx, member)
	outer := astquery.WrittenArguments(filter.Args)
	if semanticquery.MembershipSourceLineSensitive(ctx.File) || hasDeclare(ctx.File) || ctx.PHP.Below(phpversion.PHP80) || len(args) != 3 || len(outer) != 2 || len(syntax.FuncLikeParams(callback)) != 1 || astquery.HasComment(ctx.File, filter.Span()) {
		return diagnostic.Fix{}, false
	}
	param := syntax.FuncLikeParams(callback)[0]
	hay, ok := args[1].Value.(*syntax.Variable)
	if !ok || !membershipCaptureDefined(ctx, filter, hay) || param.Var == nil || param.ByRef || param.Variadic || param.Default != nil || param.Var.Name == hay.Name || syntax.Superglobal(hay.Name) {
		return diagnostic.Fix{}, false
	}
	valid := true
	syntax.Inspect(args[0].Value, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && (v.NameExpr != nil || (v.Name != hay.Name && v.Name != param.Var.Name)) {
			valid = false
		}
		switch n.(type) {
		case *syntax.Assign, *syntax.IncDec, *syntax.Yield, *syntax.Eval, *syntax.Include, *syntax.Closure, *syntax.ArrowFunction:
			valid = false
		}
		if call, ok := n.(*syntax.FuncCall); ok {
			name, static := call.Name.(*syntax.Name)
			if !static {
				valid = false
			} else {
				switch strings.ToLower(strings.TrimPrefix(name.Value, "\\")) {
				case "get_defined_vars", "compact", "extract", "parse_str", "mb_parse_str":
					valid = false
				}
			}
		}
		return valid
	})
	// A callback must not mutate the captured haystack through a needle argument.
	syntax.Inspect(args[0].Value, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && v.Name == hay.Name {
			valid = false
		}
		return valid
	})
	if !valid {
		return diagnostic.Fix{}, false
	}
	source := func(n syntax.Node) string { return string(ctx.File.Src[n.Span().Start:n.Span().End]) }
	p := semanticquery.MembershipIndexPrefix(ctx, callback, filter.Span().Start)
	build, match := semanticquery.MembershipIndexHelpers(p)
	replacement := p + "Match(" + source(args[0].Value) + ", " + source(args[1].Value) + ", " + p + "State)"
	textCallback := source(callback)
	lo, hi := member.Span().Start-callback.Span().Start, member.Span().End-callback.Span().Start
	textCallback = textCallback[:lo] + replacement + textCallback[hi:]
	if closure, ok := callback.(*syntax.Closure); ok {
		if len(closure.Uses) != 1 || closure.Uses[0].ByRef || closure.Uses[0].Var.Name != hay.Name {
			return diagnostic.Fix{}, false
		}
		at := closure.Uses[0].Span().End - callback.Span().Start
		textCallback = textCallback[:at] + ", " + p + "Match, " + p + "State" + textCallback[at:]
	}
	factory := "(function (" + source(hay) + ") {\n" + build + match + p + "State = " + p + "Build(" + source(hay) + ");\nreturn " + textCallback + ";\n})(" + source(hay) + ")"
	original := source(filter)
	start, end := callback.Span().Start-filter.Span().Start, callback.Span().End-filter.Span().Start
	text := original[:start] + factory + original[end:]

	return diagnostic.Fix{Title: "Index the captured membership array", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: filter.Span(), NewText: text}} }}, true
}

// A PHPDoc type does not prove an implicit arrow capture was initialized.
func membershipCaptureDefined(ctx *analysis.Context, at syntax.Node, hay *syntax.Variable) bool {
	scope := syntax.EnclosingFuncLike(at)
	if scope == nil {
		return false
	}
	facts := ctx.Shared(captureFactsKey{scope}, func() any {
		facts := &captureFacts{accesses: flowquery.VarAccessesByName(ctx.File, scope)}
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
	}).(*captureFacts)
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
	defs, entry := flowquery.ReachingAssignmentsIn(ctx.File, scope, at, hay.Name)
	if !entry && len(defs) > 0 {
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
	captureFactsKey struct{ scope syntax.Node }
	captureFacts    struct {
		accesses map[string][]flowquery.VarAccess
		barriers []uint32
	}
)
