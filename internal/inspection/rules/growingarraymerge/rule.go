// Package growingarraymerge implements the native GrowingArrayMerge inspection.
package growingarraymerge

import (
	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "GrowingArrayMerge" }

func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call, _ := semanticquery.GlobalCall(ctx, n.(*syntax.FuncCall), "array_merge")
	if call == nil {
		return
	}
	args := astquery.WrittenArguments(call.Args)
	if len(args) != 2 {
		return
	}
	for _, arg := range args {
		if arg.Name != nil || arg.Unpack || arg.ByRef {
			return
		}
	}
	a, ok := call.Parent().(*syntax.Assign)
	if !ok || a.Value != call || a.ByRef || a.Op.Kind != syntax.TEqual {
		return
	}
	target := astquery.BareVariableName(a.Var)
	if target == "" || astquery.BareVariableName(args[0].Value) != target {
		return
	}
	loop := loopOf(call)
	if loop == nil || loop.ByRef || astquery.BareVariableName(loop.Value) == target || astquery.BareVariableName(loop.Key) == target || astquery.BareVariableName(loop.Expr) == target {
		return
	}
	st, ok := a.Parent().(*syntax.ExprStmt)
	if !ok || st.Expr != a {
		return
	}
	prev, ok := astquery.PrevStmtNoDoc(ctx.File, loop)
	if !ok {
		return
	}
	ps, ok := prev.(*syntax.ExprStmt)
	if !ok {
		return
	}
	init, ok := ps.Expr.(*syntax.Assign)
	if !ok || init.ByRef || astquery.BareVariableName(init.Var) != target || init.Op.Kind != syntax.TEqual {
		return
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return
	}
	chunk, ok := args[1].Value.(*syntax.Array)
	if !ok || len(chunk.Items) != 1 {
		return
	}
	item := chunk.Items[0]
	if item == nil || item.Key != nil || item.ByRef || item.Unpack || item.Value == nil {
		return
	}
	switch item.Value.(type) {
	case *syntax.Literal, *syntax.Variable:
	default:
		return
	}
	if astquery.BareVariableName(item.Value) == target {
		return
	}
	if astquery.HasComment(ctx.File, a.Span()) {
		return
	}
	if !semanticquery.LoopInvariantLocalExcept(ctx, loop, a.Var, semanticquery.LoopContentStable, a) {
		return
	}
	retains := false
	syntax.Inspect(loop.Body, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && v.Name == target && !a.Span().Contains(v.Span()) {
			retains = true
		}
		return !retains
	})
	if retains {
		return
	}
	value := string(ctx.File.Src[item.Value.Span().Start:item.Value.Span().End])
	replacement := "$" + target + "[] = " + value
	fixes := []diagnostic.Fix{{Title: "Append the element directly", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: a.Span(), NewText: replacement}} }}}
	ctx.ReportNode(call, "Append the element directly: O(n²) accumulator copying becomes expected O(n) time with O(1) auxiliary space.", fixes...)
}

func loopOf(n syntax.Node) *syntax.Foreach {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if l, ok := p.(*syntax.Foreach); ok {
			return l
		}
	}
	return nil
}
