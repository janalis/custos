package quadraticequalpaircount

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function pairs(array $values) { $total=0; $n=count($values); for($i=0;$i<$n;$i++) { for($j=$i+1;$j<$n;$j++) { if($values[$i]===$values[$j]) { $total++; } } } return $total; }`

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
	if New().ID() != "QuadraticEqualPairCount" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	reports(t, phpversion.PHP80, example)
	reports(t, phpversion.PHP74, example)
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function pairs", "function &pairs"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"array $values", "iterable $values"},
		{"$total=0;", "echo 1;"},
		{"$total=0;", "sort($values);"},
		{"$total=0;", "$total=1;"},
		{"$total=0;", "$total='0';"},
		{"$total=0;", "$total[0]=0;"},
		{"$total=0;", "/* retain */ $total=0;"},
		{"$n=count($values);", "echo 1;"},
		{"count($values)", "unknown($values)"},
		{"count($values)", "count($values,1)"},
		{"count($values)", "count(value:$values)"},
		{"count($values)", "count(...$values)"},
		{"count($values)", "count(?)"},
		{"count($values)", "count($total)"},
		{"for($i=0;$i<$n;$i++)", "while(true)"},
		{"for($i=0;$i<$n;$i++)", "for(;;)"},
		{"for($i=0;$i<$n;$i++)", "for($i;$i<$n;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=1;$i<$n;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<=$n;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<$total;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<$n;$i+=1)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<$n;$i--)"},
		{"for($j=$i+1;$j<$n;$j++)", "while(true)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=0;$j<$n;$j++)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=$i-1;$j<$n;$j++)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=$i+2;$j<$n;$j++)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=$i+1;$j<$n;$j--)"},
		{"if($values[$i]===$values[$j])", "if(true)"},
		{"if($values[$i]===$values[$j])", "if($values[$i]==$values[$j])"},
		{"if($values[$i]===$values[$j])", "if($values[$i]===$values[$i])"},
		{"if($values[$i]===$values[$j]) { $total++; }", "echo 1;"},
		{"$total++;", "return true;"},
		{"$total++;", "$total--;"},
		{"$total++;", "$total+=1;"},
		{"$total++;", "$i++;"},
		{"$total++;", "$total++;echo 1;"},
		{"return $total;", "echo $total;"},
		{"return $total;", "return $n;"},
		{"$total", "$_GET"},
		{"$total", "$i"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function count($a){return 0;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestSingleStatementsAndStrictTypes(t *testing.T) {
	reports(t, phpversion.PHP80, strings.Replace(example, "{ if($values[$i]===$values[$j]) { $total++; } }", "if($values[$i]===$values[$j]) $total++;", 1))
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
