package returntypecanbedeclared

import (
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
)

// BenchmarkLargeTrait measures a trait with many methods used by classes of
// the same file: its users are collected once, not once per method.
func BenchmarkLargeTrait(b *testing.B) {
	var src strings.Builder
	src.WriteString("<?php\ntrait T {\n")
	for i := range 500 {
		src.WriteString("public function m" + strconv.Itoa(i) + "() { if ($this->x) { return 1; } return 0; }\n")
	}
	src.WriteString("}\nclass C { use T; }\nclass D { use T; }\n")
	file := syntax.Parse("bench.php", []byte(src.String()), syntax.Options{})
	ix := index.New(nil)
	ix.Add(index.Extract(file))
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP85, EnableAll: true})
	if err != nil {
		b.Fatal(err)
	}
	e = e.WithIndex(ix)
	b.ReportAllocs()
	for b.Loop() {
		if got := len(e.Analyze(file)); got != 500 {
			b.Fatalf("findings: %d", got)
		}
	}
}
