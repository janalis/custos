package repeatedintervalexistencescan

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=false;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}$result[]=$count;}return $result;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedIntervalExistenceScan" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
}

func TestIntervalBehavior(t *testing.T) {
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("intervals.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkIntervalCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
