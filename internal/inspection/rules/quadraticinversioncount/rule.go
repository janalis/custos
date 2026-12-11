// Package quadraticinversioncount implements the native QuadraticInversionCount inspection.
package quadraticinversioncount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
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
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func assignment(e syntax.Expr) *syntax.Assign {
	a, ok := e.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func stmtAssignment(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
}

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func header(loop *syntax.For, index, bound string) bool {
	if len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return false
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || variable(condition.Left) != index || variable(condition.Right) != bound {
		return false
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	return ok && step.Op.Kind == syntax.TInc && variable(step.Var) == index
}

func indexed(e syntax.Expr, input, index string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	return ok && !dim.Curly && variable(dim.Var) == input && variable(dim.Dim) == index
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 4 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	zero := stmtAssignment(fn.Body.Stmts[0])
	if zero == nil || !integer(zero.Value, "0") {
		return
	}
	total := variable(zero.Var)
	if badName(total) || total == input {
		return
	}
	size := stmtAssignment(fn.Body.Stmts[1])
	if size == nil {
		return
	}
	bound := variable(size.Var)
	if badName(bound) || bound == input || bound == total {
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
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != input {
		return
	}
	outer, ok := fn.Body.Stmts[2].(*syntax.For)
	if !ok || len(outer.Init) != 1 {
		return
	}
	outerStart := assignment(outer.Init[0])
	if outerStart == nil || !integer(outerStart.Value, "0") {
		return
	}
	i := variable(outerStart.Var)
	if badName(i) || i == input || i == total || i == bound || !header(outer, i, bound) {
		return
	}
	inner, ok := only(outer.Body).(*syntax.For)
	if !ok || len(inner.Init) != 1 {
		return
	}
	innerStart := assignment(inner.Init[0])
	if innerStart == nil {
		return
	}
	j := variable(innerStart.Var)
	if badName(j) || j == input || j == total || j == bound || j == i || !header(inner, j, bound) {
		return
	}
	next, ok := innerStart.Value.(*syntax.Binary)
	if !ok || next.Op.Kind != syntax.TPlus || variable(next.Left) != i || !integer(next.Right, "1") {
		return
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !indexed(greater.Left, input, i) || !indexed(greater.Right, input, j) {
		return
	}
	increment, ok := only(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	step, ok := increment.Expr.(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != total {
		return
	}
	ret, ok := fn.Body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != total {
		return
	}
	ctx.ReportNode(outer, message)
}
