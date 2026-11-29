// Package quadraticlongesttargetsumsubarray implements the native QuadraticLongestTargetSumSubarray inspection.
package quadraticlongesttargetsumsubarray

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "QuadraticLongestTargetSumSubarray" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := inspect(ctx, n); node != nil {
		ctx.ReportNode(node, "Retain earliest prefix positions: quadratic target-sum interval scans can become expected O(n) time with O(n) auxiliary space.", fixes...)
	}
}
