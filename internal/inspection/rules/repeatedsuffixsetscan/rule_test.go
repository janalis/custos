package repeatedsuffixsetscan

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php function suffix_set(array $strings,array $suffixes){$out=[];foreach($strings as $string){$found=false;foreach($suffixes as $suffix){if(str_ends_with($string,$suffix)){$found=true;break;}}$out[]=$found;}return $out;}`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("suffix.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatalf("%s: %+v", src, got)
	}
	edits := got[0].Fixes[0].Edits()
	if len(edits) != 1 {
		t.Fatal(edits)
	}
	ed := edits[0]
	return src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
}

func TestRuleAndScopes(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedSuffixSetScan" || len(r.Kinds()) != 3 {
		t.Fatal("contract")
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{sample, strings.Replace(sample, "function suffix_set", "class Bag {public function suffix_set", 1) + "}", strings.Replace(sample, "function suffix_set", "$suffix_set=function", 1) + ";", strings.Replace(sample, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		fixed := rewritten(t, src)
		f := syntax.ParseBest("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(engine(t, phpversion.PHP80).Analyze(f)) > 0 {
			t.Fatal(fixed, f.Errors)
		}
	}
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) > 0 {
		t.Fatal("builtin absent before PHP8", got)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function suffix_set", "function &suffix_set"},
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
		{"$found=false;", "$found=0;"},
		{"$found=false;", "$found=true;"},
		{"foreach($suffixes as $suffix)", "foreach($suffixes as &$suffix)"},
		{"foreach($suffixes as $suffix)", "foreach($strings as $suffix)"},
		{"foreach($suffixes as $suffix)", "foreach($suffixes as $key=>$suffix)"},
		{"str_ends_with($string,$suffix)", "str_starts_with($string,$suffix)"},
		{"str_ends_with($string,$suffix)", "str_ends_with($suffix,$string)"},
		{"str_ends_with($string,$suffix)", "str_ends_with(string:$string,needle:$suffix)"},
		{"str_ends_with($string,$suffix)", "str_ends_with(...[$string,$suffix])"},
		{"$found=true;break;", "$found=false;break;"},
		{"$found=true;break;", "$found=true;continue;"},
		{"$found=true;break;", "$found=true;break 2;"},
		{"$found=true;break;", "$found=true;"},
		{"$found=true;break;", "$found=true;break;echo 1;"},
		{"$out[]=$found;", "$out[0]=$found;"},
		{"$out[]=$found;", "$out[]=$string;"},
		{"return $out;", "return $strings;"},
		{"$out", "$_GET"},
		{"$found", "$string"},
	}
	e := engine(t, phpversion.PHP80)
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
	for _, src := range []string{sample + " function observed(){return __LINE__;}", strings.Replace(sample, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(sample, "<?php ", "<?php namespace Shadow; function str_ends_with($a,$b){return true;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("barrier.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatalf("barrier %s %+v", src, got)
		}
	}
}

func BenchmarkSuffixSet(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestCapturedRolesAndReferencesAreRejected(t *testing.T) {
	for _, capture := range []string{"&$found", "$found", "&$suffix", "$string", "&$unused"} {
		src := strings.Replace(sample, "function suffix_set", "$suffix_set=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		f := syntax.ParseBest("capture.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		if got := engine(t, phpversion.PHP80).Analyze(f); len(got) > 0 {
			t.Fatalf("captured local changes are observable: %s %v", src, got)
		}
	}
}

func TestHostileNamesAndMemoizedFileBarriers(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	name := "$" + strings.Repeat("__custosStringTrie", 8192) + "Flag"
	src := strings.ReplaceAll(sample, "$found", name)
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	start := testbudget.CPU()
	got := e.Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal("hostile name rejected", len(got))
	}
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatalf("hostile name used %v CPU", elapsed)
	}
	var many strings.Builder
	many.WriteString("<?php ")
	for i := 0; i < 32; i++ {
		text := strings.Replace(sample, "function suffix_set", fmt.Sprintf("function suffix_set_%d", i), 1)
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
