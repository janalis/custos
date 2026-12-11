package repeatedrangeextremum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function extrema(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=min(array_slice($values,$query[0],$query[1]));}return $result;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangeExtremum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func reports(t testing.TB, version phpversion.Version, src string) {
	t.Helper()
	got := engine(t, version).Analyze(syntax.Parse("tree.php", []byte(src), syntax.Options{}))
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
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
