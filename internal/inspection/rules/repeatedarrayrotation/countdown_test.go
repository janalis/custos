package repeatedarrayrotation

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestCountdownRejected(t *testing.T) {
	for _, control := range []string{"$i=$steps;$i;$i--", "$i=$steps;$other>0;$i--", "$i=$steps;$i>0;$i-=1", "$i=$steps;$i>0;$other--", "$i=$steps;$i>=0;$i--", "$i=$steps;$i>1;$i--", "$i=$steps;$i>0;$i++"} {
		src := strings.Replace(sample, "$i = 0; $i < $steps; $i++", control, 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(control, got)
		}
	}
}

func BenchmarkCountdown(b *testing.B) {
	src := strings.Replace(sample, "$i = 0; $i < $steps; $i++", "$i=$steps;$i>0;$i--", 1)
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(src), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
