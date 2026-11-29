// Package growingstateserialization implements the native GrowingStateSerialization inspection.
package growingstateserialization

import (
	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

type rule struct{}

// New constructs the stateless scan-cost inspection.
func New() analysis.Rule                          { return rule{} }
func (rule) ID() string                           { return "GrowingStateSerialization" }
func (rule) Kinds() []syntax.NodeKind             { return nil }
func (rule) Semantic()                            {}
func (rule) Complexity()                          {}
func (rule) Check(*analysis.Context, syntax.Node) {}
func (rule) CheckFile(ctx *analysis.Context) {
	for _, fact := range ctx.ScanFacts() {
		if fact.Kind == complexity.GrowingStateSerialization {
			if fact.Conditional {
				ctx.ReportSeverity(fact.Span, diagnostic.SeverityInfo, "If this helper implementation retains the growing path, avoid repeatedly serializing it.")
				continue
			}
			ctx.Report(fact.Span, "Avoid repeatedly serializing growing state; process only the retained data needed.")
		}
	}
}
