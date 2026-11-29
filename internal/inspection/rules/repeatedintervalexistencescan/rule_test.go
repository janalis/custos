package repeatedintervalexistencescan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=false;foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}$result[]=$count;}return $result;}`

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
	if r.ID() != "RepeatedIntervalExistenceScan" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
}

func TestIntervalBehavior(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("intervals.php", []byte(original), syntax.Options{}))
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
		`array(array(),array(array(),new LazyQuery))`, `array(array(1),array(array(0,1),array(2,1)))`, `array(array(1,2,3),array())`, `array(array(1,2,3),array(array(0,2)))`,
		`array(array(1,2,3),array_fill(0,3,array(0)))`, `array(array(1,2,3),array_fill(0,3,array(array())))`, `array(array(1,2,3),array_fill(0,3,new QueryAccess))`, `array(array(1,2,3),array_fill(0,3,new LazyQuery))`, `array(array(1,2,3),array_fill(0,3,array(0,2,new Observed(1))))`, `array(array(1,2,3),array_fill(0,3,0))`,
		`array(array(1,2,3),array_fill(0,3,array('1','2')))`, `array(array(1,2,3),array_fill(0,3,array('a','z')))`, `array(array(1,2,3),array_fill(0,3,array(1.2,2.8)))`, `array(array(1,2,3),array_fill(0,3,array(null,true)))`, `array(array(1,2,3),array_fill(0,3,array(NAN,INF)))`, `array(array(1,2,3),array_fill(0,3,array(new Observed(2),new Observed(3))))`,
		`array(array(&$cell,2,3),array_fill(0,3,array(0,2)))`, `array(array(1,2),array(&$q,array(0,2)))`, `array(array(1,2,3),array_fill(0,3,array(&$lo,&$hi)))`,
		`array(array(1.2,2.3,3.4),array_fill(0,3,array(0,2)))`, `array(array(1,'2','1a'),array_fill(0,3,array(0,3)))`, `array(array(null,true,false),array_fill(0,3,array(0,1)))`, `array(array(NAN,INF,-INF),array_fill(0,3,array(-1,1)))`, `array(array(new Observed(1),new Observed(2),new Observed(3)),array_fill(0,3,array(0,2)))`,
	}
	setup := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}class QueryAccess implements ArrayAccess{function offsetExists($o):bool{return true;}function offsetGet($o):mixed{echo 'get'.$o;return $o===0?0:2;}function offsetSet($o,$v):void{}function offsetUnset($o):void{}}class LazyQuery extends QueryAccess{function offsetGet($o):mixed{echo 'lazy'.$o;if($o===1){throw new RuntimeException('unused upper');}return PHP_INT_MAX;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$q=array(0,1);$lo=0;$hi=2;$cases=array(` + strings.Join(cases, ",") + `);mt_srand(191);foreach(array(0,1,2,3,5,9,16,33,80) as $n){$values=array();$extremes=array();for($i=0;$i<$n;$i++){$key=$i===$n-1?PHP_INT_MAX:($i%2?'v'.$i:-$i-1);$values[$key]=mt_rand(-4,4);$extremes[$key]=$i%3===0?PHP_INT_MIN:($i%3===1?0:PHP_INT_MAX);}$queries=array();for($a=-6;$a<=6;$a++){for($b=-6;$b<=6;$b++){$queries[]=array(1=>$b,0=>$a);}}$queries[]=array(PHP_INT_MIN,PHP_INT_MIN);$queries[]=array(PHP_INT_MAX,PHP_INT_MAX);$queries[]=array(PHP_INT_MIN,PHP_INT_MAX);$queries[]=array(PHP_INT_MAX,PHP_INT_MIN);$queries["binary\0key"]=array(-1,1);$queries[PHP_INT_MAX]=array(PHP_INT_MAX-1,PHP_INT_MAX);$cases[]=array($values,$queries);$cases[]=array($extremes,$queries);$cases[]=array(array_fill(0,$n,3),$queries);}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as $case){try{echo serialize(intervals($case[0],$case[1]));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize(array($cases,$cell,$q,$lo,$hi));echo serialize(intervals(array(new Observed(10),new Observed(11)),array(array(0,100),array(0,100))));`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatalf("original: %v %s", err, before)
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("before %q after %q err %v", before, after, err)
	}
}

func BenchmarkIntervalCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
