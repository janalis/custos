// Package repeatedrangeextremum implements the native RepeatedRangeExtremum inspection.
package repeatedrangeextremum

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the repeated range-extremum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedRangeExtremum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func badName(name string) bool        { return name == "" || name == "this" || syntax.Superglobal(name) }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if values == queries {
		return
	}
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || astquery.BareVariableName(loop.Expr) != queries {
		return
	}
	query := astquery.BareVariableName(loop.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	statement := loop.Body
	if body, ok := statement.(*syntax.Block); ok {
		if len(body.Stmts) != 1 {
			return
		}
		statement = body.Stmts[0]
	}
	appendExpr := astquery.PlainAssignStmt(statement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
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
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != values || !astquery.LiteralIndex(slice[1], query, "0") || !astquery.LiteralIndex(slice[2], query, "1") {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message)
}
