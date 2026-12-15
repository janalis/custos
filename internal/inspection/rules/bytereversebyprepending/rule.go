// Package bytereversebyprepending implements the native ByteReverseByPrepending inspection.
package bytereversebyprepending

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Reverse the bytes directly: O(n²) prefix copying becomes O(n) time."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "ByteReverseByPrepending" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "string") {
		return
	}
	input := p.Var.Name
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Literal)
	if output == "" || output == input || syntax.Superglobal(output) || syntax.Superglobal(input) || !ok || empty.LitKind != syntax.LitString || (empty.Raw != "''" && empty.Raw != "\"\"") {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	counter, ok := loop.Init[0].(*syntax.Assign)
	if !ok || counter.ByRef || counter.Op.Kind != syntax.TEqual {
		return
	}
	index := astquery.BareVariableName(counter.Var)
	zero, ok := counter.Value.(*syntax.Literal)
	if index == "" || index == input || index == output || syntax.Superglobal(index) || !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || astquery.BareVariableName(condition.Left) != index {
		return
	}
	call, ok := condition.Right.(*syntax.FuncCall)
	if !ok {
		return
	}
	global, _ := semanticquery.GlobalCall(ctx, call, "strlen")
	if global == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || astquery.BareVariableName(arg.Value) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return
	}
	append := astquery.PlainAssignStmt(astquery.SoleStatement(loop.Body))
	if append == nil || astquery.BareVariableName(append.Var) != output {
		return
	}
	concat, ok := append.Value.(*syntax.Binary)
	if !ok || concat.Op.Kind != syntax.TDot || astquery.BareVariableName(concat.Right) != output {
		return
	}
	byte, ok := concat.Left.(*syntax.ArrayDimFetch)
	if !ok || byte.Curly || astquery.BareVariableName(byte.Var) != input || astquery.BareVariableName(byte.Dim) != index {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || astquery.DeclaresTicks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(fn, input)}
	}
	ctx.ReportNode(loop, message, fixes...)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func optimize(fn *syntax.Function, input string) diagnostic.Fix {
	replacement := "{\n    return \\strrev($" + input + ");\n}"
	return diagnostic.Fix{Title: "Reverse the bytes directly", Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
