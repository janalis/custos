package repeatedrangebitwiseand

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func materialized(sliceFirst bool) string {
	init := `$count=PHP_INT_MAX;$slice=array_slice($values,$query[0],$query[1]);`
	if sliceFirst {
		init = `$slice=array_slice($values,$query[0],$query[1]);$count=PHP_INT_MAX;`
	}
	src := strings.Replace(original, `$count=PHP_INT_MAX;`, init, 1)
	return strings.Replace(src, `foreach(array_slice($values,$query[0],$query[1]) as $value)`, `foreach($slice as$value)`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	for _, first := range []bool{false, true} {
		src := materialized(first)
		for _, text := range []string{src, strings.Replace(src, "function rangeAnds", "class Counter{function rangeAnds", 1) + "}", strings.Replace(src, "function rangeAnds", "$fn=static function", 1) + ";"} {
			reported(t, text)
		}
	}
	src := materialized(false)
	for _, change := range [][2]string{{`$count=PHP_INT_MAX;`, `echo 1;`}, {`$slice=array_slice($values,$query[0],$query[1]);`, `echo 1;`}, {`$slice=array_slice($values,$query[0],$query[1]);`, `$slice[0]=array_slice($values,$query[0],$query[1]);`}, {`foreach($slice as$value)`, `foreach($other as$value)`}, {`$slice`, `$value`}, {`$slice`, `$count`}, {`$slice`, `$queries`}, {`$slice`, `$query`}, {`$slice`, `$result`}, {`$slice`, `$_GET`}, {`$slice=array_slice`, `$slice=&array_slice`}, {`$slice=array_slice($values,$query[0],$query[1]);`, `$slice=array_slice($values,$query[0],$query[1]);echo $slice;`}} {
		text := strings.ReplaceAll(src, change[0], change[1])
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	closure := strings.Replace(src, "function rangeAnds", "$fn=function", 1)
	closure = strings.Replace(closure, "){", ")use($slice){", 1) + ";"
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(closure), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkMaterializedAnd(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(materialized(true)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
