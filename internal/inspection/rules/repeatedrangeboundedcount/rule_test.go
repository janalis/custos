package repeatedrangeboundedcount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function bounded(array $values,array $queries){$out=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1])as$value){if($value>=$query[2]&&$value<=$query[3]){$count++;}}$out[]=$count;}return $out;}`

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
	for _, v := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := engine(t, v).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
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
	callable(nil)
}

func TestCallables(t *testing.T) {
	reported(t, strings.Replace(original, "{if($value>=$query[2]&&$value<=$query[3]){$count++;}}", "if($value>=$query[2]&&$value<=$query[3])$count++;", 1))
	for _, src := range []string{original, strings.Replace(original, "function bounded", "class Counter{public function bounded", 1) + "}", strings.Replace(original, "function bounded", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function bounded", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		reported(t, src)
	}
}

func BenchmarkRangeBoundedCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
