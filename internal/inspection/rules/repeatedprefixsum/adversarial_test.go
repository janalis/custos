package repeatedprefixsum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestSuperglobalLocalsHaveNoFix(t *testing.T) {
	for _, name := range []string{"$result", "$i"} {
		src := strings.ReplaceAll(original, name, "$_GET")
		got := ruletest.Engine(t, New(), 0).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		for _, f := range got {
			if len(f.Fixes) > 0 {
				t.Errorf("superglobal %s has fix", name)
			}
		}
	}
}
