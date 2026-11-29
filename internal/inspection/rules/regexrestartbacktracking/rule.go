// Package regexrestartbacktracking implements the native RegexRestartBacktracking inspection.
package regexrestartbacktracking

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

type rule struct{}

// New constructs the stateless scan-cost inspection.
func New() analysis.Rule                          { return rule{} }
func (rule) ID() string                           { return "RegexRestartBacktracking" }
func (rule) Kinds() []syntax.NodeKind             { return nil }
func (rule) Semantic()                            {}
func (rule) Complexity()                          {}
func (rule) Check(*analysis.Context, syntax.Node) {}
func (rule) CheckFile(ctx *analysis.Context) {
	for _, fact := range ctx.ScanFacts() {
		if fact.Kind == complexity.RegexRestartBacktracking {
			ctx.Report(fact.Span, "Review overlapping greedy repetition before a rejecting suffix; failed unanchored searches may repeat work.")
		}
	}
}
