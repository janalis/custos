package hashfilefailureusedasdigest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// BenchmarkComparisonChain measures the rule on a long chain of string
// comparisons, none of which reads a digest.
func BenchmarkComparisonChain(b *testing.B) {
	parts := make([]string, 300)
	for i := range parts {
		parts[i] = fmt.Sprintf("$x === 'a%d'", i)
	}
	src := "<?php function t() { $x = $_GET['x']; if (" + strings.Join(parts, " || ") + ") { echo 1; } }"
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{"HashFileFailureUsedAsDigest"}})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(syntax.Parse("bench.php", []byte(src), syntax.Options{}))
	}
}
