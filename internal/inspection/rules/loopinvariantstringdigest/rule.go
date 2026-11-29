// Package loopinvariantstringdigest implements the native LoopInvariantStringDigest inspection.
package loopinvariantstringdigest

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

type rule struct{}

// New constructs the stateless scan-cost inspection.
func New() analysis.Rule                          { return rule{} }
func (rule) ID() string                           { return "LoopInvariantStringDigest" }
func (rule) Kinds() []syntax.NodeKind             { return nil }
func (rule) Semantic()                            {}
func (rule) Complexity()                          {}
func (rule) Check(*analysis.Context, syntax.Node) {}
func (rule) CheckFile(ctx *analysis.Context) {
	for _, fact := range ctx.ScanFacts() {
		if fact.Kind == complexity.LoopInvariantStringDigest {
			ctx.Report(fact.Span, "Avoid repeatedly hashing unchanged text; reuse the digest when valid.")
		}
	}
}
