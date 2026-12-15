package repeatedrangesum

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function totals(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=array_sum(array_slice($values,$query[0],$query[1]));}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangeSum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func BenchmarkRangeSum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
