package fiberstartedtwice

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkLifecycle(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php $f=new Fiber(fn()=>Fiber::suspend());"+strings.Repeat("$f->start();", 100)), syntax.Options{})
	e.Analyze(file)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		e.Analyze(file)
	}
}
