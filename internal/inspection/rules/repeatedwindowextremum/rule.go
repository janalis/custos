// Package repeatedwindowextremum implements the native RepeatedWindowExtremum inspection.
package repeatedwindowextremum

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Maintain a monotonic window queue: O(n*w) repeated slicing and extremum scans can become amortized O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the window-extremum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedWindowExtremum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}

func literal(e syntax.Expr, raw string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	widthParam := fn.Params[1]
	if widthParam.ByRef || widthParam.Variadic || widthParam.Default != nil || widthParam.Var == nil {
		return
	}
	widthType, ok := widthParam.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(widthType.Value, "int") {
		return
	}
	width := widthParam.Var.Name
	input := p.Var.Name
	if superglobal(input) || superglobal(width) || width == input {
		return
	}
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == input || out == width || superglobal(out) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start, ok := loop.Init[0].(*syntax.Assign)
	if !ok || start.ByRef || start.Op.Kind != syntax.TEqual || !literal(start.Value, "0") {
		return
	}
	counter := astquery.BareVariableName(start.Var)
	if counter == "" || counter == input || counter == out || counter == width || superglobal(counter) {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || astquery.BareVariableName(condition.Left) != counter {
		return
	}
	bound, ok := condition.Right.(*syntax.Binary)
	if !ok || bound.Op.Kind != syntax.TMinus || astquery.BareVariableName(bound.Right) != width {
		return
	}
	count := semanticquery.GlobalCallArgs(ctx, bound.Left, "count", 1)
	if len(count) != 1 || astquery.BareVariableName(count[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != counter {
		return
	}
	appendExpr := astquery.PlainAssignStmt(astquery.SoleStatement(loop.Body))
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	extCall, ok := appendExpr.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	extCall, _ = semanticquery.GlobalCall(ctx, extCall, "min", "max")
	if extCall == nil {
		return
	}
	operation := "min"
	if maximum, _ := semanticquery.GlobalCall(ctx, extCall, "max"); maximum != nil {
		operation = "max"
	}
	sum := semanticquery.GlobalCallArgs(ctx, appendExpr.Value, operation, 1)
	if len(sum) != 1 {
		return
	}
	slice := semanticquery.GlobalCallArgs(ctx, sum[0], "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != input || astquery.BareVariableName(slice[1]) != counter || astquery.BareVariableName(slice[2]) != width {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message)
}

func superglobal(name string) bool { return syntax.Superglobal(name) }
