package tempnamdirectoryfallbackunchecked

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

// TestChecks counts the findings on short sources.
func TestChecks(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"harmless(); $v=1+2; ++$v; echo ''; foreach([] as $entry){} function benign(){return 1;} $object->unrelated();", 0},
		{"function f(){$p=tempnam('/tmp','p');if($x!=='x'){return;} file_put_contents($p,'x');}", 1},
		{"function f(){$p=tempnam('/tmp','p');if(realpath($x)!=='x'){return;} file_put_contents($p,'x');}", 1},
		{"function f(){$p=tempnam('/tmp','p');if(realpath(dirname('/other'))!==realpath('/tmp')){return;} file_put_contents($p,'x');}", 1},
		{"file_put_contents(tempnam('/tmp','p'),'x');", 1},
	} {
		t.Run(tc.src, func(t *testing.T) {
			got := e.Analyze(syntax.Parse("check.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
