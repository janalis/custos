// Package quadraticsubarrayrangesum implements the native QuadraticSubarrayRangeSum inspection.
package quadraticsubarrayrangesum

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "QuadraticSubarrayRangeSum" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := inspect(ctx, n); node != nil {
		ctx.ReportNode(node, "Sum maximum and minimum ownership spans: quadratic range-sum scans can become O(n) time with O(n) auxiliary space.", fixes...)
	}
}
