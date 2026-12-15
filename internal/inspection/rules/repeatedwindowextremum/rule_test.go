package repeatedwindowextremum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$result[]=min(array_slice($values,$i,$width));}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedWindowExtremum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestBothExtrema(t *testing.T) {
	for _, operation := range []string{"min", "max"} {
		src := strings.Replace(original, "min(", operation+"(", 1)
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("window.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
}

func BenchmarkWindowExtremum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
