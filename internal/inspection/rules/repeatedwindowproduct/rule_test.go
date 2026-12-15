package repeatedwindowproduct

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$result[]=array_product(array_slice($values,$i,$width));}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedWindowProduct" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func reports(t testing.TB, version phpversion.Version, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), version).Analyze(syntax.ParseBest("window.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatalf("%s %+v", src, got)
	}
}

func TestAlgorithmBehavior(t *testing.T) {
	reports(t, phpversion.PHP80, original)
	reports(t, phpversion.PHP74, original)
}

func BenchmarkWindowProduct(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
