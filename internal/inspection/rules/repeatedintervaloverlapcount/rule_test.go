package repeatedintervaloverlapcount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}$result[]=$count;}return $result;}`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: v})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func reports(t testing.TB, v phpversion.Version, src string) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedIntervalOverlapCount" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	callable(nil)
}

func TestCallableScopes(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function intervals", "class C { public function intervals", 1) + "}", strings.Replace(original, "function intervals", "$fn=static function", 1) + ";"} {
		reports(t, phpversion.PHP80, src)
	}
	for _, capture := range []string{"&$unused", "$result", "$values", "$queries", "$query", "$value", "$count"} {
		src := strings.Replace(original, "function intervals", "$fn=function", 1)
		src = strings.Replace(src, "){", ")use("+capture+"){", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := strings.Replace(original, "function intervals", "$fn=function", 1)
	src = strings.Replace(src, "){", ")use($unused){", 1) + ";"
	reports(t, phpversion.PHP80, src)
}

func BenchmarkOverlapCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
