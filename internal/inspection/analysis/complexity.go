package analysis

import (
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/complexity"
)

// ComplexityRule requests immutable project scan-cost facts before dispatch.
type ComplexityRule interface{ Complexity() }

// NeedsComplexity reports whether an enabled rule consumes scan-cost facts.
func (e *Engine) NeedsComplexity() bool {
	for _, r := range e.rules {
		if _, ok := r.rule.(ComplexityRule); ok {
			return true
		}
	}
	return false
}

// WithComplexity returns an engine copy sharing an immutable cost snapshot.
func (e *Engine) WithComplexity(snapshot *complexity.ScanSnapshot) *Engine {
	configured := *e
	configured.complexity = snapshot
	return &configured
}

// ScanFacts returns revision-matched scan facts. Buffer-only callers resolve
// local helpers without reading dependencies from disk.
func (c *Context) ScanFacts() []complexity.ScanFact {
	snapshot := c.engine.complexity
	if snapshot == nil {
		snapshot = c.Shared(scanFactsKey{}, func() any { return complexity.BuildScanSnapshot([]*syntax.File{c.File}, c.Index(), c.PHP) }).(*complexity.ScanSnapshot)
	}
	for range snapshot.Unknown(c.File) {
		c.Gap("complexity-budget", c.File.Span())
	}
	return snapshot.Facts(c.File)
}

type scanFactsKey struct{}

// ComplexityDigest identifies published diagnostics so dependent body changes
// that change scan facts invalidate cached findings.
func (e *Engine) ComplexityDigest() string {
	if e.complexity == nil {
		return ""
	}
	return e.complexity.DiagnosticDigest()
}
