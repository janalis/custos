package repeatedsuffixsearch

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function suffixes(string $text, array $needles) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);
    }
    return $result;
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
	for _, change := range [][2]string{{"not present", ""}, {"$text", "$__custosSuffixKey"}, {"[];", "array();"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("search.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if !fx.Risky {
			t.Fatal("missing risky classification")
		}
		ed := fx.Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		if strings.Contains(out, "%!") {
			t.Fatal(out)
		}
		f := syntax.ParseBest("fixed.php", []byte(out), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(f.Errors)
		}
		if len(e.Analyze(f)) != 0 {
			t.Fatal("remaining opportunity")
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{"=== strlen($text) - strlen($needle)", "== strlen($text) - strlen($needle)"},
		{"=== strlen($text) - strlen($needle)", "=== strlen($text) + strlen($needle)"},
		{"=== strlen($text) - strlen($needle)", "=== 0"},
		{"strlen($text)", "strlen($needle)"},
		{"strlen($needle)", "strlen($text)"},
		{"strlen($text)", "strlen(string:$text)"},
		{"strlen($needle)", "strlen(...$needle)"},
		{"strlen($needle)", "strlen(?)"},

		{"function suffixes", "function &suffixes"},
		{"string $text, array $needles", "string $text"},
		{"string $text", "string &$text"},
		{"array $needles", "array &$needles"},
		{"array $needles", "array ...$needles"},
		{"array $needles", "array $needles = array()"},
		{"string $text", "$text"},
		{"string $text", "array $text"},
		{"array $needles", "string $needles"},
		{"string $text", "string $_POST"},
		{"$result = [];", "echo 1;"},
		{"$result = [];", "work();"},
		{"$result = [];", "$result += [];"},
		{"$result = [];", "$result =& $other;"},
		{"$result = [];", "$other[0] = [];"},
		{"$result = [];", "$result = [1];"},
		{"$result = [];", "$result = 1;"},
		{"$result", "$text"},
		{"$result", "$needles"},
		{"$result", "$_GET"},
		{"foreach ($needles as $needle)", "while (true)"},
		{"foreach ($needles as $needle)", "foreach ($needles as &$needle)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $key=>$needle)"},
		{"foreach ($needles as $needle)", "foreach ($other as $needle)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $text)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $result)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $_POST)"},
		{"foreach ($needles as $needle)", "foreach ($needles as [$needle])"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "return $needle;"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$result[] += strrpos($text, $needle) === strlen($text) - strlen($needle);"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$result[] =& strrpos($text, $needle) === strlen($text) - strlen($needle);"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$result = strrpos($text, $needle) === strlen($text) - strlen($needle);"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$other[] = strrpos($text, $needle) === strlen($text) - strlen($needle);"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$result[1] = strrpos($text, $needle) === strlen($text) - strlen($needle);"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$result[] = 1;"},
		{"$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);", "$result[] = strrpos($text, $needle) === strlen($text) - strlen($needle);echo 1;"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "custom_search($text, $needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text, $needle,0)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos(haystack:$text,needle:$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos(wrong:$text,needle:$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos(&$text,$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos(...$text,$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($other,$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos(?,$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text,wrong:$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text,&$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text,...$needle)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text,$other)"},
		{"strrpos($text, $needle) === strlen($text) - strlen($needle)", "strrpos($text,?)"},
		{"return $result;", "return $needles;"},
		{"return $result;", "echo $result;"},
		{"$result = [];", "/* preserve */ $result = [];"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if src == sample {
			t.Fatal("no-op boundary mutation")
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding: %s %+v", src, got)
		}
	}
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function strrpos($text,$needle){return 1;}"} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := e.Analyze(syntax.ParseBest("scope.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
}

func TestStatementBodies(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;;}"} {
		f := syntax.ParseBest("single.php", []byte(src), syntax.Options{})
		single(f.Stmts[0])
	}
}

func BenchmarkAlgorithm(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestHostileNamesAndDirectiveCache(t *testing.T) {
	name := "$__custosSuffix" + strings.Repeat("_", 1<<16)
	src := strings.ReplaceAll(sample, "$text", name)
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal("invalid hostile sample")
	}
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal("missing bounded fix")
	}
	if cached := f.Memo(sourceObservabilityKey{}, func() any { t.Fatal("directive scan not cached"); return true }); cached != false {
		t.Fatal(cached)
	}
	var all strings.Builder
	all.WriteString("<?php declare(strict_types=1);\n")
	for i := 0; i < 128; i++ {
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "suffixes", fmt.Sprintf("suffixes%d", i)))
	}
	many := syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(many); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
