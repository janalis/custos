package repeatedwindowbitwisexor

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$mask=0;foreach(array_slice($values,$i,$width) as $value){$mask^=$value;}$result[]=$mask;}return $result;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedWindowBitwiseXor" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func BenchmarkWindowXor(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
