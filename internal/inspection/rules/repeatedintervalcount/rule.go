// Package repeatedintervalcount implements the native RepeatedIntervalCount inspection.
package repeatedintervalcount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Sort once for interval counts: O(n*q) repeated scans can become O((n+q) log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the inclusive interval-count inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedIntervalCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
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
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != queries {
		return
	}
	query := astquery.BareVariableName(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	body, ok := outer.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 3 {
		return
	}
	zero := astquery.PlainAssignStmt(body.Stmts[0])
	if zero == nil {
		return
	}
	counter := astquery.BareVariableName(zero.Var)
	literal, ok := zero.Value.(*syntax.Literal)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	inner, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != values {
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
	both, ok := test.Cond.(*syntax.Binary)
	if !ok || both.Op.Kind != syntax.TBooleanAnd {
		return
	}
	lower, ok := both.Left.(*syntax.Binary)
	if !ok || lower.Op.Kind != syntax.TIsGreaterOrEqual || astquery.BareVariableName(lower.Left) != value || !astquery.LiteralIndex(lower.Right, query, "0") {
		return
	}
	upper, ok := both.Right.(*syntax.Binary)
	if !ok || upper.Op.Kind != syntax.TIsSmallerOrEqual || astquery.BareVariableName(upper.Left) != value || !astquery.LiteralIndex(upper.Right, query, "1") {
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
	appendExpr := astquery.PlainAssignStmt(body.Stmts[2])
	if appendExpr == nil || astquery.BareVariableName(appendExpr.Value) != counter {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	ctx.ReportNode(outer, message)
}
