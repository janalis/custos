package loopinvariantarraykeys

import (
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function compute(array $items) {
    $data = [1, 2, 3];
    foreach ($items as $item) {
        $out[] = array_keys($data);
    }
    return $out;
}
`

func TestRule(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP80, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	got := e.Analyze(syntax.ParseBest("sample.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatalf("%+v", got)
	}
	out := fixing.FixSource(e, "sample.php", []byte(sample), fixing.Options{AllowRisky: true})
	if out.Applied != 3 {
		t.Fatalf("%+v", out)
	}
	parsed := syntax.ParseBest("sample.php", out.Source, syntax.Options{})
	if len(parsed.Errors) > 0 {
		t.Fatal(parsed.Errors)
	}
	if got := e.Analyze(parsed); len(got) != 0 {
		t.Fatalf("repeated: %+v", got)
	}
}

func BenchmarkRule(b *testing.B) {
	e, _ := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP80, Only: []string{New().ID()}})
	f := syntax.ParseBest("sample.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
