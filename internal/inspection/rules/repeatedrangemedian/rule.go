// Package repeatedrangemedian implements the native RepeatedRangeMedian inspection.
package repeatedrangemedian

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index repeated range middle ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space."

type rule struct{}

// New constructs the rolling middle-rank inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeMedian" }
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}
func (rule) Semantic()         {}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := astquery.FunctionParts(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if !ok || !strings.EqualFold(typ.Value, want) {
			return
		}
	}
	input, width := params[0].Var.Name, params[1].Var.Name
	if input == width {
		return
	}
	init := astquery.PlainAssignStmt(body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == input || out == width || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || astquery.BareVariableName(loop.Expr) != width {
		return
	}
	index := astquery.BareVariableName(loop.Value)
	if badName(index) || index == input || index == width || index == out {
		return
	}
	loopBody, ok := loop.Body.(*syntax.Block)
	if !ok || len(loopBody.Stmts) != 3 {
		return
	}
	fresh := astquery.PlainAssignStmt(loopBody.Stmts[0])
	if fresh == nil {
		return
	}
	window := astquery.BareVariableName(fresh.Var)
	if badName(window) || window == input || window == width || window == index || window == out {
		return
	}
	slice := semanticquery.GlobalCallArgs(ctx, fresh.Value, "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != input || !queryIndex(slice[1], index, "0") || !queryIndex(slice[2], index, "1") {
		return
	}
	sorted, ok := loopBody.Stmts[1].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := sorted.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, operation := semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if call == nil {
		return
	}
	sortArgs := semanticquery.GlobalCallArgs(ctx, call, operation, 1)
	if len(sortArgs) != 1 || astquery.BareVariableName(sortArgs[0]) != window {
		return
	}
	appendExpr := astquery.PlainAssignStmt(loopBody.Stmts[2])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	middle, ok := appendExpr.Value.(*syntax.ArrayDimFetch)
	if !ok || middle.Curly || astquery.BareVariableName(middle.Var) != window {
		return
	}
	division := semanticquery.GlobalCallArgs(ctx, middle.Dim, "intdiv", 2)
	if len(division) != 2 || !integer(division[1], "2") {
		return
	}
	windowCount := semanticquery.GlobalCallArgs(ctx, division[0], "count", 1)
	if len(windowCount) != 1 || astquery.BareVariableName(windowCount[0]) != window {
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
			for _, role := range []string{input, width, out, index, window} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(loop, message)
}

func queryIndex(e syntax.Expr, name, raw string) bool {
	d, ok := e.(*syntax.ArrayDimFetch)
	return ok && !d.Curly && astquery.BareVariableName(d.Var) == name && integer(d.Dim, raw)
}
