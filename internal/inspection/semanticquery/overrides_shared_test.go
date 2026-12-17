package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestDescendantMethodsOfSharesPerFile(t *testing.T) {
	ran := false
	probeNative(t, `class A { function m() {} } class B extends A { function m() {} } probe();`, func(ctx *analysis.Context, _ *syntax.FuncCall) {
		ran = true
		first := DescendantMethodsOf(ctx, `\A`)
		if got := first.Declared("m"); len(got) != 1 {
			t.Fatalf("descendants of A declaring m: %d, want 1", len(got))
		}
		// Another spelling of the class reads the same shared answer.
		second := DescendantMethodsOf(ctx, "a")
		if len(second.Declared("m")) != 1 || &first.Declared("m")[0] != &second.Declared("m")[0] {
			t.Fatal("A and a computed separately")
		}
	})
	if !ran {
		t.Fatal("probe not reached")
	}
}
