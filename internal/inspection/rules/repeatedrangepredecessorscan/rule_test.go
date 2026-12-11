package repeatedrangepredecessorscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function predecessors(array $values,array $queries){$result=[];foreach($queries as $query){$count=null;foreach(array_slice($values,$query[0],$query[1]) as $value){if($value<=$query[2]&&($count===null||$value>$count)){$count=$value;}}$result[]=$count;}return $result;}`

func engine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP80, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func detected(t testing.TB, src string) {
	t.Helper()
	got := engine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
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
	e := engine(b)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
