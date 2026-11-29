package repeatedrangesum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function totals(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=array_sum(array_slice($values,$query[0],$query[1]));}return $result;}`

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
	if r.ID() != "RepeatedRangeSum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestRangeBehavior(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("range.php", []byte(original), syntax.Options{}))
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
	for _, tt := range []struct{ values, queries string }{
		{`array()`, `array()`},
		{`array()`, `array(array(0,0),array(0,1),array(PHP_INT_MAX,PHP_INT_MAX))`},
		{`array(1,2,3)`, `array(array(0,0),array(0,1),array(0,3),array(1,2),array(2,1),array(3,1),array(4,1))`},
		{`array('a'=>1,9=>2,'q'=>3,-2=>4)`, `array('x'=>array(1,2),'y'=>array(1=>PHP_INT_MAX,0=>0))`},
		{`array(1,2,3)`, `array(array(0,PHP_INT_MAX),array(1,PHP_INT_MAX),array(PHP_INT_MAX,PHP_INT_MAX))`},
		{`array(0,0,0)`, `array(array(0,3))`},
		{`array(PHP_INT_MAX=>5,-7=>4,"00"=>3,"0"=>2)`, `array(PHP_INT_MAX=>array(1,2),"q\0x"=>array(0,PHP_INT_MAX))`},
		{`array(1,-2,3)`, `array(array(0,3))`},
		{`array(1.2,2.3,3.4)`, `array(array(0,2))`},
		{`array(1,'2',3)`, `array(array(0,2))`},
		{`array(true,null,3)`, `array(array(0,2))`},
		{`array(NAN,INF,1)`, `array(array(0,2))`},
		{`array(PHP_INT_MAX,1)`, `array(array(0,1),array(1,1),array(0,2))`},
		{`array(PHP_INT_MAX-1,1)`, `array(array(0,2))`},
		{`array(1,2,3)`, `array(array(-1,1),array(0,-1),array(PHP_INT_MIN,1))`},
		{`array(1,2,3)`, `array(array('1','2'))`},
		{`array(1,2,3)`, `array(array(1.2,1.8))`},
		{`array(1,2,3)`, `array(array(0))`},
		{`array(1,2,3)`, `array(array(0,1,new Observed(1)))`},
		{`array(1,2,3)`, `array(array(array(),1))`},
		{`array(1,2,3)`, `array(0)`},
		{`array(1,2,3)`, `array(new QueryAccess)`},
		{`array(&$cell,2,3)`, `array(array(0,2))`},
		{`array(1,2,3)`, `array(&$q)`},
		{`array(1,2,3)`, `array(array(&$offset,&$length))`},
		{`array(new Observed(1),new Observed(2),3)`, `array(array(0,2))`},
		{`array(new Observed(1))`, `array()`},
	} {
		prefix := `function invoke($v,$q){return totals($v,$q);} `
		invocation := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}class QueryAccess implements ArrayAccess{function offsetExists($o):bool{return true;}function offsetGet($o):mixed{echo 'get'.$o;return $o===0?0:1;}function offsetSet($o,$v):void{}function offsetUnset($o):void{}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$q=array(0,1);$offset=0;$length=2;$values=` + tt.values + `;$queries=` + tt.queries + `;try{$result=invoke($values,$queries);echo serialize($result);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}echo serialize(array($values,$queries,$cell,$q,$offset,$length));`
		before, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(original, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("original %v: %v %s", tt, err, before)
		}
		after, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%v: before %q after %q err %v", tt, before, after, err)
		}
	}
}

func BenchmarkRangeSum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
