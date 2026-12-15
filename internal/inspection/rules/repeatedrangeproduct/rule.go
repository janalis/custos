// Package repeatedrangeproduct implements the native RepeatedRangeProduct inspection.
package repeatedrangeproduct

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index range products: repeated slice multiplication can become O(n + q) time with O(n) auxiliary space."

type rule struct{}

// New constructs the repeated range-product inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeProduct" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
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
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
	if values == queries {
		return
	}
	init := astquery.PlainAssignStmt(body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != queries {
		return
	}
	query := astquery.BareVariableName(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	materialized := ""
	var sliceExpr syntax.Expr
	appendStatement := astquery.SoleStatement(outer.Body)
	if block, ok := outer.Body.(*syntax.Block); ok && len(block.Stmts) == 2 {
		local := astquery.PlainAssignStmt(block.Stmts[0])
		if local == nil {
			return
		}
		materialized = astquery.BareVariableName(local.Var)
		if badName(materialized) || materialized == values || materialized == queries || materialized == out || materialized == query {
			return
		}
		sliceExpr = local.Value
		appendStatement = block.Stmts[1]
	}
	appendExpr := astquery.PlainAssignStmt(appendStatement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	product := semanticquery.GlobalCallArgs(ctx, appendExpr.Value, "array_product", 1)
	if len(product) != 1 {
		return
	}
	if materialized != "" {
		if astquery.BareVariableName(product[0]) != materialized {
			return
		}
	} else {
		sliceExpr = product[0]
	}
	slice := semanticquery.GlobalCallArgs(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != values || !astquery.LiteralIndex(slice[1], query, "0") || !astquery.LiteralIndex(slice[2], query, "1") {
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
			for _, role := range []string{values, queries, out, query, materialized} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(outer, message)
}
