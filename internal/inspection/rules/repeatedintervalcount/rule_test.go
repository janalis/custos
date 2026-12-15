package repeatedintervalcount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count++;}}$result[]=$count;}return $result;}`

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
			got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("intervals.php", []byte(src), syntax.Options{}))
			if len(got) != 1 || len(got[0].Fixes) != 0 {
				t.Fatal(src, got)
			}
		}
	}
}

func BenchmarkIntervalCount(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
