// Package repeatedunicodeprefixscan implements the native RepeatedUnicodePrefixScan inspection.
package repeatedunicodeprefixscan

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

type rule struct{}

// New constructs the stateless scan-cost inspection.
func New() analysis.Rule                          { return rule{} }
func (rule) ID() string                           { return "RepeatedUnicodePrefixScan" }
func (rule) Kinds() []syntax.NodeKind             { return nil }
func (rule) Semantic()                            {}
func (rule) Complexity()                          {}
func (rule) Check(*analysis.Context, syntax.Node) {}
func (rule) CheckFile(ctx *analysis.Context) {
	for _, fact := range ctx.ScanFacts() {
		if fact.Kind == complexity.RepeatedUnicodePrefixScan {
			ctx.Report(fact.Span, "Avoid rescanning growing Unicode prefixes.")
		}
	}
}
