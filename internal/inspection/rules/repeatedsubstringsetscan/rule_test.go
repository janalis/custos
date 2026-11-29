package repeatedsubstringsetscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function substringFlags(array $texts, array $prefixes) {
    $out = [];
    foreach ($texts as $text) {
        $found = false;
        foreach ($prefixes as $prefix) {
            if (str_contains($text, $prefix)) {
                $found = true;
                break;
            }
        }
        $out[] = $found;
    }
    return $out;
}
`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: version, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAlgorithm(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	for _, source := range []string{sample, strings.Replace(sample, "str_contains(", "\\str_contains(", 1), strings.Replace(sample, "function substringFlags", "class Example{function substringFlags", 1) + "}", strings.Replace(sample, "function substringFlags", "$f=function", 1) + ";"} {
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("substring.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatalf("%s: %+v", source, got)
		}
		out := fixing.FixSource(e, "substring.php", []byte(source), fixing.Options{AllowRisky: true})
		if out.Applied != 1 {
			t.Fatalf("%+v", out)
		}
		parsed := syntax.ParseBest("substring.php", out.Source, syntax.Options{})
		if len(parsed.Errors) != 0 {
			t.Fatal(parsed.Errors)
		}
		if len(e.Analyze(parsed)) != 0 {
			t.Fatal("remaining opportunity")
		}
		if safe := fixing.FixSource(e, "substring.php", []byte(source), fixing.Options{}); safe.Applied != 0 {
			t.Fatal("risky rewrite selected by default")
		}
	}
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("substring.php", []byte(sample), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestBoundaries(t *testing.T) {
	for _, change := range [][2]string{
		{"function substringFlags", "function &substringFlags"}, {"array $texts", "array &$texts"}, {"array $texts", "array ...$texts"}, {"array $texts", "$texts"}, {"array $texts", "string $texts"}, {"array $prefixes", "array $prefixes=[]"}, {"$out = [];", "$out = [1];"}, {"$out = [];", "$out = 1;"}, {"$out = [];", "$out =& $texts;"}, {"foreach ($texts as $text)", "foreach ($texts as &$text)"}, {"foreach ($texts as $text)", "foreach ($texts as $key=>$text)"}, {"$found = false;", "$found = true;"}, {"foreach ($prefixes as $prefix)", "foreach ($texts as $prefix)"}, {"if (str_contains($text, $prefix))", "if (str_ends_with($text, $prefix))"}, {"str_contains($text, $prefix)", "str_contains(haystack:$text,needle:$prefix)"}, {"str_contains($text, $prefix)", "str_contains(...$texts)"}, {"$found = true;", "$found = false;"}, {"break;", "break 2;"}, {"$out[] = $found;", "$out[0] = $found;"}, {"return $out;", "return $texts;"}, {"$prefix", "$text"}, {"$found", "$out"}, {"$text", "$_GET"}, {"$out = [];", "/* comment */ $out = [];"},
	} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("substring.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatalf("%s: %+v", src, got)
		}
	}
	for _, prefix := range []string{`declare(ticks=1);`, `namespace Shadow;function str_contains($a,$b){return true;}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("substring.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
	src := sample + `function observe(){return __LINE__;}`
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("substring.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkSubstringSet(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	file := syntax.ParseBest("substring.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestCapturedLocals(t *testing.T) {
	for _, capture := range []string{"&$found", "&$out", "&$external", "$found", "$out", "$text", "$prefix"} {
		src := strings.Replace(sample, "function substringFlags(array $texts, array $prefixes)", "$run=function(array $texts, array $prefixes)use("+capture+")", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("captured.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatalf("%s: %+v", capture, got)
		}
	}
}
