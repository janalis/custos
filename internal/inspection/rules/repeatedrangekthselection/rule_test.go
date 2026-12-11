package repeatedrangekthselection

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function rangeSelections(array $values,array $queries){$result=[];foreach($queries as $query){$window=array_slice($values,$query[0],$query[1]);sort($window);$result[]=$window[$query[2]];}return $result;}`

func engine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: phpversion.PHP80})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// detected asserts one finding without a quick-fix.
func detected(t testing.TB, src string) {
	t.Helper()
	got := engine(t).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedRangeKthSelection" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	callable(nil)
}

func TestCallables(t *testing.T) {
	descending := strings.Replace(original, "sort($window)", "rsort($window)", 1)
	for _, base := range []string{original, descending} {
		for _, src := range []string{base, strings.Replace(base, "function rangeSelections", "class Finder{public function rangeSelections", 1) + "}", strings.Replace(base, "function rangeSelections", "$fn=static function", 1) + ";"} {
			detected(t, src)
		}
	}
	shadow := strings.Replace(descending, "<?php ", "<?php namespace Other;function rsort(&$a){return true;}", 1)
	if got := engine(t).Analyze(syntax.ParseBest("shadow.php", []byte(shadow), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkRangeKth(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
