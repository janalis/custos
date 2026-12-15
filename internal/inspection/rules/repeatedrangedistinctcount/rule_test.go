package repeatedrangedistinctcount

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function distinctRanges(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangeDistinctCount" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestAlgorithm(t *testing.T) {
	for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("ranges.php", []byte(original), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
}

func BenchmarkRangeDistinct(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
