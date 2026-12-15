package repeatedrangemedian

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestDescendingShapes(t *testing.T) {
	src := strings.Replace(original, "sort($window)", "rsort($window)", 1)
	for _, text := range []string{src, strings.Replace(src, "function rangeMedians", "class Finder{function rangeMedians", 1) + "}", strings.Replace(src, "function rangeMedians", "$fn=static function", 1) + ";"} {
		reported(t, text)
	}
	shadow := strings.Replace(src, "<?php ", "<?php namespace Other;function rsort(&$a){return true;}", 1)
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(shadow), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkDescendingMedian(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(strings.Replace(original, "sort($window)", "rsort($window)", 1)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
