package repeatednearestvaluescan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func reverseSource(inline bool) string {
	src := original
	if inline {
		src = inlineOriginal
	}
	return strings.ReplaceAll(src, `abs($value-$query)`, `abs($query-$value)`)
}

func TestReverseShapes(t *testing.T) {
	for _, inline := range []bool{false, true} {
		src := reverseSource(inline)
		for _, text := range []string{src, strings.Replace(src, "function nearest", "class Finder{function nearest", 1) + "}", strings.Replace(src, "function nearest", "$fn=static function", 1) + ";"} {
			reported(t, text)
		}
	}
	for _, text := range []string{strings.Replace(reverseSource(true), `$distance=abs($query-$value);`, `$distance=abs($value-$query);`, 1), strings.Replace(inlineOriginal, `$distance=abs($value-$query);`, `$distance=abs($query-$value);`, 1), strings.Replace(reverseSource(false), `abs($query-$value)`, `abs($other-$value)`, 1)} {
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
}

func BenchmarkReverseNearest(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(reverseSource(true)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
