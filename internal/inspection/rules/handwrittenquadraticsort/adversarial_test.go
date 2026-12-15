package handwrittenquadraticsort

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestCountArgumentBindingMustBeOrdinary(t *testing.T) {
	for _, src := range []string{
		strings.Replace(sample, "count($items)", "count(bogus: $items)", 1),
		strings.Replace(sample, "count($items)", "count(...$items)", 1),
	} {
		if src == sample {
			t.Fatal("mutation did not apply")
		}
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 0 {
			t.Errorf("unsupported count binding got finding: %s", src)
		}
	}
}
