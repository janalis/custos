package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGlobalCallArgs(t *testing.T) {
	src := `<?php
namespace N { function count($x) {} }
namespace {
count($a);
count($a, $b);
count(value: $a);
count(...$a);
count($a, ...);
strlen($a);
N\count($a);
$f($a);
}
`
	e, err := analysis.NewEngine(nil, analysis.Config{EnableAll: true})
	if err != nil {
		t.Fatal(err)
	}
	f := syntax.Parse("x.php", []byte(src), syntax.Options{Version: phpversion.PHP84})
	ctx := analysis.NewTestContext(e, f)
	var got []int
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if s, ok := n.(*syntax.ExprStmt); ok {
			got = append(got, len(GlobalCallArgs(ctx, s.Expr, "count", 1)))
		}
		return true
	})
	want := []int{1, 0, 0, 0, 0, 0, 0, 0}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if GlobalCallArgs(ctx, nil, "count", 1) != nil {
		t.Fatal("nil expression")
	}
}
