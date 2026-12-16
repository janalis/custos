package unnecessarycasting

import (
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// BenchmarkManyCasts measures a long scope casting many variables: the
// assignments the type rules read are indexed once per scope, not once per
// cast.
func BenchmarkManyCasts(b *testing.B) {
	var src strings.Builder
	src.WriteString("<?php\n$a = $_GET['a'];\n")
	for i := range 500 {
		v := "$v" + strconv.Itoa(i)
		src.WriteString(v + " = (string) $a; echo (int) " + v + ";\n")
	}
	file := syntax.Parse("bench.php", []byte(src.String()), syntax.Options{})
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP85, EnableAll: true})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(file)
	}
}
