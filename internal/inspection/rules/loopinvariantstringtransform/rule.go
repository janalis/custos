// Package loopinvariantstringtransform implements the native LoopInvariantStringTransform inspection.
package loopinvariantstringtransform

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "LoopInvariantStringTransform" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	if found, fixes := semanticquery.LoopInvariantComputation(ctx, call, "string"); found {
		ctx.ReportNode(call, "Cache the invariant computation at its first use in this loop.", fixes...)
	}
}
