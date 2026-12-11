package shrinkingcommonprefixscan

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function common_prefix(array $strings){$prefix=$strings[0];foreach($strings as $string){while(strpos($string,$prefix)!==0){$prefix=substr($prefix,0,-1);}}return $prefix;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "ShrinkingCommonPrefixScan" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestPrefixBehavior(t *testing.T) {
	for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := engine(t, version).Analyze(syntax.Parse("prefix.php", []byte(original), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
}

func BenchmarkCommonPrefix(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
