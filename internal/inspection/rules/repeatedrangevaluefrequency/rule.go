// Package repeatedrangevaluefrequency implements the native RepeatedRangeValueFrequency inspection.
package repeatedrangevaluefrequency

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index range value positions: repeated slicing and counting can become expected O(n+q log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the inclusive overlap-count inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeValueFrequency" }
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
	statements := queryBody.Stmts
	materialized := ""
	var materializedSlice syntax.Expr
	if len(statements) == 4 {
		store := astquery.PlainAssignStmt(statements[0])
		if store == nil {
			return
		}
		if literal, ok := store.Value.(*syntax.Literal); ok && literal.LitKind == syntax.LitInt && literal.Raw == "0" {
			store = astquery.PlainAssignStmt(statements[1])
			if store == nil {
				return
			}
			statements = []syntax.Stmt{statements[0], statements[2], statements[3]}
		} else {
			statements = statements[1:]
		}
		materialized = astquery.BareVariableName(store.Var)
		if badName(materialized) || materialized == values || materialized == queries || materialized == out || materialized == query {
			return
		}
		materializedSlice = store.Value
	}
	zero := astquery.PlainAssignStmt(statements[0])
	if zero == nil {
		return
	}
	counter := astquery.BareVariableName(zero.Var)
	literal, ok := zero.Value.(*syntax.Literal)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || counter == materialized || !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	inner, ok := statements[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	sliceExpr := inner.Expr
	if materialized != "" {
		if astquery.BareVariableName(inner.Expr) != materialized {
			return
		}
		sliceExpr = materializedSlice
	}
	slice := semanticquery.GlobalCallArgs(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != values || !astquery.LiteralIndex(slice[1], query, "0") || !astquery.LiteralIndex(slice[2], query, "1") {
		return
	}
	value := astquery.BareVariableName(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter || value == materialized {
		return
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	equal, ok := test.Cond.(*syntax.Binary)
	if !ok || equal.Op.Kind != syntax.TIsIdentical {
		return
	}
	if _, _, ok := astquery.Operands(equal, func(first, second syntax.Expr) bool {
		return astquery.BareVariableName(first) == value && astquery.LiteralIndex(second, query, "2")
	}); !ok {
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
	appendExpr := astquery.PlainAssignStmt(statements[2])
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
