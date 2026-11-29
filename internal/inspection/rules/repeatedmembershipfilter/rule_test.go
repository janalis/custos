package repeatedmembershipfilter

import (
	"os/exec"
	"strconv"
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
	if New().ID() != "RepeatedMembershipFilter" || len(New().Kinds()) != 2 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, exclude := range []bool{false, true} {
		src := example
		if exclude {
			src = strings.Replace(src, "if(in_array", "if(!in_array", 1)
		}
		fixed := rewritten(t, src)
		parsed := syntax.ParseBest("a.php", []byte(fixed), syntax.Options{})
		if len(parsed.Errors) > 0 || len(engine(t, phpversion.PHP80).Analyze(parsed)) > 0 {
			t.Fatalf("bad fix %s %v", fixed, parsed.Errors)
		}
		got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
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

func TestCollisionAndSingleStatement(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$result", "$__custosMembershipFilterSeen"))
	if !strings.Contains(fixed, "$__custosMembershipFilter1Seen") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ if(in_array($value,$right,true)) { $result[]=$value; } }", "if(in_array($value,$right,true)) $result[]=$value;", 1)
	rewritten(t, src)
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, exclude := range []bool{false, true} {
		src := example
		if exclude {
			src = strings.Replace(src, "if(in_array", "if(!in_array", 1)
		}
		fixed := rewritten(t, src)
		for _, setup := range []string{
			`$left=array();$right=array();`, `$left=array(1,1,'1',2,'2',9,1);$right=array(1,'2',1);`,
			`$left=array(1,2,3);$right=array(''=>1,0=>2,'last'=>3,'again'=>1);`, `$left=array('01',1,'1');$right=array('zero'=>'01',9=>1,11=>'1');`,
			`$left=array(true,null);$right=array(true,null);`, `$left=array(1.5);$right=array(1.5);`,
			`$left=array(array(1));$right=array(array(1));`, `$o=new Observed;$left=array($o);$right=array($o);`,
			`$left=array(1);$right=array(1,new Observed);`, `$left=array();$right=array(new Observed);`,
			`$x=1;$left=array(&$x);$right=array(1);`, `$x=1;$left=array(1);$right=array(&$x,1);`,
			`$left=array(2,1);$right=array(1,2,3);next($left);next($right);`,
		} {
			invoke := `class Observed {function __destruct(){echo 'destroy';}} ` + setup + `$out=filtered($left,$right);echo serialize(array($out,key($out),current($out)));`
			before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("original %s: %s %v", setup, before, err)
			}
			after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("fixed %s: %s %v", setup, after, err)
			}
			if string(before) != string(after) {
				t.Errorf("exclude%v %s: %s != %s", exclude, setup, before, after)
			}
		}
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosMembershipFilter")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Seen=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosMembershipFilter5000" {
		t.Fatal(got)
	}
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
