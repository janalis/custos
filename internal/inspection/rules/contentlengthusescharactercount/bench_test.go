package contentlengthusescharactercount

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkContentLengthBodyProof(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("body.php", []byte("<?php function response($body){header('Content-Length: '.mb_strlen($body,'UTF-8'));echo $body;}"), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
