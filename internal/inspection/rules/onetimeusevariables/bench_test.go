package onetimeusevariables

import (
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// BenchmarkManyCandidates measures a long function with many one-time
// variables: the scope's accesses and dynamic readers are collected once,
// not once per candidate.
func BenchmarkManyCandidates(b *testing.B) {
	var src strings.Builder
	src.WriteString("<?php\nfunction f($c) {\n")
	for i := range 500 {
		n := strconv.Itoa(i)
		src.WriteString("if ($c === " + n + ") { $e" + n + " = new Exception('x'); throw $e" + n + "; }\n")
	}
	src.WriteString("}\n")
	file := syntax.Parse("bench.php", []byte(src.String()), syntax.Options{})
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP85, EnableAll: true})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if len(e.Analyze(file)) != 500 {
			b.Fatal("findings")
		}
	}
}
