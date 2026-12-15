package sortcomparatorreturnsboolean

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestNativeEdges(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"usort($xs, fn($a,$b)=>1);", 0},
		{"usort($xs, fn($a,$b)=>$a == $b);", 0},
		{"usort($xs, fn($a,$b)=>$a < $b);", 1},
		{"usort($xs, fn($a,$b)=>$a <= $b);", 1},
	} {
		t.Run(tc.src, func(t *testing.T) {
			e := ruletest.Engine(t, New(), 0)
			got := e.Analyze(syntax.Parse("test.php", []byte("<?php "+tc.src), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d, want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
