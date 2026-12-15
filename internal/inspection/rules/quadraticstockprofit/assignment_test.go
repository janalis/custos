package quadraticstockprofit

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func assignmentVariant() string {
	return strings.Replace(sample, "if ($profit > $best) {\n                $best = $profit;\n            }", `$best = max($best,$profit);`, 1)
}

func reportsAssignment(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("assignment.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestAssignmentShapes(t *testing.T) {
	src := assignmentVariant()
	for _, text := range []string{src, strings.Replace(src, "function stockProfit", "class Stock{function stockProfit", 1) + "}", strings.Replace(src, "function stockProfit", "$fn=static function", 1) + ";"} {
		reportsAssignment(t, text)
	}
	for _, change := range [][2]string{{`max($best,$profit)`, `max($profit,$best)`}, {`max($best,$profit)`, `max(value:$best,values:$profit)`}, {`max($best,$profit)`, `other($best,$profit)`}, {`max($best,$profit)`, `max($other,$profit)`}, {`max($best,$profit)`, `max($best,$prices[$sell]-$prices[$buy])`}, {`$best = max`, `$other = max`}} {
		text := strings.Replace(src, change[0], change[1], 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	shadow := strings.Replace(src, "<?php", "<?php namespace Other;function max($a,$b){return 0;}", 1)
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(shadow), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkAssignmentStock(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(assignmentVariant()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
