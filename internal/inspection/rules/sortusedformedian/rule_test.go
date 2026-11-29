package sortusedformedian

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function middle(array $values){sort($values);return $values[intdiv(count($values),2)];}`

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
	if r.ID() != "SortUsedForMedian" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestSelectionBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	setup := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=7;$cases=array(array(),array(&$cell,1,2,3),array(1,'2',3,'1a',0,10,'0a',2),array(1.2,3.4,0.5,7.8),array(null,true,false,1,2),array(NAN,INF,1,-INF),array(array(1),array(2),array(3)),array(new Observed(1),new Observed(2),new Observed(3)),null,new stdClass,42);mt_srand(137);foreach(array_merge(range(1,40),array(49,50,51,99,100,101,127,255,1000)) as $n){$random=array();$extremes=array();$duplicates=array();for($i=0;$i<$n;$i++){$key=$i===$n-1?PHP_INT_MAX:($i%2?'v'.$i:-$i-1);$random[$key]=mt_rand(-100000,100000);$extremes[$key]=$i%3===0?PHP_INT_MIN:($i%3===1?0:PHP_INT_MAX);$duplicates[]=($i%3)-1;}$cases[]=$random;$cases[]=$extremes;$cases[]=$duplicates;$cases[]=range(0,$n-1);$cases[]=array_reverse(range(0,$n-1));$cases[]=array_fill(0,$n,7);}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as $case){try{echo serialize(invoke($case));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize(array($cases,$cell));`
	for _, direction := range []string{"sort", "rsort"} {
		src := strings.Replace(original, "sort(", direction+"(", 1)
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.Parse("median.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatal(got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
			t.Fatal(fixed, f.Errors)
		}
		prefix := `function invoke($v){return middle($v);} `
		before, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(src, "<?php ")+setup).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %v %s", direction, err, before)
		}
		after, err := exec.Command(php, "-r", prefix+strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s: before %q after %q err %v", direction, before, after, err)
		}
	}
}

func BenchmarkMedian(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
