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
	changed := syntax.ParseBest("p.php", []byte(`<?php function f($s,$i){return substr($s,$i,2);}`), syntax.Options{})
	if facts := NewTestContext(configured, changed).ScanFacts(); len(facts) != 0 {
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
