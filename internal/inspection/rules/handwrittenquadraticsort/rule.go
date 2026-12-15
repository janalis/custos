// Package handwrittenquadraticsort implements the native HandWrittenQuadraticSort inspection.
package handwrittenquadraticsort

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Replace the adjacent-swap sort: O(n²) comparisons can become expected O(n*log(n)) for an integer list."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "HandWrittenQuadraticSort" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
		return
	}
	array := p.Var.Name
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	count := astquery.BareVariableName(init.Var)
	if count == "" {
		return
	}
	call, ok := init.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	global, _ := semanticquery.GlobalCall(ctx, call, "count")
	if global == nil {
		return
	}
	args := astquery.WrittenArguments(call.Args)
	if call.Args == nil || len(call.Args.Args) != 1 || len(args) != 1 || args[0].Name != nil || args[0].Unpack || args[0].ByRef || astquery.BareVariableName(args[0].Value) != array {
		return
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok {
		return
	}
	i, bound := counter(outer)
	if i == "" || !(astquery.BareVariableName(bound) == count || minusOne(bound, count, "")) {
		return
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.For)
	if !ok {
		return
	}
	j, bound := counter(inner)
	if j == "" || !(minusOne(bound, count, i) || minusOne(bound, count, "")) {
		return
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	comparison, ok := test.Cond.(*syntax.Binary)
	if !ok || (comparison.Op.Kind != syntax.TGreater && comparison.Op.Kind != syntax.TLess) || !cell(comparison.Left, array, j, false) || !cell(comparison.Right, array, j, true) {
		return
	}
	swaps, ok := test.Body.(*syntax.Block)
	if !ok || len(swaps.Stmts) != 3 {
		return
	}
	save, left, right := astquery.PlainAssignStmt(swaps.Stmts[0]), astquery.PlainAssignStmt(swaps.Stmts[1]), astquery.PlainAssignStmt(swaps.Stmts[2])
	if save == nil || left == nil || right == nil {
		return
	}
	temp := astquery.BareVariableName(save.Var)
	if temp == "" || !cell(save.Value, array, j, false) || !cell(left.Var, array, j, false) || !cell(left.Value, array, j, true) || !cell(right.Var, array, j, true) || astquery.BareVariableName(right.Value) != temp {
		return
	}
	names := []string{array, count, i, j, temp}
	for a, name := range names {
		if syntax.Superglobal(name) {
			return
		}
		for _, other := range names[:a] {
			if other == name {
				return
			}
		}
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != array {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || astquery.DeclaresTicks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(ctx, fn, array, comparison.Op.Kind == syntax.TLess)}
	}
	ctx.ReportNode(outer, message, fixes...)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func integer(e syntax.Expr, value string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == value
}

func counter(loop *syntax.For) (string, syntax.Expr) {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return "", nil
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || !integer(init.Value, "0") {
		return "", nil
	}
	name := astquery.BareVariableName(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if name == "" || !ok || cond.Op.Kind != syntax.TLess || astquery.BareVariableName(cond.Left) != name {
		return "", nil
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != name {
		return "", nil
	}
	return name, cond.Right
}

func minusOne(e syntax.Expr, count, outer string) bool {
	b, ok := e.(*syntax.Binary)
	if !ok || b.Op.Kind != syntax.TMinus || !integer(b.Right, "1") {
		return false
	}
	if outer == "" {
		return astquery.BareVariableName(b.Left) == count
	}
	left, ok := b.Left.(*syntax.Binary)
	return ok && left.Op.Kind == syntax.TMinus && astquery.BareVariableName(left.Left) == count && astquery.BareVariableName(left.Right) == outer
}

func cell(e syntax.Expr, array, counter string, next bool) bool {
	c, ok := e.(*syntax.ArrayDimFetch)
	if !ok || astquery.BareVariableName(c.Var) != array || c.Curly {
		return false
	}
	if !next {
		return astquery.BareVariableName(c.Dim) == counter
	}
	b, ok := c.Dim.(*syntax.Binary)
	return ok && b.Op.Kind == syntax.TPlus && astquery.BareVariableName(b.Left) == counter && integer(b.Right, "1")
}
