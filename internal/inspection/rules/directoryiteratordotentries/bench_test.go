package directoryiteratordotentries

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkIteratorBindingProof(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("iterator.php", []byte("<?php foreach(new DirectoryIterator('/tmp') as $entry){if($entry->isDot()){continue;}unlink($entry->getPathname());}"), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
