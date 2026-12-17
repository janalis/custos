// Package quadraticinversioncount implements the native QuadraticInversionCount inspection.
package quadraticinversioncount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the inversion-count inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "QuadraticInversionCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func stmtAssignment(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return astquery.PlainAssign(st.Expr)
}

func header(loop *syntax.For, index, bound string) bool {
	if len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return false
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || astquery.BareVariableName(condition.Left) != index || astquery.BareVariableName(condition.Right) != bound {
		return false
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	return ok && step.Op.Kind == syntax.TInc && astquery.BareVariableName(step.Var) == index
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 4 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || !astquery.OrdinaryLocalName(p.Var.Name) {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	zero := stmtAssignment(fn.Body.Stmts[0])
	if zero == nil || !astquery.IntLiteral(zero.Value, "0") {
		return
	}
	total := astquery.BareVariableName(zero.Var)
	if !astquery.OrdinaryLocalName(total) || total == input {
		return
	}
	size := stmtAssignment(fn.Body.Stmts[1])
	if size == nil {
		return
	}
	bound := astquery.BareVariableName(size.Var)
	if !astquery.OrdinaryLocalName(bound) || bound == input || bound == total {
		return
	}
	call, ok := size.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "count")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || astquery.BareVariableName(arg.Value) != input {
		return
	}
	outer, ok := fn.Body.Stmts[2].(*syntax.For)
	if !ok || len(outer.Init) != 1 {
		return
	}
	outerStart := astquery.PlainAssign(outer.Init[0])
	if outerStart == nil || !astquery.IntLiteral(outerStart.Value, "0") {
		return
	}
	i := astquery.BareVariableName(outerStart.Var)
	if !astquery.OrdinaryLocalName(i) || i == input || i == total || i == bound || !header(outer, i, bound) {
		return
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.For)
	if !ok || len(inner.Init) != 1 {
		return
	}
	innerStart := astquery.PlainAssign(inner.Init[0])
	if innerStart == nil {
		return
	}
	j := astquery.BareVariableName(innerStart.Var)
	if !astquery.OrdinaryLocalName(j) || j == input || j == total || j == bound || j == i || !header(inner, j, bound) {
		return
	}
	next, ok := innerStart.Value.(*syntax.Binary)
	if !ok || next.Op.Kind != syntax.TPlus || astquery.BareVariableName(next.Left) != i || !astquery.IntLiteral(next.Right, "1") {
		return
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !astquery.VariableIndex(greater.Left, input, i) || !astquery.VariableIndex(greater.Right, input, j) {
		return
	}
	increment, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	step, ok := increment.Expr.(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != total {
		return
	}
	ret, ok := fn.Body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != total {
		return
	}
	ctx.ReportNode(outer, message)
}
