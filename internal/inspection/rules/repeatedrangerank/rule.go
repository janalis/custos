// Package repeatedrangerank implements the native RepeatedRangeRank inspection.
package repeatedrangerank

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Sweep values once for range ranks: repeated slice scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space."

type rule struct{}

// New constructs the range-rank inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeRank" }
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
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || (len(queryBody.Stmts) != 3 && len(queryBody.Stmts) != 4) {
		return
	}
	zero := astquery.PlainAssignStmt(queryBody.Stmts[0])
	innerAt, appendAt := 1, 2
	materialized := ""
	var sliceExpr syntax.Expr
	if len(queryBody.Stmts) == 4 {
		first, second := astquery.PlainAssignStmt(queryBody.Stmts[0]), astquery.PlainAssignStmt(queryBody.Stmts[1])
		if first == nil || second == nil {
			return
		}
		local := first
		zero = second
		if literal, ok := first.Value.(*syntax.Literal); ok && literal.LitKind == syntax.LitInt && literal.Raw == "0" {
			zero, local = first, second
		}
		materialized = astquery.BareVariableName(local.Var)
		if badName(materialized) {
			return
		}
		sliceExpr = local.Value
		innerAt, appendAt = 2, 3
	}
	if zero == nil {
		return
	}
	counter := astquery.BareVariableName(zero.Var)
	literal, ok := zero.Value.(*syntax.Literal)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	inner, ok := queryBody.Stmts[innerAt].(*syntax.Foreach)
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
	slice, _ := semanticquery.GlobalCall(ctx, sliceExpr, "array_slice")
	if slice == nil {
		return
	}
	arguments := astquery.WrittenArguments(slice.Args)
	if len(arguments) != 3 {
		return
	}
	for _, arg := range arguments {
		if arg.Name != nil || arg.ByRef || arg.Unpack {
			return
		}
	}
	if astquery.BareVariableName(arguments[0].Value) != values || !astquery.LiteralIndex(arguments[1].Value, query, "0") || !astquery.LiteralIndex(arguments[2].Value, query, "1") {
		return
	}
	value := astquery.BareVariableName(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter {
		return
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || astquery.BareVariableName(condition.Left) != value || !astquery.LiteralIndex(condition.Right, query, "2") {
		return
	}
	increment, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	step, ok := increment.Expr.(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != counter {
		return
	}
	appendExpr := astquery.PlainAssignStmt(queryBody.Stmts[appendAt])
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
