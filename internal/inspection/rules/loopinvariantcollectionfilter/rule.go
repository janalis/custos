// Package loopinvariantcollectionfilter implements the native LoopInvariantCollectionFilter inspection.
package loopinvariantcollectionfilter

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

type rule struct{}

// New constructs the stateless scan-cost inspection.
func New() analysis.Rule                          { return rule{} }
func (rule) ID() string                           { return "LoopInvariantCollectionFilter" }
func (rule) Kinds() []syntax.NodeKind             { return nil }
func (rule) Semantic()                            {}
func (rule) Complexity()                          {}
func (rule) Check(*analysis.Context, syntax.Node) {}
func (rule) CheckFile(ctx *analysis.Context) {
	for _, fact := range ctx.ScanFacts() {
		if fact.Kind == complexity.LoopInvariantCollectionFilter {
			ctx.Report(fact.Span, "Avoid repeatedly filtering an unchanged collection; reuse the filtered result when valid.")
		}
	}
}
