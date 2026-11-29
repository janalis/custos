package repeatedarraykeymembership

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function keyMembership(array $needles, array $map) {
    $result = [];
    foreach ($needles as $needle) {
        $result[] = in_array($needle, array_keys($map), true);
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
	for _, change := range [][2]string{{"not present", ""}, {"[];", "array();"}, {"in_array(", "\\in_array("}, {"array_keys(", "\\array_keys("}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("keys.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if fx.Risky {
			t.Fatal("key-only expression marked risky")
		}
		ed := fx.Edits()[0]
		if ed.Span != got[0].Span {
			t.Fatal("fix replaced more than the reported membership expression")
		}
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		f := syntax.ParseBest("fixed.php", []byte(out), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(f.Errors)
		}
		if len(e.Analyze(f)) != 0 {
			t.Fatal("remaining opportunity")
		}
		applied := fixing.FixSource(e, "keys.php", []byte(src), fixing.Options{})
		if applied.Applied != 1 || string(applied.Source) != out {
			t.Fatal("safe pipeline did not apply exact expression edit")
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{"function keyMembership", "function &keyMembership"},
		{"array $needles, array $map", "array $needles"},
		{"array $needles", "array &$needles"},
		{"array $map", "array &$map"},
		{"array $map", "array ...$map"},
		{"array $map", "array $map = array()"},
		{"array $needles", "$needles"},
		{"array $map", "string $map"},
		{"$result = [];", "echo 1;"},
		{"$result = [];", "work();"},
		{"$result = [];", "$result += [];"},
		{"$result = [];", "$result =& $other;"},
		{"$result = [];", "$other[0] = [];"},
		{"$result = [];", "$result = [1];"},
		{"$result = [];", "$result = 1;"},
		{"$result", "$map"},
		{"$result", "$_GET"},
		{"foreach ($needles as $needle)", "while (true)"},
		{"foreach ($needles as $needle)", "foreach ($needles as &$needle)"},
		{"foreach ($needles as $needle)", "foreach ($needles as $key=>$needle)"},
		{"foreach ($needles as $needle)", "foreach ($other as $needle)"},
		{"foreach ($needles as $needle)", "foreach ($needles as [$needle])"},
		{"foreach ($needles as $needle)", "foreach ($needles as $map)"},
		{"$result[] = in_array($needle, array_keys($map), true);", "echo 1;"},
		{"$result[] = in_array($needle, array_keys($map), true);", "$result[] += in_array($needle, array_keys($map), true);"},
		{"$result[] = in_array($needle, array_keys($map), true);", "$result = in_array($needle, array_keys($map), true);"},
		{"$result[] = in_array($needle, array_keys($map), true);", "$other[] = in_array($needle, array_keys($map), true);"},
		{"$result[] = in_array($needle, array_keys($map), true);", "$result[1] = in_array($needle, array_keys($map), true);"},
		{"$result[] = in_array($needle, array_keys($map), true);", "$result[] = true;"},
		{"in_array($needle, array_keys($map), true)", "custom_membership($needle,array_keys($map),true)"},
		{"in_array($needle, array_keys($map), true)", "in_array($other,array_keys($map),true)"},
		{"in_array($needle, array_keys($map), true)", "in_array($needle,array_keys($map),false)"},
		{"in_array($needle, array_keys($map), true)", "in_array($needle,array_keys($map),1)"},
		{"in_array($needle, array_keys($map), true)", "in_array($needle,array_keys($map))"},
		{"in_array($needle, array_keys($map), true)", "in_array(needle:$needle,haystack:array_keys($map),strict:true)"},
		{"in_array($needle, array_keys($map), true)", "in_array(&$needle,array_keys($map),true)"},
		{"in_array($needle, array_keys($map), true)", "in_array(...$needle,array_keys($map),true)"},
		{"in_array($needle, array_keys($map), true)", "in_array(?,array_keys($map),true)"},
		{"array_keys($map)", "$map"},
		{"array_keys($map)", "array_keys($other)"},
		{"array_keys($map)", "array_keys($map,null)"},
		{"array_keys($map)", "custom_keys($map)"},
		{"array_keys($map)", "array_keys(wrong:$map)"},
		{"return $result;", "return $map;"},
		{"return $result;", "echo $result;"},
		{"$result = [];", "/* preserve */ $result = [];"},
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
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function in_array($needle,$haystack,$strict){return true;}", "namespace Demo; function array_keys($map){return array();}"} {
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
	src := strings.ReplaceAll(sample, "$map", "$"+strings.Repeat("long", 1<<14))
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
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "keyMembership", fmt.Sprintf("keyMembership%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
