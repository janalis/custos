package repeatedwindowmedian

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function middle_windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$window=array_slice($values,$i,$width);sort($window);$result[]=$window[intdiv(count($window),2)];}return $result;}`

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
	if r.ID() != "RepeatedWindowMedian" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestDirections(t *testing.T) {
	for _, direction := range []string{"sort", "rsort"} {
		src := strings.Replace(original, "sort(", direction+"(", 1)
		for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
			got := engine(t, version).Analyze(syntax.Parse("windows.php", []byte(src), syntax.Options{}))
			if len(got) != 1 || len(got[0].Fixes) != 0 {
				t.Fatal(direction, got)
			}
		}
	}
}

func BenchmarkWindowMedian(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
