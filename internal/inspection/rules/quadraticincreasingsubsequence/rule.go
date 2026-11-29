// Package quadraticincreasingsubsequence implements the native QuadraticIncreasingSubsequence inspection.
package quadraticincreasingsubsequence

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "QuadraticIncreasingSubsequence" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := inspect(ctx, n); node != nil {
		ctx.ReportNode(node, "Track minimal subsequence tails: quadratic increasing-subsequence length can become O(n log n) time with O(n) auxiliary space.", fixes...)
	}
}
