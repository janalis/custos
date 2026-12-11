package repeateddeduplicationscan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function uniqueValues(array $values) { $result=[]; foreach($values as $value) { if(!in_array($value,$result,true)) { $result[]=$value; } } return $result; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	return src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedDeduplicationScan" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	fixed := rewritten(t, example)
	parsed := syntax.ParseBest("a.php", []byte(fixed), syntax.Options{})
	if len(parsed.Errors) > 0 || len(engine(t, phpversion.PHP80).Analyze(parsed)) > 0 {
		t.Fatalf("bad fix %s %v", fixed, parsed.Errors)
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("a.php", []byte(example), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function uniqueValues", "function &uniqueValues"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"array $values", "iterable $values"},
		{"$result=[];", "echo 1;"},
		{"$result=[];", "sort($values);"},
		{"$result=[];", "$result=1;"},
		{"$result=[];", "$result=[1];"},
		{"$result=[];", "$result[0]=[];"},
		{"$result=[];", "/* retain */ $result=[];"},
		{"foreach($values as $value)", "foreach($values as &$value)"},
		{"foreach($values as $value)", "foreach($values as $key=>$value)"},
		{"foreach($values as $value)", "foreach($result as $value)"},
		{"foreach($values as $value)", "foreach($values as [$value])"},
		{"$value)", "$result)"},
		{"if(!in_array($value,$result,true))", "if(true)"},
		{"if(!in_array($value,$result,true))", "if(in_array($value,$result,true))"},
		{"if(!in_array($value,$result,true))", "if(!unknown($value,$result,true))"},
		{"in_array($value,$result,true)", "in_array($value,$result)"},
		{"in_array($value,$result,true)", "in_array(needle:$value,haystack:$result,strict:true)"},
		{"in_array($value,$result,true)", "in_array(...$value,$result,true)"},
		{"in_array($value,$result,true)", "in_array($value,$result,?)"},
		{"in_array($value,$result,true)", "in_array($value,$result,1)"},
		{"in_array($value,$result,true)", "in_array($value,$result,false)"},
		{"in_array($value,$result,true)", "in_array($value,$values,true)"},
		{"in_array($value,$result,true)", "in_array(1,$result,true)"},
		{"$result[]=$value;", "return $value;"},
		{"$result[]=$value;", "$result[]=$result;"},
		{"$result[]=$value;", "$result[1]=$value;"},
		{"$result[]=$value;", "$result=$value;"},
		{"$result[]=$value;", "$result[]=$value;echo 1;"},
		{"if(!in_array($value,$result,true)) { $result[]=$value; }", "echo 1;"},
		{"return $result;", "echo $result;"},
		{"return $result;", "return $values;"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function in_array($a,$b,$c){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionAndSingleStatements(t *testing.T) {
	src := strings.ReplaceAll(example, "$result", "$__custosInts")
	fixed := rewritten(t, src)
	if !strings.Contains(fixed, "$__custos_Ints") {
		t.Fatal("collision")
	}
	src = strings.Replace(example, "{ if(!in_array($value,$result,true)) { $result[]=$value; } }", "if(!in_array($value,$result,true)) $result[]=$value;", 1)
	rewritten(t, src)
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, setup := range []string{
		`$values=array();`, `$values=array(1,1,'1',2,'2','01',1,'1');`, `$values=array(3=>1,9=>2,'a'=>1);`,
		`$values=array(1,true,1,false,null,null);`, `$values=array(1.5,1.5);`, `$values=array(array(1),array(1));`,
		`$o=new Observed;$values=array($o,$o);`, `$values=array(1,new Observed);`, `$x=1;$values=array(&$x,1);`,
		`$values=array(2,1,2);next($values);`, `$values=array('1','01','1','-0','','',"\0",'9223372036854775808','-9223372036854775808','a');`,
		`$x='1';$values=array(&$x,'2',&$x);$out=uniqueValues($values);$x='changed';echo serialize($out);`, `$x=1;$values=array(2,&$x,&$x);$out=uniqueValues($values);$x=7;echo serialize($out);`,
		`$values=array(PHP_INT_MIN,PHP_INT_MAX,0,-1,PHP_INT_MIN);`,
	} {
		invoke := `class Observed {function __destruct(){echo 'destroy';}} ` + setup + `$out=uniqueValues($values);echo serialize(array($out,key($out),current($out)));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %s %v", setup, before, err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("fixed %s: %s %v", setup, after, err)
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", setup, before, after)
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
