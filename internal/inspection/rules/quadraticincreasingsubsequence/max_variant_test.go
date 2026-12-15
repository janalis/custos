package quadraticincreasingsubsequence

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func maxSample() string {
	return strings.NewReplacer("$values[$j] < $values[$i] && $lengths[$j] + 1 > $lengths[$i]", "$values[$j] < $values[$i]", "$lengths[$i] = $lengths[$j] + 1;", "$lengths[$i] = max($lengths[$i], $lengths[$j] + 1);", "if ($lengths[$i] > $best) {\n            $best = $lengths[$i];\n        }", "$best = max($best, $lengths[$i]);").Replace(sample)
}

func TestMaxVariant(t *testing.T) {
	source := maxSample()
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	if got := e.Analyze(syntax.ParseBest("max.php", []byte(source), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
	changes := [][2]string{{"$lengths[$i] = max($lengths[$i], $lengths[$j] + 1);", "echo 1;"}, {"max($lengths[$i], $lengths[$j] + 1)", "max($lengths[$j] + 1, $lengths[$i])"}, {"$best = max($best, $lengths[$i]);", "echo 1;"}, {"max($best, $lengths[$i])", "max($lengths[$i], $best)"}, {"max($best, $lengths[$i])", "max(...$lengths)"}, {"$values[$j] < $values[$i]", "$values[$j] <= $values[$i]"}}
	for _, change := range changes {
		src := strings.Replace(source, change[0], change[1], 1)
		if got := e.Analyze(syntax.ParseBest("max.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func BenchmarkLISMax(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	file := syntax.ParseBest("max.php", []byte(maxSample()), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}
