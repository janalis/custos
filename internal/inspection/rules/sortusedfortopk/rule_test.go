package sortusedfortopk

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function topk(array $values){sort($values);return array_slice($values,0,3);}`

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
	if r.ID() != "SortUsedForTopK" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestHeapBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	inputs := []string{`array()`, `array(1)`, `array(1,2)`, `array(1,2,3)`, `array(3,1,4,2,5)`, `range(0,31)`, `array_reverse(range(0,31))`, `array(3,1,3,1,3,1,3,1,3,1)`, `array_fill(0,20,4)`, `array(PHP_INT_MAX,PHP_INT_MIN,0,-1,1,PHP_INT_MAX,PHP_INT_MIN)`, `array(PHP_INT_MAX=>5,-7=>3,'foo'=>1,'00'=>2,'0'=>4)`, `array("q\0x"=>3,8=>5,'b'=>-1,10=>7)`, `array(1,'2',3,'1a',0,10,'0a',2)`, `array(1.2,3.4,0.5,7.8)`, `array(null,true,false,1,2)`, `array(NAN,INF,1,-INF)`, `array(array(1),array(2),array(3),array(0))`, `array(new Observed(1),new Observed(2),new Observed(3),new Observed(4))`, `array(&$cell,1,2,3,4)`, `$random`}
	invocation := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=7;mt_srand(71);$random=array();for($i=0;$i<80;$i++){$random[]=mt_rand(-50,50);}$cases=array(` + strings.Join(inputs, ",") + `);foreach($cases as $case){echo serialize(topk($case));}echo serialize(array($cases,$cell));`
	for _, direction := range []string{"sort", "rsort"} {
		for _, count := range []string{"1", "2", "3", "4", "7", "16", "64", "9223372036854775807"} {
			src := strings.Replace(original, "sort(", direction+"(", 1)
			src = strings.Replace(src, ",0,3)", ",0,"+count+")", 1)
			e := engine(t, phpversion.PHP80)
			got := e.Analyze(syntax.Parse("heap.php", []byte(src), syntax.Options{}))
			if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
				t.Fatal(got)
			}
			edit := got[0].Fixes[0].Edits()[0]
			fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
			f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
			if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") || strings.Contains(fixed, "array_values") {
				t.Fatal(fixed, f.Errors)
			}
			before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invocation).CombinedOutput()
			if err != nil {
				t.Fatalf("original %s %s: %v %s", direction, count, err, before)
			}
			after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
			if err != nil || string(before) != string(after) {
				t.Fatalf("%s %s: before %q after %q err %v", direction, count, before, after, err)
			}
		}
	}
}

func BenchmarkTopK(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
