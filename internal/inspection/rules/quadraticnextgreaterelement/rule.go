// Package quadraticnextgreaterelement implements the native QuadraticNextGreaterElement inspection.
package quadraticnextgreaterelement

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "QuadraticNextGreaterElement" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := inspect(ctx, n); node != nil {
		ctx.ReportNode(node, "Resolve next-greater values with a monotonic stack: quadratic searches can become O(n) time with O(n) auxiliary space.", fixes...)
	}
}
