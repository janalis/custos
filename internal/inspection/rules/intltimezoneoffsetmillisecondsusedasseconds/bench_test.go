package intltimezoneoffsetmillisecondsusedasseconds

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkAuditProof(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	src := []byte(`<?php $tz=IntlTimeZone::createTimeZone("UTC");$tz->getOffset(0,false,$raw,$dst);$d=new DateTime();$d->modify($raw . " seconds");`)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(syntax.Parse("audit.php", src, syntax.Options{}))
	}
}
