package repeatedrangepredecessorscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function predecessors(array $values,array $queries){$result=[];foreach($queries as $query){$count=null;foreach(array_slice($values,$query[0],$query[1]) as $value){if($value<=$query[2]&&($count===null||$value>$count)){$count=$value;}}$result[]=$count;}return $result;}`

func detected(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatalf("%s %+v", src, got)
	}
}

func TestContractAndScopes(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangePredecessorScan" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function predecessors", "class Worker{function predecessors", 1) + "}", strings.Replace(original, "function predecessors", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		detected(t, src)
	}
}

func BenchmarkRangePredecessor(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
