package quadraticsubarrayrangesum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func assignmentVariant() string {
	return strings.Replace(strings.Replace(sample, "if ($values[$end] < $minimum) {\n                $minimum = $values[$end];\n            }", `$minimum = min($minimum,$values[$end]);`, 1), "if ($values[$end] > $maximum) {\n                $maximum = $values[$end];\n            }", `$maximum = max($maximum,$values[$end]);`, 1)
}

func reportAssignment(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("assignment.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestAssignmentShapes(t *testing.T) {
	src := assignmentVariant()
	for _, variant := range []string{strings.Replace(src, `$minimum = min($minimum,$values[$end]);`, "if ($values[$end] < $minimum) {$minimum=$values[$end];}", 1), strings.Replace(src, `$maximum = max($maximum,$values[$end]);`, "if ($values[$end] > $maximum) {$maximum=$values[$end];}", 1)} {
		reportAssignment(t, variant)
	}
	for _, change := range [][2]string{{`min($minimum,$values[$end])`, `min($values[$end],$minimum)`}, {`min($minimum,$values[$end])`, `min(other:$minimum,value:$values[$end])`}, {`min($minimum,$values[$end])`, `other($minimum,$values[$end])`}, {`$minimum = min`, `$other = min`}} {
		bad := strings.Replace(src, change[0], change[1], 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}

	for _, text := range []string{src, strings.Replace(src, "function rangeSum", "class Maximum{function rangeSum", 1) + "}", strings.Replace(src, "function rangeSum", "$fn=static function", 1) + ";"} {
		reportAssignment(t, text)
	}
	for _, change := range [][2]string{{`max($maximum,$values[$end])`, `max($values[$end],$maximum)`}, {`max($maximum,$values[$end])`, `max(value:$maximum,values:$values[$end])`}, {`max($maximum,$values[$end])`, `other($maximum,$values[$end])`}, {`max($maximum,$values[$end])`, `max($other,$values[$end])`}, {`max($maximum,$values[$end])`, `max($maximum,$other[$end])`}, {`$maximum = max`, `$other = max`}} {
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

func BenchmarkAssignmentRangeSum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(assignmentVariant()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
