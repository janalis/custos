package curlreadcallbackexceedsrequestedsize

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func BenchmarkReadCallback(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php $h=curl_init();curl_setopt($h,CURLOPT_READFUNCTION,function($h,$stream,$size){--$size;return str_repeat('x',$size+1);});"), syntax.Options{})
	e.Analyze(file)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
