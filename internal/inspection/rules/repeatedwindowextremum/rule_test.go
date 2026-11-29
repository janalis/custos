package repeatedwindowextremum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function windows(array $values,int $width){$result=[];for($i=0;$i<=count($values)-$width;$i++){$result[]=min(array_slice($values,$i,$width));}return $result;}`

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
	if r.ID() != "RepeatedWindowExtremum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestAlgorithmBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, operation := range []string{"min", "max"} {
		src := strings.Replace(original, "min(", operation+"(", 1)
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.Parse("window.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatal(got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
			t.Fatal(fixed, f.Errors)
		}
		for _, tt := range []struct{ input, width string }{
			{`array()`, `1`},
			{`array()`, `0`},
			{`array()`, `-1`},
			{`array(1)`, `1`},
			{`array(1,2,3)`, `1`},
			{`array(1,2,3)`, `2`},
			{`array(1,2,3)`, `3`},
			{`array(1,2,3)`, `4`},
			{`array(1,2,3)`, `0`},
			{`array(1,2,3)`, `-1`},
			{`range(0,31)`, `8`},
			{`array_reverse(range(0,31))`, `8`},
			{`array(3,1,3,1,3,1,3,1)`, `3`},
			{`array(4,4,4,4,4)`, `2`},
			{`array(0,0,0)`, `3`},
			{`array('a'=>1,9=>-2,'q'=>3,-2=>4)`, `2`},
			{`array(PHP_INT_MAX,PHP_INT_MIN,0)`, `2`},
			{`array(1,-2,3)`, `2`},
			{`array(1.2,2.3,3.4)`, `2`},
			{`array(1,'2',3)`, `2`},
			{`array(1,true,null)`, `2`},
			{`array(array(1),'text',3)`, `2`},
			{`array(NAN,INF,1)`, `2`},
			{`array(&$cell,2,3)`, `2`},
			{`array(new Observed(1),new Observed(2),3)`, `2`},
			{`array(new Observed(1),new Observed(2))`, `3`},
			{`array(1)`, `PHP_INT_MAX`},
		} {
			invocation := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}} set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$input=` + tt.input + `;try{$result=windows($input,` + tt.width + `);echo serialize($result);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}echo serialize(array($input,$cell));`
			before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invocation).CombinedOutput()
			if err != nil {
				t.Fatalf("original %s %v: %v %s", operation, tt, err, before)
			}
			after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
			if err != nil || string(before) != string(after) {
				t.Fatalf("%s %v: before %s after %s err %v", operation, tt, before, after, err)
			}
		}
	}
}

func BenchmarkWindowExtremum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
