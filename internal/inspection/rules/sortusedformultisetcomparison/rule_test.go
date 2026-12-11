package sortusedformultisetcomparison

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function sameValues(array $left,array $right) { sort($left); sort($right); return $left===$right; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func reports(t testing.TB, v phpversion.Version, src string) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "SortUsedForMultisetComparison" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, src := range []string{example, strings.ReplaceAll(example, "sort(", "rsort(")} {
		reports(t, phpversion.PHP80, src)
		reports(t, phpversion.PHP74, src)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"sort($left);", "sort(1);"},
		{"function sameValues", "function &sameValues"},
		{"array $left", "array &$left"},
		{"array $left", "array ...$left"},
		{"array $left", "array $left=[]"},
		{"array $left", "$left"},
		{"array $left", "iterable $left"},
		{"sort($left);", "echo 1;"},
		{"sort($left);", "unknown($left);"},
		{"sort($left);", "sort($right);"},
		{"sort($left);", "sort($left,SORT_NUMERIC);"},
		{"sort($left);", "sort(array:$left);"},
		{"sort($left);", "sort(...$left);"},
		{"sort($left);", "sort(?);"},
		{"sort($right);", "sort($left);"},
		{"sort($right);", "rsort($right);"},
		{"sort($right);", "unknown($right);"},
		{"return $left===$right;", "echo 1;"},
		{"return $left===$right;", "return true;"},
		{"return $left===$right;", "return $left==$right;"},
		{"return $left===$right;", "return $left===$left;"},
		{"$left", "$_GET"},
		{"$right", "$left"},
		{"sort($left);", "/* retain */sort($left);"},
	}
	e := engine(t, phpversion.PHP86)
	for _, change := range changes {
		src := strings.ReplaceAll(example, change[0], change[1])
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("bad test %s %v", src, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Errorf("reported %s", src)
		}
	}
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function sort($a){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestOperandOrderAndStrictTypes(t *testing.T) {
	reports(t, phpversion.PHP80, strings.Replace(example, "$left===$right", "$right===$left", 1))
	reports(t, phpversion.PHP80, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
}

func TestTicksMemo(t *testing.T) {
	file := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	first, second := hasTicks(file), hasTicks(file)
	if first || second {
		t.Fatal("ticks")
	}
}

func BenchmarkAlgorithm(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
