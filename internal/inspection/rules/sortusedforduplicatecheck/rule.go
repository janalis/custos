// Package sortusedforduplicatecheck implements the native SortUsedForDuplicateCheck inspection.
package sortusedforduplicatecheck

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

const message = "Track seen integers: sorting for duplicates can become expected O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForDuplicateCheck" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
		return
	}
	input := p.Var.Name
	if syntax.Superglobal(input) {
		return
	}
	statement, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := statement.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	global, _ := semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if global == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || variable(arg.Value) != input {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || !one(init.Value) {
		return
	}
	index := variable(init.Var)
	if index == "" || index == input || syntax.Superglobal(index) {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || variable(condition.Left) != index {
		return
	}
	count, ok := condition.Right.(*syntax.FuncCall)
	if !ok {
		return
	}
	native, _ := semanticquery.GlobalCall(ctx, count, "count")
	if native == nil || count.Args == nil || len(count.Args.Args) != 1 {
		return
	}
	countArg, ok := count.Args.Args[0].(*syntax.Arg)
	if !ok || countArg.Name != nil || countArg.ByRef || countArg.Unpack || variable(countArg.Value) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return
	}
	test, ok := single(loop.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	equal, ok := test.Cond.(*syntax.Binary)
	if !ok || equal.Op.Kind != syntax.TIsIdentical {
		return
	}
	if _, _, ok := astquery.Operands(equal, func(first, second syntax.Expr) bool {
		return cell(first, input, index, false) && cell(second, input, index, true)
	}); !ok {
		return
	}
	hit, ok := single(test.Body).(*syntax.Return)
	if !ok || !truth(ctx, hit.Expr, "true") {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || !truth(ctx, ret.Expr, "false") {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || ticks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(ctx, fn, input)}
	}
	ctx.ReportNode(call, message, fixes...)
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

func one(e syntax.Expr) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == "1"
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

func cell(e syntax.Expr, input, index string, previous bool) bool {
	c, ok := e.(*syntax.ArrayDimFetch)
	if !ok || c.Curly || variable(c.Var) != input {
		return false
	}
	if !previous {
		return variable(c.Dim) == index
	}
	b, ok := c.Dim.(*syntax.Binary)
	return ok && b.Op.Kind == syntax.TMinus && variable(b.Left) == index && one(b.Right)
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

func optimize(ctx *analysis.Context, fn *syntax.Function, input string) diagnostic.Fix {
	const base = "__custosDuplicate"
	suffixes := []string{"Key", "Value", "Seen", "Duplicate"}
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
@PREFIX@Seen = array();
@PREFIX@Duplicate = false;
foreach (@INPUT@ as @PREFIX@Key => @PREFIX@Value) {
if (!\is_int(@PREFIX@Value) || \ReflectionReference::fromArrayElement(@INPUT@, @PREFIX@Key) !== null) {@FALLBACK@}
if (isset(@PREFIX@Seen[@PREFIX@Value])) {@PREFIX@Duplicate = true;}
@PREFIX@Seen[@PREFIX@Value] = true;
}
return @PREFIX@Duplicate;
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@PREFIX@", p, "@FALLBACK@", fallback).Replace(template)
	return diagnostic.Fix{Title: "Track seen integer values (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
