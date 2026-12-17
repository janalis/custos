// Package repeatedrangepredecessorscan implements the native RepeatedRangePredecessorScan inspection.
package repeatedrangepredecessorscan

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space."

type rule struct{}

// New constructs the repeated range-predecessor inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangePredecessorScan" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := astquery.FunctionParts(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || !astquery.OrdinaryLocalName(p.Var.Name) {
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
	if !astquery.OrdinaryLocalName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != queries {
		return
	}
	query := astquery.BareVariableName(outer.Value)
	if !astquery.OrdinaryLocalName(query) || query == values || query == queries || query == out {
		return
	}
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || (len(queryBody.Stmts) != 3 && len(queryBody.Stmts) != 4) {
		return
	}
	statements := queryBody.Stmts
	zero := astquery.PlainAssignStmt(statements[0])
	innerAt, appendAt := 1, 2
	materialized := ""
	var sliceExpr syntax.Expr
	if len(statements) == 4 {
		first, second := astquery.PlainAssignStmt(statements[0]), astquery.PlainAssignStmt(statements[1])
		if first == nil || second == nil {
			return
		}
		local := first
		zero = second
		if syntax.IsNullConst(first.Value) {
			zero, local = first, second
		}
		materialized = astquery.BareVariableName(local.Var)
		if !astquery.OrdinaryLocalName(materialized) {
			return
		}
		sliceExpr = local.Value
		innerAt, appendAt = 2, 3
	}
	if zero == nil {
		return
	}
	counter := astquery.BareVariableName(zero.Var)
	if !astquery.OrdinaryLocalName(counter) || counter == values || counter == queries || counter == query || counter == out || !syntax.IsNullConst(zero.Value) {
		return
	}
	inner, ok := statements[innerAt].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	if materialized != "" {
		if astquery.BareVariableName(inner.Expr) != materialized {
			return
		}
	} else {
		sliceExpr = inner.Expr
	}
	slice := semanticquery.GlobalCallArgs(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != values || !astquery.LiteralIndex(slice[1], query, "0") || !astquery.LiteralIndex(slice[2], query, "1") {
		return
	}
	value := astquery.BareVariableName(inner.Value)
	if !astquery.OrdinaryLocalName(value) || value == values || value == queries || value == out || value == query || value == counter {
		return
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := syntax.UnwrapParens(test.Cond).(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TBooleanAnd {
		return
	}
	threshold, ok := syntax.UnwrapParens(condition.Left).(*syntax.Binary)
	if !ok || threshold.Op.Kind != syntax.TIsSmallerOrEqual || astquery.BareVariableName(threshold.Left) != value || !astquery.LiteralIndex(threshold.Right, query, "2") {
		return
	}
	choice, ok := syntax.UnwrapParens(condition.Right).(*syntax.Binary)
	if !ok || choice.Op.Kind != syntax.TBooleanOr {
		return
	}
	null, ok := syntax.UnwrapParens(choice.Left).(*syntax.Binary)
	if !ok || null.Op.Kind != syntax.TIsIdentical {
		return
	}
	if unset, ok := astquery.ComparedTo(null, syntax.IsNullConst); !ok || astquery.BareVariableName(unset) != counter {
		return
	}
	less, ok := syntax.UnwrapParens(choice.Right).(*syntax.Binary)
	if !ok || less.Op.Kind != syntax.TGreater || astquery.BareVariableName(less.Left) != value || astquery.BareVariableName(less.Right) != counter {
		return
	}
	save := astquery.PlainAssignStmt(astquery.SoleStatement(test.Body))
	if save == nil || astquery.BareVariableName(save.Var) != counter || astquery.BareVariableName(save.Value) != value {
		return
	}
	appendExpr := astquery.PlainAssignStmt(statements[appendAt])
	if appendExpr == nil || astquery.BareVariableName(appendExpr.Value) != counter {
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
	if materialized != "" {
		for _, role := range []string{values, queries, out, query, counter, value} {
			if materialized == role {
				return
			}
		}
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{values, queries, out, query, counter, value, materialized} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(outer, message)
}
