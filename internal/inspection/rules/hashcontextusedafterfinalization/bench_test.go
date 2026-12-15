package hashcontextusedafterfinalization

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkRepeatedUpdates(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php $h=hash_init('sha256');hash_final($h);"+strings.Repeat("hash_update($h,'x');", 100)), syntax.Options{})
	e.Analyze(file)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
