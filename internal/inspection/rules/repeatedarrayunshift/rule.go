// Package repeatedarrayunshift implements the native RepeatedArrayUnshift inspection.
package repeatedarrayunshift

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

const message = "Reverse the array values directly: O(n²) repeated prepending becomes O(n) for a scalar array."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedArrayUnshift" }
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
	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || output == input || syntax.Superglobal(output) || syntax.Superglobal(input) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != input {
		return
	}
	item := variable(loop.Value)
	if item == "" || item == input || item == output || syntax.Superglobal(item) {
		return
	}
	statement, ok := single(loop.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := statement.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	global, _ := semanticquery.GlobalCall(ctx, call, "array_unshift")
	if global == nil || call.Args == nil || len(call.Args.Args) != 2 {
		return
	}
	first, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || first.Name != nil || first.ByRef || first.Unpack || variable(first.Value) != output {
		return
	}
	second, ok := call.Args.Args[1].(*syntax.Arg)
	if !ok || second.Name != nil || second.ByRef || second.Unpack || variable(second.Value) != item {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || ticks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(ctx, fn, input)}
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

func assignment(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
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
	prefix := "__custos"
	for strings.Contains(text(ctx, fn), "$"+prefix) {
		prefix += "_"
	}
	p := "$" + prefix
	src := ctx.File.Src
	stmts := fn.Body.Stmts
	outer := astquery.LineIndent(src, fn.Span().Start)
	in := astquery.LineIndent(src, stmts[0].Span().Start)
	step := astquery.StepIndent(ctx.File, stmts[0], in)
	if !strings.HasPrefix(in, outer) || len(in) == len(outer) {
		in = outer + step
	}
	fallback := astquery.Reindent(ctx.File, syntax.Span{Start: stmts[0].Span().Start, End: stmts[2].Span().End}, in+step+step)
	replacement := fmt.Sprintf("{\n%sforeach ($%s as %sKey => %sValue) {\n%s%sif (!\\is_scalar(%sValue ?? 0) || \\ReflectionReference::fromArrayElement($%s, %sKey) !== null) {\n%s%s%sunset(%sKey, %sValue);\n%s%s%s%s\n%s%s}\n%s}\n\n%sreturn \\array_reverse(\\array_values($%s));\n%s}",
		in, input, p, p,
		in, step, p, input, p,
		in, step, step, p, p,
		in, step, step, fallback,
		in, step,
		in,
		in, input,
		outer)
	return diagnostic.Fix{Title: "Reverse array values directly (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
