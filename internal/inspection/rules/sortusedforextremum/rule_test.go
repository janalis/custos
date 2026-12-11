package sortusedforextremum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function extremum(array $values){sort($values);return $values[0];}`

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
	if r.ID() != "SortUsedForExtremum" || len(r.Kinds()) != 1 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
}

func TestAlgorithmBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	// The arrow function's parameter shadows an input of the same name.
	for _, operation := range []string{"sort", "rsort", "v"} {
		src := strings.Replace(original, "sort(", operation+"(", 1)
		if operation == "v" {
			src = strings.ReplaceAll(original, "$values", "$v")
		}
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.Parse("extremum.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatal(got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
			t.Fatal(fixed, f.Errors)
		}
		for _, input := range []string{`array()`, `array(1)`, `array(3,-2,5,0)`, `array(1,1,1)`, `array('a'=>3,8=>-2,4=>7)`, `array(PHP_INT_MAX,PHP_INT_MIN,0)`, `array('1','2','3')`, `array(1,'2',3)`, `array(1.2,2.3,0.5)`, `array(null,true,false)`, `array(NAN,INF,1)`, `array(array(1),array(2))`, `array(new Observed(1),new Observed(2))`, `array(&$cell,2,5)`, `array(5,&$cell,4)`, `array(&$cell)`} {
			invocation := `;class Observed {public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}} set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=3;$input=` + input + `;$result=extremum($input);echo serialize(array($result,$input,$cell));`
			before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invocation).CombinedOutput()
			if err != nil {
				t.Fatalf("original %s %s: %v %s", operation, input, err, before)
			}
			after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
			if err != nil || string(before) != string(after) {
				t.Fatalf("%s %s: before %s after %s err %v", operation, input, before, after, err)
			}
		}
	}
}

func BenchmarkExtremum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.Parse("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
