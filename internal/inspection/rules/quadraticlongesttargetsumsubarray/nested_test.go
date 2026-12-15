package quadraticlongesttargetsumsubarray

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func nestedTarget() string {
	return strings.Replace(sample, `if ($sum === $target && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }`, `if ($sum === $target) {if ($end - $start + 1 > $best) {$best = $end - $start + 1;}}`, 1)
}

func TestNestedShapes(t *testing.T) {
	src := nestedTarget()
	for _, c := range [][2]string{{`if ($sum === $target)`, `if ($sum == $target)`}, {`if ($sum === $target)`, `if ($sum !== $target)`}, {`{if ($end`, `{echo 1;if ($end`}, {`if ($end - $start + 1 > $best)`, `if ($end - $start + 1 >= $best)`}, {`{$best = $end - $start + 1;}`, `{$best = $end - $start + 1;}else{echo 1;}`}, {`if ($end - $start + 1 > $best) {$best = $end - $start + 1;}`, `echo 1;`}} {
		bad := strings.Replace(src, c[0], c[1], 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}
}

func BenchmarkNestedTarget(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(nestedTarget()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
