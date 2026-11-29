package repeatedwindowdistinctcount

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function distinctWindows(array $items, int $width) {
    $result = [];
    for ($i = 0; $i <= count($items) - $width; $i++) {
        $result[] = count(array_unique(array_slice($items, $i, $width)));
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
	for _, change := range [][2]string{{"not present", ""}, {"$items", "$__custosWindowDistinctValues"}, {"[];", "array();"}, {"$i++", "++$i"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("windows.php", []byte(src), syntax.Options{}))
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
		{"function distinctWindows", "function &distinctWindows"},
		{"array $items, int $width", "array $items"},
		{"array $items", "array &$items"},
		{"int $width", "int &$width"},
		{"int $width", "int ...$width"},
		{"int $width", "int $width = 1"},
		{"array $items", "$items"},
		{"array $items", "string $items"},
		{"int $width", "string $width"},
		{"$width", "$_POST"},
		{"$result = [];", "echo 1;"},
		{"$result = [];", "work();"},
		{"$result = [];", "$result += [];"},
		{"$result = [];", "$result =& $other;"},
		{"$result = [];", "$other[0] = [];"},
		{"$result = [];", "$result = [1];"},
		{"$result = [];", "$result = 1;"},
		{"$result", "$items"},
		{"$result", "$width"},
		{"for ($i = 0; $i <= count($items) - $width; $i++)", "while (true)"},
		{"$i = 0;", "$i = 0,$j=0;"},
		{"$i = 0;", "$i;"},
		{"$i = 0;", "$i += 0;"},
		{"$i = 0;", "$i =& $other;"},
		{"$i = 0;", "$i = 1;"},
		{"$i = 0;", "$i = '0';"},
		{"$i = 0;", "$other[0] = 0;"},
		{"$i = 0;", "$items = 0;"},
		{"$i <= count($items) - $width", "true"},
		{"$i <= count($items) - $width", "$i < count($items) - $width"},
		{"$i <= count($items) - $width", "$other <= count($items) - $width"},
		{"count($items) - $width", "count($items)"},
		{"count($items) - $width", "count($items) + $width"},
		{"count($items) - $width", "count($items) - $other"},
		{"count($items)", "count($other)"},
		{"count($items)", "custom_count($items)"},
		{"count($items)", "count(wrong:$items)"},
		{"count($items)", "count(...$items)"},
		{"$i++", "$i += 1"},
		{"$i++", "$i--"},
		{"$i++", "$other++"},
		{"$result[] = count(array_unique(array_slice($items, $i, $width)));", "echo 1;"},
		{"$result[] = count(array_unique(array_slice($items, $i, $width)));", "$result[] += count(array_unique(array_slice($items, $i, $width)));"},
		{"$result[] = count(array_unique(array_slice($items, $i, $width)));", "$result = count(array_unique(array_slice($items, $i, $width)));"},
		{"$result[] = count(array_unique(array_slice($items, $i, $width)));", "$other[] = count(array_unique(array_slice($items, $i, $width)));"},
		{"$result[] = count(array_unique(array_slice($items, $i, $width)));", "$result[1] = count(array_unique(array_slice($items, $i, $width)));"},
		{"count(array_unique(array_slice($items, $i, $width)))", "array_unique(array_slice($items, $i, $width))"},
		{"array_unique(array_slice($items, $i, $width))", "array_slice($items, $i, $width)"},
		{"array_slice($items, $i, $width)", "$items"},
		{"array_unique(array_slice($items, $i, $width))", "array_unique(array_slice($items, $i, $width), SORT_NUMERIC)"},
		{"array_slice($items, $i, $width)", "array_slice($items, $i, $width, true)"},
		{"array_slice($items, $i, $width)", "array_slice($other, $i, $width)"},
		{"array_slice($items, $i, $width)", "array_slice($items, $other, $width)"},
		{"array_slice($items, $i, $width)", "array_slice($items, $i, $other)"},
		{"array_slice($items, $i, $width)", "array_slice(array:$items,offset:$i,length:$width)"},
		{"array_slice($items, $i, $width)", "array_slice(&$items,$i,$width)"},
		{"array_slice($items, $i, $width)", "array_slice(...$items,$i,$width)"},
		{"array_slice($items, $i, $width)", "array_slice(?,$i,$width)"},
		{"return $result;", "return $items;"},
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
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function count($value){return 1;}", "namespace Demo; function array_slice($array,$offset,$length){return array();}", "namespace Demo; function array_unique($array){return $array;}"} {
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
	src := strings.ReplaceAll(sample, "$items", "$__custosWindowDistinct"+strings.Repeat("_", 1<<16))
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
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "distinctWindows", fmt.Sprintf("distinctWindows%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
