package repeatedsubstringbytefrequency

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func materializedSource() string {
	return strings.Replace(original, `$result[]=substr_count(substr($text,$query[0],$query[1]),$query[2]);`, `$slice=substr($text,$query[0],$query[1]);$result[]=substr_count($slice,$query[2]);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materializedSource()
	for _, text := range []string{src, strings.Replace(src, "function byteCounts", "class Counter{function byteCounts", 1) + "}", strings.Replace(src, "function byteCounts", "$fn=static function", 1) + ";"} {
		reported(t, text)
	}
	for _, change := range [][2]string{{`$slice=substr($text,$query[0],$query[1]);`, `echo 1;`}, {`$slice=substr($text,$query[0],$query[1]);`, `$slice[0]=substr($text,$query[0],$query[1]);`}, {`$slice=substr($text,$query[0],$query[1]);`, `$slice=0;`}, {`$slice`, `$text`}, {`$slice`, `$queries`}, {`$slice`, `$query`}, {`$slice`, `$result`}, {`$slice`, `$_GET`}, {`$slice=substr`, `$slice=&substr`}, {`substr_count($slice,`, `substr_count($other,`}, {`$slice=substr($text,$query[0],$query[1]);`, `$slice=substr($text,$query[0],$query[1]);echo $slice;`}} {
		text := strings.ReplaceAll(src, change[0], change[1])
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	closure := strings.Replace(src, "function byteCounts", "$fn=function", 1)
	closure = strings.Replace(closure, "){", ")use($slice){", 1) + ";"
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(closure), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkMaterializedByteFrequency(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(materializedSource()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
