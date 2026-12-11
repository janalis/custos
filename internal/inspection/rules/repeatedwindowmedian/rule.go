// Package repeatedwindowmedian implements the native RepeatedWindowMedian inspection.
package repeatedwindowmedian

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Maintain rolling middle ranks: O(n*w log w) repeated sorting can become O(n log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the rolling middle-rank inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedWindowMedian" }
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

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
}

func args(ctx *analysis.Context, e syntax.Expr, name string, n int) []syntax.Expr {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return nil
	}
	call, _ = semanticquery.GlobalCall(ctx, call, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != n {
		return nil
	}
	out := make([]syntax.Expr, 0, n)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return nil
		}
		out = append(out, a.Value)
	}
	return out
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	for i, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if i == 1 {
			want = "int"
		}
		if !ok || !strings.EqualFold(typ.Value, want) {
			return
		}
	}
	input, width := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if input == width {
		return
	}
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == input || out == width || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start := assignment(loop.Init[0])
	if start == nil || !integer(start.Value, "0") {
		return
	}
	index := variable(start.Var)
	if badName(index) || index == input || index == width || index == out {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || variable(condition.Left) != index {
		return
	}
	bound, ok := condition.Right.(*syntax.Binary)
	if !ok || bound.Op.Kind != syntax.TMinus || variable(bound.Right) != width {
		return
	}
	count := args(ctx, bound.Left, "count", 1)
	if len(count) != 1 || variable(count[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return
	}
	body, ok := loop.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 3 {
		return
	}
	fresh := assign(body.Stmts[0])
	if fresh == nil {
		return
	}
	window := variable(fresh.Var)
	if badName(window) || window == input || window == width || window == index || window == out {
		return
	}
	slice := args(ctx, fresh.Value, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != input || variable(slice[1]) != index || variable(slice[2]) != width {
		return
	}
	sorted, ok := body.Stmts[1].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := sorted.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if call == nil {
		return
	}
	operation := "sort"
	if descending, _ := semanticquery.GlobalCall(ctx, call, "rsort"); descending != nil {
		operation = "rsort"
	}
	sortArgs := args(ctx, call, operation, 1)
	if len(sortArgs) != 1 || variable(sortArgs[0]) != window {
		return
	}
	appendExpr := assign(body.Stmts[2])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	middle, ok := appendExpr.Value.(*syntax.ArrayDimFetch)
	if !ok || middle.Curly || variable(middle.Var) != window {
		return
	}
	division := args(ctx, middle.Dim, "intdiv", 2)
	if len(division) != 2 || !integer(division[1], "2") {
		return
	}
	windowCount := args(ctx, division[0], "count", 1)
	if len(windowCount) != 1 || variable(windowCount[0]) != window {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message)
}
