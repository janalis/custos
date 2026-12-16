package emptysplcollectionextraction

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkAuditProof(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	src := []byte(`<?php $q=new SplQueue();$q->dequeue();`)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(syntax.Parse("audit.php", src, syntax.Options{}))
	}
}
