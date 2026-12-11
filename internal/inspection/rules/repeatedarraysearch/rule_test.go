package repeatedarraysearch

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function positions(array $needles,array $haystack) { $result=[]; foreach($needles as $needle) { $result[]=array_search($needle,$haystack,true); } return $result; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedArraySearch" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, v := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(example), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(example, "{ $result[]=array_search($needle,$haystack,true); }", "$result[]=array_search($needle,$haystack,true);", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function positions", "function &positions"},
		{"array $needles", "array &$needles"},
		{"array $needles", "array ...$needles"},
		{"array $needles", "array $needles=[]"},
		{"array $needles", "$needles"},
		{"array $needles", "iterable $needles"},
		{"$result=[];", "echo 1;"},
		{"$result=[];", "sort($needles);"},
		{"$result=[];", "$result=1;"},
		{"$result=[];", "$result=[1];"},
		{"$result=[];", "$result[0]=[];"},
		{"$result=[];", "/* retain */ $result=[];"},
		{"foreach($needles as $needle)", "foreach($needles as &$needle)"},
		{"foreach($needles as $needle)", "foreach($needles as $key=>$needle)"},
		{"foreach($needles as $needle)", "foreach($haystack as $needle)"},
		{"foreach($needles as $needle)", "foreach($needles as [$needle])"},
		{"foreach($needles as $needle)", "foreach($needles as $result)"},
		{"array_search($needle,$haystack,true)", "unknown($needle,$haystack,true)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack)"},
		{"array_search($needle,$haystack,true)", "array_search(needle:$needle,haystack:$haystack,strict:true)"},
		{"array_search($needle,$haystack,true)", "array_search(...$needle,$haystack,true)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack,?)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack,1)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack,false)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$needles,true)"},
		{"array_search($needle,$haystack,true)", "array_search(1,$haystack,true)"},
		{"$result[]=array_search($needle,$haystack,true);", "return 1;"},
		{"$result[]=array_search($needle,$haystack,true);", "$result[1]=array_search($needle,$haystack,true);"},
		{"$result[]=array_search($needle,$haystack,true);", "$result=array_search($needle,$haystack,true);"},
		{"$result[]=array_search($needle,$haystack,true);", "$result[]=array_search($needle,$haystack,true);echo 1;"},
		{"return $result;", "echo $result;"},
		{"return $result;", "return $needles;"},
		{"$result", "$_GET"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function array_search($a,$b,$c){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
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

func TestDeclareCheckIsMemoized(t *testing.T) {
	for _, source := range []string{"<?php function f() {}", "<?php declare(ticks=1); function f() {}"} {
		file := syntax.ParseBest("a.php", []byte(source), syntax.Options{})
		want := strings.Contains(source, "declare")
		first, second := hasDeclare(file), hasDeclare(file)
		if first != want || second != want {
			t.Fatal(source)
		}
	}
}
