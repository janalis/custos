package repeatedintervalcount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count++;}}$result[]=$count;}return $result;}`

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
	if r.ID() != "RepeatedIntervalCount" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
}

func TestIntervalBehavior(t *testing.T) {
	bare := strings.Replace(original, `foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count++;}}`, `foreach($values as $value)if($value>=$query[0]&&$value<=$query[1])$count++;`, 1)
	for _, src := range []string{original, bare, strings.Replace(original, "$result=[];", "/* keep */$result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1)} {
		for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
			got := engine(t, version).Analyze(syntax.Parse("intervals.php", []byte(src), syntax.Options{}))
			if len(got) != 1 || len(got[0].Fixes) != 0 {
				t.Fatal(src, got)
			}
		}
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
