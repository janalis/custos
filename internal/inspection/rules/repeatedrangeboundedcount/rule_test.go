package repeatedrangeboundedcount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function bounded(array $values,array $queries){$out=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1])as$value){if($value>=$query[2]&&$value<=$query[3]){$count++;}}$out[]=$count;}return $out;}`

func reported(t testing.TB, src string) {
	t.Helper()
	for _, v := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := ruletest.Engine(t, New(), v).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedRangeBoundedCount" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	astquery.FunctionParts(nil)
}

func TestCallables(t *testing.T) {
	reported(t, strings.Replace(original, "{if($value>=$query[2]&&$value<=$query[3]){$count++;}}", "if($value>=$query[2]&&$value<=$query[3])$count++;", 1))
	for _, src := range []string{original, strings.Replace(original, "function bounded", "class Counter{public function bounded", 1) + "}", strings.Replace(original, "function bounded", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function bounded", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		reported(t, src)
	}
}

func BenchmarkRangeBoundedCount(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
