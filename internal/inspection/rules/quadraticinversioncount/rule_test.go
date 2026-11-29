package quadraticinversioncount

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

const original = `<?php function inversions(array $values){$total=0;$n=count($values);for($i=0;$i<$n;$i++){for($j=$i+1;$j<$n;$j++){if($values[$i]>$values[$j]){$total++;}}}return $total;}`

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: version})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB) string {
	t.Helper()
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("inversions.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	out := original[:edit.Span.Start] + edit.NewText + original[edit.Span.End:]
	f := syntax.Parse("fixed.php", []byte(out), syntax.Options{})
	if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(out, "%!") {
		t.Fatal(out, f.Errors)
	}
	return out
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

func TestContract(t *testing.T) {
	r := New()
	if r.ID() != "QuadraticInversionCount" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestInversionBehavior(t *testing.T) {
	fixed := rewritten(t)
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{`array()`, `array(1)`, `array(2,1)`, `array(1,2)`, `array(1,1)`, `array(2,2,1)`, `array(2,1,1)`, `array(-1,-2,0,-3)`, `array(PHP_INT_MAX,PHP_INT_MIN)`, `array(PHP_INT_MIN,PHP_INT_MAX)`, `array(PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MAX,PHP_INT_MIN)`, `array(1=>5,0=>1)`, `array('a'=>5,'b'=>1)`, `array(0=>0,2=>-1)`, `array('10','2','a')`, `array(1.2,2.3,0.5)`, `array(NAN,INF,-INF)`, `array(true,null,false)`, `array(array(),array(1))`, `array(new Observed(2),new Observed(1))`, `array(new Observed(3),0)`, `array(&$cell,2,1)`, `array(new Observed(4))`, `null`, `new stdClass`, `42`}
	setup := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=7;$cases=array(` + strings.Join(cases, ",") + `);mt_srand(229);foreach(array_merge(range(0,40),array(63,64,65,80,127,255,256,257)) as $n){$wide=array();$duplicates=array();$extremes=array();for($i=0;$i<$n;$i++){$wide[]=mt_rand(-10000,10000);$duplicates[]=mt_rand(-4,4);$extremes[]=$i%3===0?PHP_INT_MIN:($i%3===1?0:PHP_INT_MAX);}$ordered=$n===0?array():range(0,$n-1);$cases[]=$wide;$cases[]=$duplicates;$cases[]=$extremes;$cases[]=$ordered;$cases[]=array_reverse($ordered);$cases[]=array_fill(0,$n,7);}foreach($cases as $case){try{echo serialize(invoke($case));}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array($cases,$cell));echo serialize(inversions(array(new Observed(10),new Observed(11))));`
	prefix := `function invoke($v){return inversions($v);} `
	before := runPHP(t, php, prefix+strings.TrimPrefix(original, "<?php ")+setup)
	after := runPHP(t, php, prefix+strings.TrimPrefix(fixed, "<?php ")+setup)
	if string(before) != string(after) {
		t.Fatalf("before %q after %q", before, after)
	}
}

// A small injected budget exercises the late fallback without requiring
// billions of values to exhaust the platform's real integer counter.
func TestFallbackAfterAccumulation(t *testing.T) {
	fixed := rewritten(t)
	injected := strings.Replace(fixed, `\PHP_INT_MAX - $__custosInversionsTotal`, `3 - $__custosInversionsTotal`, 1)
	if injected == fixed {
		t.Fatal("missing total overflow guard")
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	call := `;echo serialize(inversions(array(5,4,3,2,1)));`
	before := runPHP(t, php, strings.TrimPrefix(original, "<?php ")+call)
	after := runPHP(t, php, strings.TrimPrefix(injected, "<?php ")+call)
	if string(before) != string(after) {
		t.Fatalf("before %s after %s", before, after)
	}
}

func BenchmarkInversionCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
