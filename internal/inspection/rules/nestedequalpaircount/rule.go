// Package nestedequalpaircount implements the native NestedEqualPairCount inspection.
package nestedequalpaircount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Count right-side frequencies: O(n*m) strict comparisons become expected O(n+m) time with O(m) auxiliary space; retain full Cartesian duplicate multiplicities."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "NestedEqualPairCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	loop, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	ctx.ReportNode(loop, message)
}

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.Foreach, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) || astquery.DeclaresTicks(ctx.File) {
		return nil, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return nil, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return nil, false
		}
	}
	st, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return nil, false
	}
	init, ok := st.Expr.(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return nil, false
	}
	zero, ok := init.Value.(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return nil, false
	}
	total := astquery.BareVariableName(init.Var)
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != fn.Params[0].Var.Name {
		return nil, false
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != fn.Params[1].Var.Name {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{total, fn.Params[0].Var.Name, fn.Params[1].Var.Name, astquery.BareVariableName(outer.Value), astquery.BareVariableName(inner.Value)} {
		if name == "" || names[name] || syntax.Superglobal(name) || name == "this" {
			return nil, false
		}
		names[name] = true
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return nil, false
	}
	eq, ok := test.Cond.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return nil, false
	}
	if _, _, ok := astquery.Operands(eq, func(first, second syntax.Expr) bool {
		return astquery.BareVariableName(first) == astquery.BareVariableName(outer.Value) && astquery.BareVariableName(second) == astquery.BareVariableName(inner.Value)
	}); !ok {
		return nil, false
	}
	increment, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt)
	if !ok {
		return nil, false
	}
	inc, ok := increment.Expr.(*syntax.IncDec)
	if !ok || inc.Op.Kind != syntax.TInc || astquery.BareVariableName(inc.Var) != total {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != total {
		return nil, false
	}
	return outer, true
}
