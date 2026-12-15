package parseurlfailuredereferenced

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestContracts(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"<?php\n$parts = parse_url($raw); echo $parts['host'];\n", 1},
		{"<?php\n$parts = parse_url($raw); if ($parts === false) { throw new RuntimeException(); } echo $parts['host'];\n", 0},
		{"<?php other();", 0},
		{"<?php echo $x['a'];", 0},
		{"<?php echo parse_url($s,PHP_URL_HOST)[0];", 0},
		{"<?php echo parse_url($s,-1)['host'];", 1},
		{"<?php echo parse_url($s,$part)['host'];", 0},
		{"<?php namespace N;function parse_url($s){return [];}echo parse_url($s)['host'];", 0},
		{"<?php function unreachable(){return;\n$parts = parse_url($raw); echo $parts['host'];\n}", 0},
		{"<?php \n$parts = parse_url($raw); echo $parts['host'];\n function broken(", 0},
		{"<?php $a=parse_url($p);$alias=&$a;mutate($alias);echo $a['host'];", 0},
	} {
		e := ruletest.Engine(t, New(), 0)
		got := e.Analyze(syntax.Parse("test.php", []byte(tc.src), syntax.Options{}))
		if len(got) != tc.want {
			t.Errorf("%s: got %d findings, want %d: %+v", tc.src, len(got), tc.want, got)
		}
	}
}

func BenchmarkLiteralURLRead(b *testing.B) {
	e := ruletest.Engine(b, New(), 0)
	file := syntax.Parse("bench.php", []byte("<?php echo parse_url('https://example.test:443/path')['host'];"), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(file)
	}
}
