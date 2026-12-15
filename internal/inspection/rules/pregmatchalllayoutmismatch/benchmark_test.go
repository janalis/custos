package pregmatchalllayoutmismatch

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// BenchmarkRepeatedCaptureReads measures cached literal regex proof across many reads.
func BenchmarkRepeatedCaptureReads(b *testing.B) {
	source := []byte("<?php preg_match_all(\"/(a)/\",\"aaa\",$m);echo $m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0],$m[0][0];")
	file := syntax.Parse("bench.php", source, syntax.Options{})
	engine := ruletest.Engine(b, New(), 0)
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	b.ResetTimer()
	for b.Loop() {
		engine.Analyze(file)
	}
}
