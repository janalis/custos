package nestedequalpaircount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function matchingPairs(array $left,array $right) { $total=0; foreach($left as $a) { foreach($right as $b) { if($a===$b) { $total++; } } } return $total; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func reported(t testing.TB, src string, v phpversion.Version) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "NestedEqualPairCount" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	reported(t, example, phpversion.PHP80)
	reported(t, example, phpversion.PHP74)
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function matchingPairs", "function &matchingPairs"},
		{"array $left", "array &$left"},
		{"array $left", "array ...$left"},
		{"array $left", "array $left=[]"},
		{"array $left", "$left"},
		{"array $left", "iterable $left"},
		{"$total=0;", "echo 1;"},
		{"$total=0;", "sort($left);"},
		{"$total=0;", "$total=1;"},
		{"$total=0;", "$total='0';"},
		{"$total=0;", "$total[0]=0;"},
		{"$total=0;", "/* retain */$total=0;"},
		{"foreach($left as $a)", "while(true)"},
		{"foreach($left as $a)", "foreach($left as &$a)"},
		{"foreach($left as $a)", "foreach($left as $key=>$a)"},
		{"foreach($left as $a)", "foreach($right as $a)"},
		{"foreach($left as $a)", "foreach($left as [$a])"},
		{"foreach($right as $b)", "while(true)"},
		{"foreach($right as $b)", "foreach($right as &$b)"},
		{"foreach($right as $b)", "foreach($right as $key=>$b)"},
		{"foreach($right as $b)", "foreach($left as $b)"},
		{"if($a===$b)", "if(true)"},
		{"if($a===$b)", "if($a==$b)"},
		{"if($a===$b)", "if($a===$a)"},
		{"if($a===$b) { $total++; }", "echo 1;"},
		{"$total++;", "return true;"},
		{"$total++;", "$total--;"},
		{"$total++;", "$total+=1;"},
		{"$total++;", "$a++;"},
		{"$total++;", "$total++;echo 1;"},
		{"return $total;", "echo $total;"},
		{"return $total;", "return $left;"},
		{"$total", "$_GET"},
		{"$total", "$a"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestSingleStatementsAndStrictTypes(t *testing.T) {
	reported(t, strings.Replace(example, "{ if($a===$b) { $total++; } }", "if($a===$b) $total++;", 1), phpversion.PHP80)
	reported(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1), phpversion.PHP80)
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
