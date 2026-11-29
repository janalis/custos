// Package repeatedsetcontainmentscan implements the native RepeatedSetContainmentScan inspection.
package repeatedsetcontainmentscan

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Index strict membership once: repeated scans can become expected O(n+m) set containment checks."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedSetContainmentScan" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 2 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
			return
		}
	}
	input, haystack := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if input == haystack || syntax.Superglobal(input) || syntax.Superglobal(haystack) {
		return
	}
	loop, ok := fn.Body.Stmts[0].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != input {
		return
	}
	item := variable(loop.Value)
	if item == "" || item == input || item == haystack || syntax.Superglobal(item) {
		return
	}
	test, ok := single(loop.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	not, ok := test.Cond.(*syntax.Unary)
	if !ok || not.Op.Kind != syntax.TExclaim {
		return
	}
	call, ok := not.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	native, _ := semanticquery.GlobalCall(ctx, call, "in_array")
	if native == nil || call.Args == nil || len(call.Args.Args) != 3 {
		return
	}
	var args [3]syntax.Expr
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || arg.Value == nil {
			return
		}
		args[index] = arg.Value
	}
	if variable(args[0]) != item || variable(args[1]) != haystack || !truth(ctx, args[2], "true") {
		return
	}
	miss, ok := single(test.Body).(*syntax.Return)
	if !ok || !truth(ctx, miss.Expr, "false") {
		return
	}
	ret, ok := fn.Body.Stmts[1].(*syntax.Return)
	if !ok || !truth(ctx, ret.Expr, "true") {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || ticks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(ctx, fn, input, haystack)}
	}
	ctx.ReportNode(loop, message, fixes...)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func single(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func truth(ctx *analysis.Context, e syntax.Expr, value string) bool {
	v, ok := e.(*syntax.ConstFetch)
	return ok && strings.EqualFold(text(ctx, v), value)
}

type ticksKey struct{}

func ticks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func optimize(ctx *analysis.Context, fn *syntax.Function, input, haystack string) diagnostic.Fix {
	const base = "__custosContainment"
	suffixes := []string{"Key", "Value", "TypedKey", "Seen"}
	used := map[string]bool{}
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			used[v.Name] = true
		}
		return true
	})
	prefix := base
	for candidate := 1; ; candidate++ {
		free := true
		for _, suffix := range suffixes {
			if used[prefix+suffix] {
				free = false
				break
			}
		}
		if free {
			break
		}
		prefix = fmt.Sprintf("%s%d", base, candidate)
	}
	p := "$" + prefix
	body := text(ctx, fn.Body)
	cleanup := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		cleanup = append(cleanup, p+suffix)
	}
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + body[1:len(body)-1]
	template := `{
if (@NEEDLES@ === array()) {return true;}
foreach (@NEEDLES@ as @PREFIX@Key => @PREFIX@Value) {
if ((!\is_int(@PREFIX@Value) && !\is_string(@PREFIX@Value)) || \ReflectionReference::fromArrayElement(@NEEDLES@, @PREFIX@Key) !== null) {@FALLBACK@}
}
unset(@PREFIX@Key, @PREFIX@Value);
@PREFIX@Seen = array();
foreach (@HAYSTACK@ as @PREFIX@Key => @PREFIX@Value) {
if ((!\is_int(@PREFIX@Value) && !\is_string(@PREFIX@Value)) || \ReflectionReference::fromArrayElement(@HAYSTACK@, @PREFIX@Key) !== null) {@FALLBACK@}
@PREFIX@TypedKey = (\is_int(@PREFIX@Value) ? 'i:' : 's:') . @PREFIX@Value;
@PREFIX@Seen[@PREFIX@TypedKey] = true;
}
unset(@PREFIX@Key, @PREFIX@Value);
foreach (@NEEDLES@ as @PREFIX@Value) {
@PREFIX@TypedKey = (\is_int(@PREFIX@Value) ? 'i:' : 's:') . @PREFIX@Value;
if (!isset(@PREFIX@Seen[@PREFIX@TypedKey])) {return false;}
}
return true;
}`
	replacement := strings.NewReplacer("@NEEDLES@", "$"+input, "@HAYSTACK@", "$"+haystack, "@PREFIX@", p, "@FALLBACK@", fallback).Replace(template)
	return diagnostic.Fix{Title: "Index strict set membership (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
