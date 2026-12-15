package repeatedintervalcontainmentcount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}return $result;}`

func reported(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedIntervalContainmentCount" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	astquery.FunctionParts(nil)
}

func TestCallableScopes(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function intervals", "class C { public function intervals", 1) + "}", strings.Replace(original, "function intervals", "$fn=static function", 1) + ";"} {
		reported(t, src)
	}
	for _, capture := range []string{"&$unused", "$result", "$values", "$queries", "$query", "$value", "$count"} {
		src := strings.Replace(original, "function intervals", "$fn=function", 1)
		src = strings.Replace(src, "){", ")use("+capture+"){", 1) + ";"
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := strings.Replace(original, "function intervals", "$fn=function", 1)
	src = strings.Replace(src, "){", ")use($unused){", 1) + ";"
	reported(t, src)
}

func BenchmarkContainmentCount(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
