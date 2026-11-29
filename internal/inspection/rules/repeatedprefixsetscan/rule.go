// Package repeatedprefixsetscan implements the native RepeatedPrefixSetScan inspection.
package repeatedprefixsetscan

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedPrefixSetScan" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if node, fixes := semanticquery.StringSetScan(ctx, n, false); node != nil {
		ctx.ReportNode(node, "Index prefix bytes once: repeated prefix-set scans can become O(B+T) expected time with O(B) auxiliary space.", fixes...)
	}
}
