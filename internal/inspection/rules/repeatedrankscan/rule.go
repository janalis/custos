// Package repeatedrankscan implements the native RepeatedRankScan inspection.
package repeatedrankscan

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedRankScan" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	shape, ok := recognize(ctx.File, fn)
	if !ok {
		return
	}
	ctx.ReportNode(shape.outer, "Sort once and binary-search ranks: O(n*q) counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space; count every strictly smaller value.")
}

type rankScan struct {
	outer *syntax.Foreach
}

func recognize(file *syntax.File, fn *syntax.Function) (rankScan, bool) {
	no := rankScan{}
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(file, fn.Body.Span()) {
		return no, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return no, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return no, false
		}
	}

	if astquery.DeclaresTicks(file) {
		return no, false
	}
	observable := false
	syntax.Inspect(fn.Body, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && syntax.Superglobal(v.Name) {
			observable = true
		}
		return !observable
	})
	if observable {
		return no, false
	}
	init, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	assign, ok := init.Expr.(*syntax.Assign)
	if !ok || assign.ByRef || assign.Op.Kind != syntax.TEqual {
		return no, false
	}
	empty, ok := assign.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return no, false
	}
	out := astquery.BareVariableName(assign.Var)
	if out == "" {
		return no, false
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != fn.Params[1].Var.Name {
		return no, false
	}
	outerBody, ok := outer.Body.(*syntax.Block)
	if !ok || len(outerBody.Stmts) != 3 {
		return no, false
	}
	countInit, ok := outerBody.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	countAssign, ok := countInit.Expr.(*syntax.Assign)
	if !ok || countAssign.ByRef || countAssign.Op.Kind != syntax.TEqual {
		return no, false
	}
	counter := astquery.BareVariableName(countAssign.Var)
	zero, ok := countAssign.Value.(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return no, false
	}
	inner, ok := outerBody.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != fn.Params[0].Var.Name {
		return no, false
	}
	seen := map[string]bool{}
	for _, name := range []string{out, counter, fn.Params[0].Var.Name, fn.Params[1].Var.Name, astquery.BareVariableName(outer.Value), astquery.BareVariableName(inner.Value)} {
		if name == "" || seen[name] {
			return no, false
		}
		seen[name] = true
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return no, false
	}
	less, ok := test.Cond.(*syntax.Binary)
	if !ok || less.Op.Kind != syntax.TLess || astquery.BareVariableName(less.Left) != astquery.BareVariableName(inner.Value) || astquery.BareVariableName(less.Right) != astquery.BareVariableName(outer.Value) {
		return no, false
	}

	stmt, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	inc, ok := stmt.Expr.(*syntax.IncDec)
	if !ok || inc.Op.Kind != syntax.TInc || astquery.BareVariableName(inc.Var) != counter {
		return no, false
	}
	output, ok := outerBody.Stmts[2].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	outputAssign, ok := output.Expr.(*syntax.Assign)
	if !ok || outputAssign.ByRef || outputAssign.Op.Kind != syntax.TEqual || astquery.BareVariableName(outputAssign.Value) != counter {
		return no, false
	}
	target, ok := outputAssign.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Dim != nil || astquery.BareVariableName(target.Var) != out {
		return no, false
	}

	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return no, false
	}
	return rankScan{outer}, true
}
