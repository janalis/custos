package repeatedrangeextremum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function extrema(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=min(array_slice($values,$query[0],$query[1]));}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangeExtremum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func reports(t testing.TB, version phpversion.Version, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("tree.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestBothOperations(t *testing.T) {
	for _, operation := range []string{"min", "max"} {
		reports(t, phpversion.PHP80, strings.Replace(original, "min(", operation+"(", 1))
	}
}

func BenchmarkRangeExtremum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
