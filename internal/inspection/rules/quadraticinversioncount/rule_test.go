package quadraticinversioncount

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function inversions(array $values){$total=0;$n=count($values);for($i=0;$i<$n;$i++){for($j=$i+1;$j<$n;$j++){if($values[$i]>$values[$j]){$total++;}}}return $total;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "QuadraticInversionCount" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestAlgorithm(t *testing.T) {
	for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("inversions.php", []byte(original), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
}

func BenchmarkInversionCount(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
