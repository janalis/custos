package repeatedsetcontainmentscan

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function containsAll(array $needles, array $haystack) {
    foreach ($needles as $needle) {
        if (!in_array($needle, $haystack, true)) {
            return false;
        }
    }
    return true;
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
	for _, change := range [][2]string{{"not present", ""}, {"$needles", "$__custosContainmentSeen"}, {"in_array($needle, $haystack, true)", "\\in_array($needle, $haystack, true)"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("containment.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if !fx.Risky {
			t.Fatal("missing risky classification")
		}
		ed := fx.Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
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
		{"function containsAll", "function &containsAll"},
		{"array $needles, array $haystack", "array $needles"},
		{"array $needles", "array &$needles"},
		{"array $haystack", "array &$haystack"},
		{"array $haystack", "array ...$haystack"},
		{"array $haystack", "array $haystack = array()"},
		{"array $needles", "$needles"},
		{"array $needles", "string $needles"},
		{"array $haystack", "string $haystack"},
		{"$haystack", "$_POST"},
		{"foreach ($needles as $needle)", "while (true)"},
		{"foreach ($needles as $needle)", "foreach ($needles as &$needle)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $key=>$needle)"},
		{"foreach ($needles as $needle)", "foreach ($other as $needle)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $haystack)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $_POST)"},
		{"foreach ($needles as $needle)", "foreach ($needles as [$needle])"},
		{"if (!in_array($needle, $haystack, true))", "while (true)"},
		{"!in_array($needle, $haystack, true)", "in_array($needle, $haystack, true)"},
		{"!in_array($needle, $haystack, true)", "-in_array($needle, $haystack, true)"},
		{"!in_array($needle, $haystack, true)", "!isset($needle)"},
		{"in_array($needle, $haystack, true)", "custom_membership($needle, $haystack, true)"},
		{"in_array($needle, $haystack, true)", "in_array($needle, $haystack)"},
		{"in_array($needle, $haystack, true)", "in_array(needle:$needle,haystack:$haystack,strict:true)"},
		{"in_array($needle, $haystack, true)", "in_array(wrong:$needle,haystack:$haystack,strict:true)"},
		{"in_array($needle, $haystack, true)", "in_array(&$needle,$haystack,true)"},
		{"in_array($needle, $haystack, true)", "in_array(...$needle,$haystack,true)"},
		{"in_array($needle, $haystack, true)", "in_array(?,$haystack,true)"},
		{"in_array($needle, $haystack, true)", "in_array($other,$haystack,true)"},
		{"in_array($needle, $haystack, true)", "in_array($needle,$other,true)"},
		{"in_array($needle, $haystack, true)", "in_array($needle,$haystack,false)"},
		{"in_array($needle, $haystack, true)", "in_array($needle,$haystack,1)"},
		{"return false;", "echo 1;"},
		{"return false;", "return true;"},
		{"return true;", "echo 1;"},
		{"return true;", "return false;"},
		{"foreach ($needles as $needle)", "/* preserve */ foreach ($needles as $needle)"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if src == sample {
			t.Fatal("no-op mutation")
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding: %s %+v", src, got)
		}
	}
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function in_array($needle,$haystack,$strict){return true;}"} {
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
	src := strings.ReplaceAll(sample, "$needles", "$__custosContainment"+strings.Repeat("_", 1<<16))
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal("invalid hostile sample")
	}
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal("missing bounded fix")
	}
	if cached := f.Memo(ticksKey{}, func() any { t.Fatal("directive scan not cached"); return true }); cached != false {
		t.Fatal(cached)
	}
	var all strings.Builder
	all.WriteString("<?php declare(strict_types=1);\n")
	for i := 0; i < 128; i++ {
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "containsAll", fmt.Sprintf("containsAll%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
