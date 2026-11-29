// Package repeatedprefixsetcount implements the native RepeatedPrefixSetCount inspection.
package repeatedprefixsetcount

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedPrefixSetCount" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := inspect(ctx, n); node != nil {
		ctx.ReportNode(node, "Index prefix multiplicities: repeated prefix-set counting can become O(B+T) expected time with O(B) auxiliary space.", fixes...)
	}
}
