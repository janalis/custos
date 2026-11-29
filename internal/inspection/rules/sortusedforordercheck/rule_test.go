package sortusedforordercheck

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function ordered(array $items) {
    $copy = $items;
    sort($copy);
    return $copy === $items;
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
	for _, change := range [][2]string{{"not present", ""}, {"$copy === $items", "$items === $copy"}, {"sort($copy)", "rsort($copy)"}, {"sort($copy)", "\\sort($copy)"}, {"$items", "$__custosOrderPrevious"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("order.php", []byte(src), syntax.Options{}))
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
		{"function ordered", "function &ordered"},
		{"array $items", "array &$items"},
		{"array $items", "array ...$items"},
		{"array $items", "array $items = array()"},
		{"array $items", "$items"},
		{"array $items", "string $items"},
		{"array $items", "array $items, $other"},
		{"$copy = $items;", "echo 1;"},
		{"$copy = $items;", "work();"},
		{"$copy = $items;", "$copy += $items;"},
		{"$copy = $items;", "$copy =& $items;"},
		{"$copy = $items;", "$other[0] = $items;"},
		{"$copy = $items;", "$copy = $other;"},
		{"$copy", "$items"},
		{"$copy", "$_GET"},
		{"sort($copy);", "return true;"},
		{"sort($copy);", "$copy = 1;"},
		{"sort($copy)", "custom_sort($copy)"},
		{"sort($copy)", "sort($copy,SORT_NUMERIC)"},
		{"sort($copy)", "sort(array:$copy)"},
		{"sort($copy)", "sort(wrong:$copy)"},
		{"sort($copy)", "sort(&$copy)"},
		{"sort($copy)", "sort(...$copy)"},
		{"sort($copy)", "sort($items)"},
		{"sort($copy)", "sort(...)"},
		{"sort($copy)", "sort(?)"},
		{"return $copy === $items;", "echo $copy;"},
		{"return $copy === $items;", "return true;"},
		{"$copy === $items", "$copy == $items"},
		{"$copy === $items", "$other === $items"},
		{"$copy === $items", "$copy === $other"},
		{"$copy === $items", "$items === $items"},
		{"$copy === $items", "$copy === $copy"},
		{"$copy = $items;", "/* preserve */ $copy = $items;"},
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
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function sort(&$value){return true;}"} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := e.Analyze(syntax.ParseBest("scope.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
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
	src := strings.ReplaceAll(sample, "$items", "$__custosOrder"+strings.Repeat("_", 1<<16))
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
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "ordered", fmt.Sprintf("ordered%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
