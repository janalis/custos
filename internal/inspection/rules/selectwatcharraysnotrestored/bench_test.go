package selectwatcharraysnotrestored

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkAuditProof(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	src := []byte(`<?php $read=[$s];$write=null;$except=null;while($run){stream_select($read,$write,$except,1);}`)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(syntax.Parse("audit.php", src, syntax.Options{}))
	}
}
