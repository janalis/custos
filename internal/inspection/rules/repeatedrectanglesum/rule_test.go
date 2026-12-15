package repeatedrectanglesum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function rectangles(array $matrix,array $queries){$out=[];foreach($queries as $query){$sum=0;for($row=$query[0];$row<=$query[2];$row++){for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}$out[]=$sum;}return $out;}`

func reported(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedRectangleSum" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	astquery.FunctionParts(nil)
}

func TestCallables(t *testing.T) {
	reported(t, strings.Replace(original, "{for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}", "for($col=$query[1];$col<=$query[3];$col++)$sum+=$matrix[$row][$col];", 1))
	for _, src := range []string{original, strings.Replace(original, "function rectangles", "class Counter{public function rectangles", 1) + "}", strings.Replace(original, "function rectangles", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function rectangles", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		reported(t, src)
	}
}

func BenchmarkRectangleSum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
