package handwrittenquadraticsort

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function ordered(array $items) {
    $n = count($items);
    for ($i = 0; $i < $n; $i++) {
        for ($j = 0; $j < $n - $i - 1; $j++) {
            if ($items[$j] > $items[$j + 1]) {
                $saved = $items[$j];
                $items[$j] = $items[$j + 1];
                $items[$j + 1] = $saved;
            }
        }
    }
    return $items;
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
	for _, change := range [][2]string{{"not present", ""}, {"$i < $n;", "$i < $n - 1;"}, {"$n - $i - 1", "$n - 1"}, {" > ", " < "}, {"$i++", "++$i"}, {"$j++", "++$j"}, {"$saved", "$__custosBubble"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		f := syntax.ParseBest("sort.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(f.Errors)
		}
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(f)
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if !fx.Risky {
			t.Fatal("unguarded risky fix")
		}
		edit := fx.Edits()[0]
		out := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		if strings.Contains(out, "%!") {
			t.Fatal(out)
		}
		parsed := syntax.ParseBest("fixed.php", []byte(out), syntax.Options{})
		if len(parsed.Errors) != 0 {
			t.Fatal(out, parsed.Errors)
		}
		if len(e.Analyze(parsed)) != 0 {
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
		{"count($items)", "count(wrong: $items)"},
		{"count($items)", "count(...$items)"},
		{"count($items)", "count(&$items)"},
		{"count($items)", "count($items, ...)"},
		{"function ordered", "function &ordered"},
		{"array $items", "array &$items"},
		{"array $items", "array ...$items"},
		{"array $items", "array $items = array()"},
		{"array $items", "$items"},
		{"array $items", "object $items"},
		{"array $items", "array $items, $other"},
		{"$n = count($items);", "echo 1;"},
		{"$n = count($items);", "work();"},
		{"$n = count($items);", "[$n] = count($items);"},
		{"$n = count($items);", "$n = 1;"},
		{"$n = count($items);", "$n = count($other);"},
		{"$n = count($items);", "$n = count($items,COUNT_RECURSIVE);"},
		{"$n = count($items);", "$n = custom_count($items);"},
		{"$n = count($items);", "$n =& count($items);"},
		{"$n = count($items);", "$n += count($items);"},
		{"for ($i = 0; $i < $n; $i++)", "while (true)"},
		{"$i = 0;", "$i = 1;"},
		{"$i = 0;", "$i = 0, $extra = 1;"},
		{"$i = 0;", "$i;"},
		{"$i < $n;", "$i <= $n;"},
		{"$i < $n;", "$other < $n;"},
		{"$i < $n;", "true;"},
		{"$i++", "$i += 1"},
		{"$i++", "$i--"},
		{"$i++", "$other++"},
		{"$i < $n;", "$i < $n - 2;"},
		{"$i < $n;", "$i < $n + 1;"},
		{"for ($j = 0; $j < $n - $i - 1; $j++)", "while (true)"},
		{"$j = 0;", "$j = 1;"},
		{"$n - $i - 1", "$n + $i - 1"},
		{"$n - $i - 1", "$n - $i + 1"},
		{"$n - $i - 1", "$n - $other - 1"},
		{"$n - $i - 1", "$other - $i - 1"},
		{"$n - $i - 1", "$n - $i - 2"},
		{"if ($items[$j] > $items[$j + 1])", "while ($items[$j] > $items[$j + 1])"},
		{"$items[$j] > $items[$j + 1]", "true"},
		{"$items[$j] > $items[$j + 1]", "$items[$j] >= $items[$j + 1]"},
		{"$items[$j] > $items[$j + 1]", "$other[$j] > $items[$j + 1]"},
		{"$items[$j] > $items[$j + 1]", "$items[$j+2] > $items[$j + 1]"},
		{"$items[$j] > $items[$j + 1]", "$items[$j] > $items[$j + 2]"},
		{"$items[$j] > $items[$j + 1]", "$items > $items[$j + 1]"},
		{"$saved = $items[$j];", "echo 1;"},
		{"$saved = $items[$j];", "$saved =& $items[$j];"},
		{"$saved = $items[$j];", "$saved += $items[$j];"},
		{"$saved = $items[$j];", "$saved = $items[$j+1];"},
		{"$saved = $items[$j];", "$saved = $items[$j]; echo 1;"},
		{"$saved = $items[$j];", "$other[0] = $items[$j];"},
		{"$items[$j] = $items[$j + 1];", "$items[$j] = $items[$j + 2];"},
		{"$items[$j + 1] = $saved;", "$items[$j + 1] = $other;"},
		{"$saved", "$n"},
		{"$saved", "$_GET"},
		{"return $items;", "return $other;"},
		{"return $items;", "echo $items;"},
		{"$n = count", "/* preserve */ $n = count"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		f := syntax.ParseBest("bounds.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding: %s %+v", src, got)
		}
	}
	if got := e.Analyze(syntax.ParseBest("ticks.php", []byte(strings.Replace(sample, "<?php", "<?php declare(ticks=1);", 1)), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	if got := e.Analyze(syntax.ParseBest("shadow.php", []byte(strings.Replace(sample, "<?php", "<?php namespace Demo; function count($x) {return 1;}", 1)), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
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

func TestStatementBody(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;;}"} {
		f := syntax.ParseBest("single.php", []byte(src), syntax.Options{})
		single(f.Stmts[0])
	}
}
