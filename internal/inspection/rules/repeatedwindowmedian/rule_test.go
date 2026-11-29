package repeatedwindowmedian

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

const original = `<?php function middle_windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$window=array_slice($values,$i,$width);sort($window);$result[]=$window[intdiv(count($window),2)];}return $result;}`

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
	if r.ID() != "RepeatedWindowMedian" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func runPHP(t testing.TB, php, code string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testbudget.Of(30*time.Second))
	defer cancel()
	out, err := exec.CommandContext(ctx, php, "-r", code).CombinedOutput()
	if err != nil {
		t.Fatalf("php: %v %s", err, out)
	}
	return out
}

func TestFenwickBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{
		`array(array(),1)`, `array(array(),0)`, `array(array(),-1)`, `array(array(1,2,3),PHP_INT_MAX)`,
		`array(array(1,2,3,4),3.5)`, `array(array(1,2,3,4),'3')`, `array(array(1,2,3,4),true)`, `array(array(1,2,3,4),null)`, `array(array(1,2,3,4),array())`, `array(null,3)`,
		`array(array(1.2,2.3,3.4,4.5,5.6,6.7,7.8,8.9),4)`, `array(array(1,'2','1a',4,5,6,7,8),4)`, `array(array(true,null,false,4,5,6,7,8),4)`, `array(array(NAN,INF,-INF,4,5,6,7,8),4)`, `array(array(array(1),array(2),3,4,5,6,7,8),4)`, `array(array(new Observed(1),new Observed(2),3,4,5,6,7,8),4)`, `array(array(&$cell,2,3,4,5,6,7,8),4)`, `array(array(new Observed(3)),PHP_INT_MAX)`,
	}
	setup := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$cases=array(` + strings.Join(cases, ",") + `);mt_srand(211);foreach(array_merge(range(0,40),array(63,64,65,80)) as $n){$values=array();$duplicates=array();$extremes=array();for($i=0;$i<$n;$i++){$key=$i===$n-1?PHP_INT_MAX:($i%2?'v'.$i:-$i-1);$values[$key]=mt_rand(-10000,10000);$duplicates[]=mt_rand(-3,3);$extremes[$key]=$i%3===0?PHP_INT_MIN:($i%3===1?0:PHP_INT_MAX);}$ordered=$n===0?array():range(0,$n-1);$sets=array($values,$duplicates,$extremes,array_fill(0,$n,7),$ordered,array_reverse($ordered));$threshold=(int)ceil(log($n+1,2));$widths=array_unique(array(0,-1,1,2,max(1,$threshold-1),max(1,$threshold),$threshold+1,intdiv($n,2),max(1,$n-1),$n,$n+1,PHP_INT_MAX));foreach($sets as $values){foreach($widths as $width){$cases[]=array($values,$width);}}}foreach($cases as $case){try{echo serialize(invoke($case[0],$case[1]));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array($cases,$cell));echo serialize(middle_windows(array(new Observed(10),new Observed(11),2,3,4,5,6,7),4));`
	for _, direction := range []string{"sort", "rsort"} {
		src := strings.Replace(original, "sort(", direction+"(", 1)
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.Parse("windows.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatal(got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
			t.Fatal(fixed, f.Errors)
		}
		prefix := `function invoke($v,$w){return middle_windows($v,$w);} `
		before := runPHP(t, php, prefix+strings.TrimPrefix(src, "<?php ")+setup)
		after := runPHP(t, php, prefix+strings.TrimPrefix(fixed, "<?php ")+setup)
		if string(before) != string(after) {
			t.Fatalf("%s: before %q after %q", direction, before, after)
		}
	}
}

func BenchmarkWindowMedian(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
