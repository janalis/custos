package quadratichistogramrectangle

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func assignmentVariant(minCall, maxCall bool) string {
	src := sample
	if minCall {
		src = strings.Replace(src, "if ($heights[$j] < $minimum) {\n                $minimum = $heights[$j];\n            }", `$minimum = min($minimum,$heights[$j]);`, 1)
	}
	if maxCall {
		src = strings.Replace(src, "if ($area > $best) {\n                $best = $area;\n            }", `$best = max($best,$area);`, 1)
	}
	return src
}

func reportsAssignment(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("assignment.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestAssignmentShapes(t *testing.T) {
	for _, pair := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		src := assignmentVariant(pair[0], pair[1])
		for _, text := range []string{src, strings.Replace(src, "function histogramArea", "class Histogram{function histogramArea", 1) + "}", strings.Replace(src, "function histogramArea", "$fn=static function", 1) + ";"} {
			reportsAssignment(t, text)
		}
	}
	src := assignmentVariant(true, true)
	for _, change := range [][2]string{{`min($minimum,$heights[$j])`, `min($heights[$j],$minimum)`}, {`min($minimum,$heights[$j])`, `min(value:$minimum,values:$heights[$j])`}, {`min($minimum,$heights[$j])`, `other($minimum,$heights[$j])`}, {`min($minimum,$heights[$j])`, `min($other,$heights[$j])`}, {`min($minimum,$heights[$j])`, `min($minimum,$other[$j])`}, {`$minimum = min`, `$other = min`}, {`max($best,$area)`, `max($area,$best)`}, {`max($best,$area)`, `max(value:$best,values:$area)`}, {`max($best,$area)`, `other($best,$area)`}, {`max($best,$area)`, `max($best,$other)`}, {`$best = max`, `$other = max`}} {
		text := strings.Replace(src, change[0], change[1], 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	for _, function := range []string{"min", "max"} {
		text := strings.Replace(src, "<?php", "<?php namespace Other;function "+function+"($a,$b){return 0;}", 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
}

func BenchmarkAssignmentHistogram(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(assignmentVariant(true, true)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
