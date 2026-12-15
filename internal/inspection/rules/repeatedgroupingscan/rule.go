// Package repeatedgroupingscan implements the native RepeatedGroupingScan inspection.
package repeatedgroupingscan

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedGroupingScan" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	outer, ok := recognize(ctx.File, fn)
	if !ok {
		return
	}
	ctx.ReportNode(outer, "Group rows once: O(n*m) scanning becomes expected O(n+m+k) with O(m) auxiliary space; preserve repeated requested keys and row order.")
}

func recognize(file *syntax.File, fn *syntax.Function) (*syntax.Foreach, bool) {
	var no *syntax.Foreach
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(file, fn.Body.Span()) {
		return no, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return no, false
		}
	}
	for _, tok := range file.Tokens {
		if tok.Kind == syntax.TDeclare {
			return no, false
		}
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
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != fn.Params[0].Var.Name {
		return no, false
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != fn.Params[1].Var.Name {
		return no, false
	}
	seen := map[string]bool{}
	for _, name := range []string{out, fn.Params[0].Var.Name, fn.Params[1].Var.Name, astquery.BareVariableName(outer.Value), astquery.BareVariableName(inner.Value)} {
		if name == "" || seen[name] {
			return no, false
		}
		seen[name] = true
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return no, false
	}
	eq, ok := test.Cond.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return no, false
	}
	read, _, ok := astquery.Operands(eq, func(_, second syntax.Expr) bool {
		return astquery.BareVariableName(second) == astquery.BareVariableName(outer.Value)
	})
	if !ok {
		return no, false
	}
	fetch, ok := read.(*syntax.ArrayDimFetch)
	if !ok || astquery.BareVariableName(fetch.Var) != astquery.BareVariableName(inner.Value) {
		return no, false
	}
	if field, ok := fetch.Dim.(*syntax.Literal); !ok || field.LitKind != syntax.LitString {
		return no, false
	}
	stmt, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	appendRow, ok := stmt.Expr.(*syntax.Assign)
	if !ok || appendRow.ByRef || appendRow.Op.Kind != syntax.TEqual || astquery.BareVariableName(appendRow.Value) != astquery.BareVariableName(inner.Value) {
		return no, false
	}
	dst, ok := appendRow.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil {
		return no, false
	}
	group, ok := dst.Var.(*syntax.ArrayDimFetch)
	if !ok || astquery.BareVariableName(group.Var) != out || astquery.BareVariableName(group.Dim) != astquery.BareVariableName(outer.Value) {
		return no, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return no, false
	}
	return outer, true
}
