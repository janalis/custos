package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestLiteralRegexMatches(t *testing.T) {
	calls := 0
	compute := func(*analysis.Context, *syntax.FuncCall) ([][]int, int, bool) {
		calls++
		return [][]int{{0, 1}}, 2, true
	}
	probeNative(t, "probe('/a/', 'a');", func(ctx *analysis.Context, c *syntax.FuncCall) {
		for range 2 {
			matches, captures, known := LiteralRegexMatches(ctx, c, compute)
			if len(matches) != 1 || captures != 2 || !known {
				t.Fatalf("got %v %d %v", matches, captures, known)
			}
		}
	})
	if calls != 1 {
		t.Fatalf("computed %d times, want once", calls)
	}
}
