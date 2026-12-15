package hashfilefailureusedasdigest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// BenchmarkComparisonChain measures the rule on a long chain of string
// comparisons, none of which reads a digest.
func BenchmarkComparisonChain(b *testing.B) {
	parts := make([]string, 300)
	for i := range parts {
		parts[i] = fmt.Sprintf("$x === 'a%d'", i)
	}
	src := "<?php function t() { $x = $_GET['x']; if (" + strings.Join(parts, " || ") + ") { echo 1; } }"
	e := ruletest.Engine(b, New(), 0)
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(syntax.Parse("bench.php", []byte(src), syntax.Options{}))
	}
}
