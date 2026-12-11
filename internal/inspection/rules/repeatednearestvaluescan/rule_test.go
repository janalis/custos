package repeatednearestvaluescan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function nearest(array $values,array $queries){$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){$candidate=abs($value-$query);if($candidate<$distance){$distance=$candidate;$best=$value;}}$out[]=$best;}return $out;}`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: v})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func reported(t testing.TB, src string) {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedNearestValueScan" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	callable(nil)
}

func TestCallables(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function nearest", "class Finder{public function nearest", 1) + "}", strings.Replace(original, "function nearest", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function nearest", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		reported(t, src)
	}
}

func BenchmarkNearestScan(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
