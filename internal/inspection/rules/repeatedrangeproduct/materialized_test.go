package repeatedrangeproduct

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func materialized(_ bool) string {
	return strings.Replace(original, `$result[]=array_product(array_slice($values,$query[0],$query[1]));`, `$slice=array_slice($values,$query[0],$query[1]);$result[]=array_product($slice);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materialized(false)
	for _, s := range []string{src, strings.Replace(src, "function rangeProducts", "class Counter{function rangeProducts", 1) + "}", strings.Replace(src, "function rangeProducts", "$fn=static function", 1) + ";"} {
		reported(t, s)
	}
	for _, c := range [][2]string{{`$slice=array_slice`, `$slice=&array_slice`}, {`$slice=array_slice`, `$slice[0]=array_slice`}, {`$slice=array_slice($values,$query[0],$query[1]);`, `echo 1;`}, {`array_product($slice)`, `array_product($other)`}, {`$slice`, `$values`}, {`$slice`, `$queries`}, {`$slice`, `$query`}, {`$slice`, `$result`}, {`$slice`, `$_GET`}, {`$result[]=array_product($slice);`, `$result[]=array_product($slice);echo $slice;`}} {
		bad := strings.ReplaceAll(src, c[0], c[1])
		if g := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(g) != 0 {
			t.Fatal(bad, g)
		}
	}
	closure := strings.Replace(src, "function rangeProducts", "$fn=function", 1)
	closure = strings.Replace(closure, "){", ")use($slice){", 1) + ";"
	if g := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(closure), syntax.Options{})); len(g) != 0 {
		t.Fatal(g)
	}
}

func BenchmarkMaterializedProduct(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(materialized(false)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
