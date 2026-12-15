// Package repeatedwindowbitwisexor implements the native RepeatedWindowBitwiseXor inspection.
package repeatedwindowbitwisexor

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Maintain a rolling window XOR: repeated slicing and XOR can become O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the window-XOR inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedWindowBitwiseXor" }
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}
func (rule) Semantic() {}

func literal(e syntax.Expr, raw string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := astquery.FunctionParts(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	p := params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	widthParam := params[1]
	if widthParam.ByRef || widthParam.Variadic || widthParam.Default != nil || widthParam.Var == nil {
		return
	}
	widthType, ok := widthParam.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(widthType.Value, "int") {
		return
	}
	width := widthParam.Var.Name
	input := p.Var.Name
	if input == "" || width == "" || input == "this" || width == "this" || superglobal(input) || superglobal(width) || width == input {
		return
	}
	init := astquery.PlainAssignStmt(body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == "this" || out == input || out == width || superglobal(out) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start, ok := loop.Init[0].(*syntax.Assign)
	if !ok || start.ByRef || start.Op.Kind != syntax.TEqual || !literal(start.Value, "0") {
		return
	}
	counter := astquery.BareVariableName(start.Var)
	if counter == "" || counter == "this" || counter == input || counter == out || counter == width || superglobal(counter) {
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
	window, ok := loop.Body.(*syntax.Block)
	if !ok || len(window.Stmts) != 3 {
		return
	}
	zero := astquery.PlainAssignStmt(window.Stmts[0])
	if zero == nil || !literal(zero.Value, "0") {
		return
	}
	mask := astquery.BareVariableName(zero.Var)
	if mask == "" || mask == "this" || superglobal(mask) || mask == input || mask == width || mask == out || mask == counter {
		return
	}
	inner, ok := window.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	slice := semanticquery.GlobalCallArgs(ctx, inner.Expr, "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != input || astquery.BareVariableName(slice[1]) != counter || astquery.BareVariableName(slice[2]) != width {
		return
	}
	value := astquery.BareVariableName(inner.Value)
	if value == "" || value == "this" || superglobal(value) || value == input || value == width || value == out || value == counter || value == mask {
		return
	}
	statement, ok := astquery.SoleStatement(inner.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	update, ok := statement.Expr.(*syntax.Assign)
	if !ok || update.ByRef || update.Op.Kind != syntax.TXorEqual || astquery.BareVariableName(update.Var) != mask || astquery.BareVariableName(update.Value) != value {
		return
	}
	appendExpr := astquery.PlainAssignStmt(window.Stmts[2])
	if appendExpr == nil || astquery.BareVariableName(appendExpr.Value) != mask {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{input, width, out, counter, mask, value} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(loop, message)
}

func superglobal(name string) bool { return syntax.Superglobal(name) }
