package repeatedwindowproduct

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func materializedWindow() string {
	return strings.Replace(original, `$result[]=array_product(array_slice($values,$i,$width));`, `$slice=array_slice($values,$i,$width);$result[]=array_product($slice);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materializedWindow()
	reports(t, phpversion.PHP80, src)
	for _, c := range [][2]string{{`$slice=array_slice`, `echo 1;$slice=array_slice`}, {`$slice=array_slice`, `$slice=&array_slice`}, {`$slice=array_slice`, `$slice[0]=array_slice`}, {`$slice=array_slice($values,$i,$width);`, `echo 1;`}, {`array_product($slice)`, `array_product($other)`}, {`$slice`, `$values`}, {`$slice`, `$width`}, {`$slice`, `$result`}, {`$slice`, `$i`}, {`$slice`, `$_GET`}} {
		bad := strings.ReplaceAll(src, c[0], c[1])
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}
	for _, variant := range []string{strings.Replace(src, "function windows", "class W{function windows", 1) + "}", strings.Replace(src, "function windows", "$fn=static function", 1) + ";"} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("scope.php", []byte(variant), syntax.Options{}))
		if len(got) != 1 {
			t.Fatal(variant, got)
		}
	}
	bad := strings.Replace(src, "function windows", "$fn=function", 1)
	bad = strings.Replace(bad, "){", ")use($slice){", 1) + ";"
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkMaterializedWindowProduct(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(materializedWindow()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
