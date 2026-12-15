package quadraticsubarrayminimumsum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func assignmentVariant() string {
	return strings.Replace(sample, "if ($values[$end] < $minimum) {\n                $minimum = $values[$end];\n            }", `$minimum = min($minimum,$values[$end]);`, 1)
}

func TestAssignmentShapes(t *testing.T) {
	src := assignmentVariant()
	for _, text := range []string{src, strings.Replace(src, "function minimumSum", "class Minimum{function minimumSum", 1) + "}", strings.Replace(src, "function minimumSum", "$fn=static function", 1) + ";"} {
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("assignment.php", []byte(text), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(text, got)
		}
	}
	for _, change := range [][2]string{{`min($minimum,$values[$end])`, `min($values[$end],$minimum)`}, {`min($minimum,$values[$end])`, `min(value:$minimum,values:$values[$end])`}, {`min($minimum,$values[$end])`, `other($minimum,$values[$end])`}, {`min($minimum,$values[$end])`, `min($other,$values[$end])`}, {`min($minimum,$values[$end])`, `min($minimum,$other[$end])`}, {`$minimum = min`, `$other = min`}} {
		text := strings.Replace(src, change[0], change[1], 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	shadow := strings.Replace(src, "<?php", "<?php namespace Other;function min($a,$b){return 0;}", 1)
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(shadow), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkAssignmentMinimumSum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(assignmentVariant()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
