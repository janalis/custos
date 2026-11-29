package repeatedrangeextremum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function extrema(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=min(array_slice($values,$query[0],$query[1]));}return $result;}`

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
	if r.ID() != "RepeatedRangeExtremum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestTreeBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{
		`array(array(),array(array(0,1)))`, `array(array(1),array(array(0,1),array(0,2)))`, `array(array(1,2,3),array())`, `array(array(1,2,3),array(array(0,2)))`,
		`array(array(1,2,3),array(array(0,1),array(1,1),array(3,1)))`, `array(array(1,2,3),array_fill(0,3,array(0,0)))`, `array(array(1,2,3),array_fill(0,3,array(PHP_INT_MAX,PHP_INT_MAX)))`, `array(array(1,2,3),array_fill(0,3,array(-1,1)))`, `array(array(1,2,3),array_fill(0,3,array(0,-1)))`, `array(array(1,2,3),array_fill(0,3,array(PHP_INT_MIN,1)))`,
		`array(array(1,2,3),array_fill(0,3,array('1','2')))`, `array(array(1,2,3),array_fill(0,3,array(1.2,1.8)))`, `array(array(1,2,3),array_fill(0,3,array(0)))`, `array(array(1,2,3),array_fill(0,3,array(array(),1)))`, `array(array(1,2,3),array_fill(0,3,0))`, `array(array(1,2,3),array_fill(0,3,new QueryAccess))`, `array(array(1,2,3),array_fill(0,3,array(0,1,new Observed(1))))`,
		`array(array(&$cell,2,3),array_fill(0,3,array(0,2)))`, `array(array(1,2),array(&$q,array(0,2)))`, `array(array(1,2,3),array_fill(0,3,array(&$offset,&$length)))`,
		`array(array(1.2,2.3,3.4),array_fill(0,3,array(0,2)))`, `array(array(1,'2','1a'),array_fill(0,3,array(0,3)))`, `array(array(null,true,false),array_fill(0,3,array(0,3)))`, `array(array(NAN,INF,-INF),array_fill(0,3,array(0,3)))`, `array(array(new Observed(1),new Observed(2),new Observed(3)),array_fill(0,3,array(0,2)))`,
	}
	setup := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}class QueryAccess implements ArrayAccess{function offsetExists($o):bool{return true;}function offsetGet($o):mixed{echo 'get'.$o;return $o===0?0:1;}function offsetSet($o,$v):void{}function offsetUnset($o):void{}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$q=array(0,1);$offset=0;$length=2;$cases=array(` + strings.Join(cases, ",") + `);mt_srand(91);foreach(array(2,3,4,5,6,7,9,10,16,17,31,33) as $n){$values=array();for($i=0;$i<$n;$i++){$key=$i===$n-1?PHP_INT_MAX:($i%2?'v'.$i:-$i-1);$values[$key]=$i===0?PHP_INT_MIN:($i===$n-1?PHP_INT_MAX:mt_rand(-1000,1000));}$queries=array();for($offset=0;$offset<$n;$offset++){for($length=1;$length<=$n-$offset;$length++){$queries[]=array(1=>$length,0=>$offset);}$queries[]=array($offset,PHP_INT_MAX);}$queries["binary\0key"]=array(0,1);$queries[PHP_INT_MAX]=array(0,$n);$cases[]=array($values,$queries);$cases[]=array(range(100,99+$n),$queries);$cases[]=array(range(-100,-99-$n),$queries);$cases[]=array(array_fill(0,$n,7),$queries);}foreach($cases as $case){try{echo serialize(extrema($case[0],$case[1]));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize($cases);`
	for _, operation := range []string{"min", "max"} {
		src := strings.Replace(original, "min(", operation+"(", 1)
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.Parse("tree.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatal(got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
			t.Fatal(fixed, f.Errors)
		}
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+setup).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %v %s", operation, err, before)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s: before %q after %q err %v", operation, before, after, err)
		}
	}
}

func BenchmarkRangeExtremum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
