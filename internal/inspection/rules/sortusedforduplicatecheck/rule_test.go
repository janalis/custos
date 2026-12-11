package sortusedforduplicatecheck

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function duplicates(array $items) {
    sort($items);
    for ($i = 1; $i < count($items); $i++) {
        if ($items[$i] === $items[$i - 1]) {
            return true;
        }
    }
    return false;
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
	for _, change := range [][2]string{{"not present", ""}, {"sort($items)", "rsort($items)"}, {"sort($items)", "\\sort($items)"}, {"$items", "$__custosKey"}, {"{\n    sort", "{ sort"}, {"$i++", "++$i"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("duplicates.php", []byte(src), syntax.Options{}))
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
		{"function duplicates", "function &duplicates"},
		{"array $items", "array &$items"},
		{"array $items", "array ...$items"},
		{"array $items", "array $items = array()"},
		{"array $items", "$items"},
		{"array $items", "string $items"},
		{"array $items", "array $items, $other"},
		{"$items", "$_POST"},
		{"sort($items);", "echo 1;"},
		{"sort($items);", "$items = 1;"},
		{"sort($items)", "custom_sort($items)"},
		{"sort($items)", "sort($items,SORT_NUMERIC)"},
		{"sort($items)", "sort(array:$items)"},
		{"sort($items)", "sort(wrong:$items)"},
		{"sort($items)", "sort(&$items)"},
		{"sort($items)", "sort(...$items)"},
		{"sort($items)", "sort($other)"},
		{"sort($items)", "sort(...)"},
		{"sort($items)", "sort(?)"},
		{"for ($i = 1; $i < count($items); $i++)", "while (true)"},
		{"$i = 1;", "$i = 0;"},
		{"$i = 1;", "$i;"},
		{"$i = 1;", "$i += 1;"},
		{"$i = 1;", "$i =& $other;"},
		{"$i = 1;", "$i = 1, $j = 0;"},
		{"$i = 1;", "$items = 1;"},
		{"$i = 1;", "$_GET = 1;"},
		{"$i = 1;", "$other[0] = 1;"},
		{"$i < count($items)", "true"},
		{"$i < count($items)", "$i <= count($items)"},
		{"$i < count($items)", "$other < count($items)"},
		{"count($items)", "10"},
		{"count($items)", "custom_count($items)"},
		{"count($items)", "count($items,COUNT_RECURSIVE)"},
		{"count($items)", "count(value:$items)"},
		{"count($items)", "count(wrong:$items)"},
		{"count($items)", "count(&$items)"},
		{"count($items)", "count(...$items)"},
		{"count($items)", "count($other)"},
		{"count($items)", "count(...)"},
		{"count($items)", "count(?)"},
		{"$i++", "$i += 1"},
		{"$i++", "$i--"},
		{"$i++", "$other++"},
		{"if ($items[$i] === $items[$i - 1])", "while (true)"},
		{"$items[$i] === $items[$i - 1]", "true"},
		{"$items[$i] === $items[$i - 1]", "$items[$i] == $items[$i - 1]"},
		{"$items[$i] === $items[$i - 1]", "$items === $items[$i - 1]"},
		{"$items[$i] === $items[$i - 1]", "$other[$i] === $items[$i - 1]"},
		{"$items[$i] === $items[$i - 1]", "$items[$other] === $items[$i - 1]"},
		{"$items[$i] === $items[$i - 1]", "$items[$i] === $items[$i - 2]"},
		{"$items[$i] === $items[$i - 1]", "$items[$i] === $items[$i + 1]"},
		{"$items[$i] === $items[$i - 1]", "$items[$i] === $items[$other - 1]"},
		{"return true;", "echo 1;"},
		{"return true;", "return false;"},
		{"return false;", "echo 1;"},
		{"return false;", "return true;"},
		{"return true;", "return 1;"},
		{"sort($items);", "/* preserve */ sort($items);"},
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
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function sort(&$value){return true;}", "namespace Demo; function count($value){return 1;}"} {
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
	src := strings.ReplaceAll(sample, "$items", "$__custos"+strings.Repeat("_", 1<<16))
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
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "duplicates", fmt.Sprintf("duplicates%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
