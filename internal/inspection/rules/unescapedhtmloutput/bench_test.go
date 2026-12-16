package unescapedhtmloutput

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// BenchmarkTemplateEchoes measures a top-level template echoing the same
// request variables many times: each output asks whether they are aliased,
// which the file answers once per scope and name.
func BenchmarkTemplateEchoes(b *testing.B) {
	var src strings.Builder
	src.WriteString("<?php\n$label = $_GET['label'];\n$safe = htmlspecialchars($_GET['x']);\n")
	for range 500 {
		src.WriteString("echo '<p>' . $label . $safe . '</p>';\n")
	}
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
