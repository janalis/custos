package repeatedmembershipfilter

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function filtered(array $left,array $right) { $result=[]; foreach($left as $value) { if(in_array($value,$right,true)) { $result[]=$value; } } return $result; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func reported(t testing.TB, v phpversion.Version, src string) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedMembershipFilter" || len(New().Kinds()) != 2 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, exclude := range []bool{false, true} {
		src := example
		if exclude {
			src = strings.Replace(src, "if(in_array", "if(!in_array", 1)
		}
		reported(t, phpversion.PHP80, src)
		reported(t, phpversion.PHP74, src)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"foreach($left as $value)", "foreach($left as &$value)"},
		{"foreach($left as $value)", "foreach($right as $value)"},
		{"foreach($left as $value)", "foreach($left as [$value])"},
		{"foreach($left as $value)", "foreach($left as $result)"},
		{"in_array($value,$right,true)", "unknown($value,$right,true)"},
		{"in_array($value,$right,true)", "in_array($value,$right)"},
		{"in_array($value,$right,true)", "in_array(needle:$value,haystack:$right,strict:true)"},
		{"in_array($value,$right,true)", "in_array(...$value,$right,true)"},
		{"in_array($value,$right,true)", "in_array($value,$right,?)"},
		{"in_array($value,$right,true)", "in_array($value,$right,1)"},
		{"in_array($value,$right,true)", "in_array($value,$right,false)"},
		{"in_array($value,$right,true)", "in_array($value,$left,true)"},
		{"if(in_array($value,$right,true))", "if(true)"},
		{"if(in_array($value,$right,true))", "if(+in_array($value,$right,true))"},
		{"if(in_array($value,$right,true)) { $result[]=$value; }", "echo 1;"},
		{"$result[]=$value;", "return $value;"},
		{"$result[]=$value;", "$result[1]=$value;"},
		{"$result[]=$value;", "$result=$value;"},
		{"$result[]=$value;", "$result[]=$right;"},
		{"$result[]=$value;", "$result[]=$value;echo 1;"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php namespace Other; function in_array($a,$b,$c){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestSingleStatement(t *testing.T) {
	src := strings.Replace(example, "{ if(in_array($value,$right,true)) { $result[]=$value; } }", "if(in_array($value,$right,true)) $result[]=$value;", 1)
	reported(t, phpversion.PHP80, src)
	file := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	first, second := hasDeclare(file), hasDeclare(file)
	if first || second {
		t.Fatal("declare")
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
