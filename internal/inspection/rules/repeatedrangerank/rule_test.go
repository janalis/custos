package repeatedrangerank

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function ranks(array $values,array $queries){$out=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1])as$value){if($value<$query[2]){$count++;}}$out[]=$count;}return $out;}`

func reports(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedRangeRank" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	astquery.FunctionParts(nil)
}

func TestCallables(t *testing.T) {
	reports(t, strings.Replace(original, "{if($value<$query[2]){$count++;}}", "if($value<$query[2])$count++;", 1))
	for _, src := range []string{original, strings.Replace(original, "function ranks", "class Counter{public function ranks", 1) + "}", strings.Replace(original, "function ranks", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function ranks", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		reports(t, src)
	}
}

func BenchmarkRangeRank(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
