package shrinkingcommonprefixscan

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const original = `<?php function common_prefix(array $strings){$prefix=$strings[0];foreach($strings as $string){while(strpos($string,$prefix)!==0){$prefix=substr($prefix,0,-1);}}return $prefix;}`

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "ShrinkingCommonPrefixScan" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestPrefixBehavior(t *testing.T) {
	for _, version := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := ruletest.Engine(t, New(), version).Analyze(syntax.Parse("prefix.php", []byte(original), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
}

func BenchmarkCommonPrefix(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
