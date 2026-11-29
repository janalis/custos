package quadratictwosumsearch

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function has_pair(array $values,int $target){$n=count($values);for($i=0;$i<$n;$i++){for($j=$i+1;$j<$n;$j++){if($values[$i]+$values[$j]===$target){return true;}}}return false;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "QuadraticTwoSumSearch" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestPairBehavior(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("pairs.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := original[:edit.Span.Start] + edit.NewText + original[edit.Span.End:]
	f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
	if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
		t.Fatal(fixed, f.Errors)
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{
		`array(array(),0)`, `array(array(5),10)`, `array(array(0),0)`, `array(array(0,0),0)`, `array(array(1,1),2)`, `array(array(-2,-2),-4)`, `array(array(1,2,3),6)`, `array(array(3,3),6)`, `array(array(-5,2,7,1),-3)`, `array(array(-5,2,7,1),9)`,
		`array(array(PHP_INT_MAX,PHP_INT_MIN),-1)`, `array(array(PHP_INT_MIN,0,1),PHP_INT_MIN)`, `array(array(PHP_INT_MAX,0,-1),PHP_INT_MAX)`, `array(array(PHP_INT_MAX,1),PHP_INT_MAX)`, `array(array(PHP_INT_MIN,-1),PHP_INT_MIN)`, `array(array(PHP_INT_MAX,PHP_INT_MAX),PHP_INT_MAX)`, `array(array(PHP_INT_MIN,PHP_INT_MIN),0)`, `array(array(PHP_INT_MAX,1,-1),0)`, `array(array(PHP_INT_MIN,PHP_INT_MAX,1),-1)`,
		`array(array(1.0,2.0),3)`, `array(array('1','2'),3)`, `array(array('1.5','1.5'),3)`, `array(array(true,1),2)`, `array(array(null,null),0)`, `array(array(false,false),0)`, `array(array('x',1),1)`, `array(array('x'),0)`, `array(array(array(),array()),0)`, `array(array(array(),1),0)`,
		`array(array(1=>1,0=>2),3)`, `array(array('a'=>1,'b'=>2),0)`, `array(array(0=>1,2=>2),1)`, `array(array(&$cell,1),8)`, `array(array(new Observed(1)),0)`, `array(array(new Observed(1),1,2),3)`, `array(array(1,2,new Observed(2)),3)`, `array(array(1,2,array()),3)`,
		`array(array(1,2),'3')`, `array(array(1,2),3.0)`, `array(array(1,2),3.5)`, `array(array(1,2),true)`, `array(array(1,2),null)`, `array(array(1,2),array())`, `array(array(1,2),new stdClass)`, `array(null,0)`,
	}
	setup := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=7;$cases=array(` + strings.Join(cases, ",") + `);mt_srand(173);foreach(array_merge(range(0,30),array(50,80)) as $n){$values=array();for($i=0;$i<$n;$i++){$values[]=mt_rand(-20,20);}foreach(array(-50,-20,-5,-1,0,1,5,20,50) as $target){$cases[]=array($values,$target);}$cases[]=array(array_fill(0,$n,7),14);}foreach($cases as $case){try{echo serialize(invoke($case[0],$case[1]));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array($cases,$cell));echo serialize(has_pair(array(1,2,new Observed(10),new Observed(11)),3));try{echo serialize(has_pair(array(new Observed(20),1,2),3));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}`
	prefix := `function invoke($v,$t){return has_pair($v,$t);} `
	before, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatalf("original: %v %s", err, before)
	}
	after, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("before %q after %q err %v", before, after, err)
	}
}

func BenchmarkTwoSum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
