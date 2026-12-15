package repeatedwindowmedian

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function middle_windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$window=array_slice($values,$i,$width);sort($window);$result[]=$window[intdiv(count($window),2)];}return $result;}`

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
			got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("windows.php", []byte(src), syntax.Options{}))
			if len(got) != 1 || len(got[0].Fixes) != 0 {
				t.Fatal(direction, got)
			}
		}
	}
}

func BenchmarkWindowMedian(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
