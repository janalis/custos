package repeatedrangebitwiseor

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function rangeMasks(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1]) as $value){$count|=$value;}$result[]=$count;}return $result;}`

func reported(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatalf("%s %+v", src, got)
	}
}

func TestContractAndScopes(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangeBitwiseOr" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function rangeMasks", "class Worker{function rangeMasks", 1) + "}", strings.Replace(original, "function rangeMasks", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		reported(t, src)
	}
}

func BenchmarkRangeOr(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
