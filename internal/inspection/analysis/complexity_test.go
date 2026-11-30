package analysis

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
)

type scanProbeRule struct{}

func (scanProbeRule) ID() string                  { return "UnboundedSuffixProcessing" }
func (scanProbeRule) Kinds() []syntax.NodeKind    { return nil }
func (scanProbeRule) Check(*Context, syntax.Node) {}
func (scanProbeRule) Complexity()                 {}
func TestComplexityEnginePublication(t *testing.T) {
	e, err := NewEngine([]Rule{scanProbeRule{}}, Config{EnableAll: true, PHP: phpversion.PHP84})
	if err != nil {
		t.Fatal(err)
	}
	empty, _ := NewEngine(nil, Config{})
	if empty.NeedsComplexity() || !e.NeedsComplexity() || !e.NeedsIndex() {
		t.Fatal("marker selection")
	}
	file := syntax.ParseBest("p.php", []byte(`<?php function f($s,$i){return substr($s,$i);}`), syntax.Options{})
	snap := complexity.BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	configured := e.WithComplexity(snap)
	if e.ComplexityDigest() != "" || configured.ComplexityDigest() == "" {
		t.Fatal("snapshot digest")
	}
	if e.complexity != nil || configured.complexity != snap || configured == e {
		t.Fatal("mutated engine")
	}
	ctx := NewTestContext(configured, file)
	if len(ctx.ScanFacts()) != 1 {
		t.Fatal("published facts")
	}
	ctx = NewTestContext(e, file)
	if len(ctx.ScanFacts()) != 1 {
		t.Fatal("local fallback")
	}
	first := ctx.ScanFacts()
	first[0].Source = "mutated"
	if ctx.ScanFacts()[0].Source == "mutated" {
		t.Fatal("mutable snapshot")
	}
	if configured.WithIndex(nil).complexity != nil {
		t.Fatal("index replacement retained costs")
	}
	if configured.WithComplexity(nil).complexity != nil {
		t.Fatal("snapshot retained")
	}
	// An edited buffer the published view does not hold gets the facts of its
	// own text, never those of the published revision.
	changed := syntax.ParseBest("p.php", []byte(`<?php /* edited */ function f($s,$i){return substr($s,$i);}`), syntax.Options{})
	published := ctx.ScanFacts()[0].Span
	if facts := NewTestContext(configured, changed).ScanFacts(); len(facts) != 1 || facts[0].Span == published || string(changed.Src[facts[0].Span.Start:facts[0].Span.End]) != "substr($s,$i)" {
		t.Fatal("stale revision", facts)
	}
	bounded := syntax.ParseBest("p.php", []byte(`<?php function f($s,$i){return substr($s,$i,2);}`), syntax.Options{})
	if facts := NewTestContext(configured, bounded).ScanFacts(); len(facts) != 0 {
		t.Fatal("stale revision", facts)
	}
}

func TestScanBudgetPublication(t *testing.T) {
	file := syntax.ParseBest("large.php", []byte("<?php function large(){"+strings.Repeat("$x=1;", 9000)+"}"), syntax.Options{})
	e, err := NewEngine([]Rule{scanProbeRule{}}, Config{EnableAll: true, PHP: phpversion.PHP84})
	if err != nil {
		t.Fatal(err)
	}
	snapshot := complexity.BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	ctx := NewTestContext(e.WithComplexity(snapshot), file)
	ctx.ScanFacts()
	ctx.ScanFacts()
	if len(ctx.gaps) != 1 || ctx.gaps[0].Reason != "complexity-budget" {
		t.Fatal(ctx.gaps)
	}
}

// An edited buffer the published view does not hold still reports that
// view's incomplete scope while its facts come from its own text.
func TestEditedRevisionKeepsIncompleteScope(t *testing.T) {
	e, err := NewEngine([]Rule{scanProbeRule{}}, Config{EnableAll: true, PHP: phpversion.PHP84})
	if err != nil {
		t.Fatal(err)
	}
	file := syntax.ParseBest("p.php", []byte(`<?php function f($s,$i){return substr($s,$i);}`), syntax.Options{})
	incomplete := e.WithComplexity(complexity.BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84).WithIncompleteScope())
	edited := syntax.ParseBest("p.php", []byte(`<?php /* edited */ function f($s,$i){return substr($s,$i);}`), syntax.Options{})
	ctx := NewTestContext(incomplete, edited)
	if len(ctx.ScanFacts()) != 1 || len(ctx.gaps) != 1 || ctx.gaps[0].Reason != "complexity-scope" {
		t.Fatal(ctx.gaps)
	}
}
