package repeatedintervalexistencescan

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=false;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}$result[]=$count;}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedIntervalExistenceScan" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
}

func TestIntervalBehavior(t *testing.T) {
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("intervals.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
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
