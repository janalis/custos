package repeatedprefixsetcount

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/ruletest"
	"github.com/janalis/custos/internal/testing/testbudget"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php function prefix_count(array $strings,array $suffixes){$out=[];foreach($strings as $string){$found=0;foreach($suffixes as $suffix){if(str_starts_with($string,$suffix)){$found++;}}$out[]=$found;}return $out;}`

func reported(t testing.TB, src string) {
	t.Helper()
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("suffix.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatalf("%s: %+v", src, got)
	}
}

func TestRuleAndScopes(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedPrefixSetCount" || len(r.Kinds()) != 3 {
		t.Fatal("contract")
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{sample, strings.Replace(sample, "function prefix_count", "class Bag {public function prefix_count", 1) + "}", strings.Replace(sample, "function prefix_count", "$prefix_count=function", 1) + ";", strings.Replace(sample, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		reported(t, src)
	}
	if got := ruletest.Engine(t, New(), phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) > 0 {
		t.Fatal("builtin absent before PHP8", got)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function prefix_count", "function &prefix_count"},
		{"array $strings", "array &$strings"},
		{"array $strings", "array ...$strings"},
		{"array $strings", "array $strings=[]"},
		{"array $strings", "$strings"},
		{"array $strings", "iterable $strings"},
		{"$out=[];", "echo 1;"},
		{"$out=[];", "$out=[1];"},
		{"$out=[];", "$out=&$strings;"},
		{"foreach($strings as $string)", "foreach($strings as &$string)"},
		{"foreach($strings as $string)", "foreach($strings as $key=>$string)"},
		{"foreach($strings as $string)", "foreach($suffixes as $string)"},
		{"$found=0;", "$found=1;"},
		{"$found=0;", "$found=true;"},
		{"foreach($suffixes as $suffix)", "foreach($suffixes as &$suffix)"},
		{"foreach($suffixes as $suffix)", "foreach($strings as $suffix)"},
		{"foreach($suffixes as $suffix)", "foreach($suffixes as $key=>$suffix)"},

		{"str_starts_with($string,$suffix)", "str_starts_with($suffix,$string)"},
		{"str_starts_with($string,$suffix)", "str_starts_with(string:$string,needle:$suffix)"},
		{"str_starts_with($string,$suffix)", "str_starts_with(...[$string,$suffix])"},
		{"$found++;", "$found=0;break;"},
		{"$found++;", "$found=true;continue;"},
		{"$found++;", "$found=true;break 2;"},
		{"$found++;", "$found=true;"},
		{"$found++;", "$found++;echo 1;"},
		{"$out[]=$found;", "$out[0]=$found;"},
		{"$out[]=$found;", "$out[]=$string;"},
		{"return $out;", "return $strings;"},
		{"$out", "$_GET"},
		{"$found", "$string"},
	}
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	for _, c := range changes {
		src := strings.ReplaceAll(sample, c[0], c[1])
		f := syntax.ParseBest("reject.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("bad test %s %v", src, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("%s %+v", src, got)
		}
	}
	for _, src := range []string{sample + " function observed(){return __LINE__;}", strings.Replace(sample, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(sample, "<?php ", "<?php namespace Shadow; function str_starts_with($a,$b){return true;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("barrier.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatalf("barrier %s %+v", src, got)
		}
	}
}

func BenchmarkSuffixSet(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestCapturedRolesAndReferencesAreRejected(t *testing.T) {
	for _, capture := range []string{"&$found", "$found", "&$suffix", "$string", "&$unused"} {
		src := strings.Replace(sample, "function prefix_count", "$prefix_count=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		f := syntax.ParseBest("capture.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f); len(got) > 0 {
			t.Fatalf("captured local changes are observable: %s %v", src, got)
		}
	}
}

func TestHostileNamesAndMemoizedFileBarriers(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	name := "$" + strings.Repeat("__custosStringTrie", 8192) + "Flag"
	src := strings.ReplaceAll(sample, "$found", name)
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	start := testbudget.CPU()
	got := e.Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal("hostile name rejected", len(got))
	}
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatalf("hostile name used %v CPU", elapsed)
	}
	var many strings.Builder
	many.WriteString("<?php ")
	for i := 0; i < 32; i++ {
		text := strings.Replace(sample, "function prefix_count", fmt.Sprintf("function prefix_count_%d", i), 1)
		many.WriteString(strings.TrimPrefix(text, "<?php "))
	}
	f = syntax.ParseBest("many.php", []byte(many.String()), syntax.Options{})
	start = testbudget.CPU()
	got = e.Analyze(f)
	if len(got) != 32 {
		t.Fatal("many callable results", len(got))
	}
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatalf("many callables used %v CPU", elapsed)
	}
}

func TestPrivateBoundaries(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	for _, c := range [][2]string{{"$out[]=$found;", ""}, {"$found++;}}", "$found++;}echo 1;}"}, {"if(str_starts_with($string,$suffix)){$found++;}", "echo 1;"}, {"$found++;", "echo 1;"}} {
		s := strings.Replace(sample, c[0], c[1], 1)
		if got := e.Analyze(syntax.ParseBest("bad.php", []byte(s), syntax.Options{})); len(got) > 0 {
			t.Fatal(s, got)
		}
	}
	for _, s := range []string{strings.Replace(sample, "function prefix_count", "class C{function &prefix_count", 1) + "}", strings.Replace(sample, "function prefix_count", "$f=function &", 1) + ";"} {
		if got := e.Analyze(syntax.ParseBest("ref.php", []byte(s), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	bare := strings.Replace(sample, "foreach($suffixes as $suffix){if(str_starts_with($string,$suffix)){$found++;}}", "foreach($suffixes as $suffix)if(str_starts_with($string,$suffix))$found++;", 1)
	reported(t, bare)
	f := syntax.ParseBest("node.php", []byte("<?php 1;"), syntax.Options{})
	if n := inspect(&analysis.Context{PHP: phpversion.PHP80, File: f}, f); n != nil {
		t.Fatal(n)
	}
	if astquery.BareVariableName(f.Stmts[0].(*syntax.ExprStmt).Expr) != "" {
		t.Fatal("literal")
	}
}
