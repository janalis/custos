package realpathfailureusedaspath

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
		{"<?php\n$root = realpath($path); file_get_contents($root . '/config.json');\n", 1},
		{"<?php\n$root = realpath($path); if ($root === false) { throw new RuntimeException(); } file_get_contents($root . '/config.json');\n", 0},
		{"<?php other();", 0},
		{"<?php file_get_contents($path);", 0},
		{"<?php file_get_contents('x'.realpath($path));", 1},
		{"<?php $r=realpath($p);$r='/safe';file_get_contents($r.'/x');", 0},
		{"<?php function unreachable(){return;\n$root = realpath($path); file_get_contents($root . '/config.json');\n}", 0},
		{"<?php \n$root = realpath($path); file_get_contents($root . '/config.json');\n function broken(", 0},
		{"<?php $r=realpath($p);$alias=&$r;mutate($alias);file_get_contents($r.'/x');", 0},
	} {
		e := ruletest.Engine(t, New(), 0)
		got := e.Analyze(syntax.Parse("test.php", []byte(tc.src), syntax.Options{}))
		if len(got) != tc.want {
			t.Errorf("%s: got %d findings, want %d: %+v", tc.src, len(got), tc.want, got)
		}
	}
}
