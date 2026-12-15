package sodiumsecretboxnoncereused

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkNonceReuse(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php $k=random_bytes(32);$n=random_bytes(24);sodium_crypto_secretbox('first',$n,$k);sodium_increment($n);sodium_crypto_secretbox('second',$n,$k);"), syntax.Options{})
	e.Analyze(file)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func BenchmarkDense(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php $k=random_bytes(32);$n=random_bytes(24);"+strings.Repeat("sodium_crypto_secretbox('same',$n,$k);", 100)), syntax.Options{})
	e.Analyze(file)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
