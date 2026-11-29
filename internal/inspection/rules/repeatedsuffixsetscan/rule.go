// Package repeatedsuffixsetscan implements the native RepeatedSuffixSetScan inspection.
package repeatedsuffixsetscan

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index suffix bytes once: repeated suffix-set scans can become O(B+T) expected time with O(B) auxiliary space."

type rule struct{}

// New constructs the suffix-set inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSuffixSetScan" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	node, fixes := semanticquery.StringSetScan(ctx, n, true)
	if node != nil {
		ctx.ReportNode(node, message, fixes...)
	}
}
