package pdorepeatednamedmarkerwithoutemulation

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkRepeatedPrepares(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php $p=new PDO('mysql:host=x');$p->setAttribute(PDO::ATTR_EMULATE_PREPARES,false);"+strings.Repeat("$p->prepare('SELECT :a+:a');", 100)), syntax.Options{})
	e.Analyze(file)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
