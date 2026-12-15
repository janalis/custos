// Package repeatedintervalsum implements the native RepeatedIntervalSum inspection.
package repeatedintervalsum

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedIntervalSum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
			return
		}
	}
	values, queries := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != queries {
		return
	}
	query := astquery.BareVariableName(outer.Value)
	if query == "" {
		return
	}
	body, ok := outer.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 3 {
		return
	}
	initSum := astquery.PlainAssignStmt(body.Stmts[0])
	if initSum == nil || !integer(initSum.Value, "0") {
		return
	}
	sum := astquery.BareVariableName(initSum.Var)
	if sum == "" {
		return
	}
	inner, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != values {
		return
	}
	value := astquery.BareVariableName(inner.Value)
	if value == "" {
		return
	}
	names := []string{values, queries, output, query, sum, value}
	for position, name := range names {
		if syntax.Superglobal(name) {
			return
		}
		for _, earlier := range names[:position] {
			if earlier == name {
				return
			}
		}
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TBooleanAnd {
		return
	}
	lower, ok := condition.Left.(*syntax.Binary)
	if !ok || lower.Op.Kind != syntax.TIsGreaterOrEqual || astquery.BareVariableName(lower.Left) != value || !field(lower.Right, query, "0") {
		return
	}
	upper, ok := condition.Right.(*syntax.Binary)
	if !ok || upper.Op.Kind != syntax.TIsSmallerOrEqual || astquery.BareVariableName(upper.Left) != value || !field(upper.Right, query, "1") {
		return
	}
	statement, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	add, ok := statement.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || astquery.BareVariableName(add.Var) != sum || astquery.BareVariableName(add.Value) != value {
		return
	}
	append := astquery.PlainAssignStmt(body.Stmts[2])
	if append == nil || astquery.BareVariableName(append.Value) != sum {
		return
	}
	target, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || target.Dim != nil || astquery.BareVariableName(target.Var) != output {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || astquery.DeclaresTicks(ctx.File) {
		return
	}
	ctx.ReportNode(outer, message)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func integer(e syntax.Expr, value string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == value
}

func field(e syntax.Expr, query, key string) bool {
	f, ok := e.(*syntax.ArrayDimFetch)
	return ok && !f.Curly && astquery.BareVariableName(f.Var) == query && integer(f.Dim, key)
}
