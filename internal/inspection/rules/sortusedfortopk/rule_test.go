package sortusedfortopk

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function topk(array $values){sort($values);return array_slice($values,0,3);}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "SortUsedForTopK" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestAlgorithm(t *testing.T) {
	for _, direction := range []string{"sort", "rsort"} {
		for _, count := range []string{"1", "3", "9223372036854775807"} {
			src := strings.Replace(original, "sort(", direction+"(", 1)
			src = strings.Replace(src, ",0,3)", ",0,"+count+")", 1)
			for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
				got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("topk.php", []byte(src), syntax.Options{}))
				if len(got) != 1 || len(got[0].Fixes) != 0 {
					t.Fatal(src, got)
				}
			}
		}
	}
}

func BenchmarkTopK(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
