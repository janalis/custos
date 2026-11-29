// Package repeatedsortinloop implements the native RepeatedSortInLoop inspection.
package repeatedsortinloop

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSortInLoop" }

func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call, _ := semanticquery.GlobalCall(ctx, n.(*syntax.FuncCall), "sort", "rsort", "asort", "arsort", "ksort", "krsort")
	if call == nil {
		return
	}
	args := astquery.WrittenArguments(call.Args)
	if len(args) != 1 {
		return
	}
	for _, arg := range args {
		if arg.Name != nil || arg.Unpack || arg.ByRef {
			return
		}
	}
	loop := loopOf(call)
	if loop == nil || loop.ByRef {
		return
	}
	target := variable(args[0].Value)
	if target == "" || target == variable(loop.Expr) || target == variable(loop.Value) || target == variable(loop.Key) {
		return
	}
	if !semanticquery.LoopInvariantLocalExcept(ctx, loop, args[0].Value, semanticquery.LoopContentStable, call) {
		return
	}
	if !ctx.TypeOf(args[0].Value).IsArrayLike() {
		return
	}
	ctx.ReportNode(call, "Sort the unchanged array once: O(n*m*log(m)) repeated sorting can become O(n+m*log(m)); preserve the empty-loop behavior.", indexedFix(ctx, loop, args[0].Value, call)...)
}

func loopOf(n syntax.Node) *syntax.Foreach {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if l, ok := p.(*syntax.Foreach); ok {
			return l
		}
	}
	return nil
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
