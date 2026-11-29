package repeatedwindowproduct

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func materializedWindow() string {
	return strings.Replace(original, `$result[]=array_product(array_slice($values,$i,$width));`, `$slice=array_slice($values,$i,$width);$result[]=array_product($slice);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materializedWindow()
	for _, c := range [][2]string{{`$slice=array_slice`, `echo 1;$slice=array_slice`}, {`$slice=array_slice`, `$slice=&array_slice`}, {`$slice=array_slice`, `$slice[0]=array_slice`}, {`$slice=array_slice($values,$i,$width);`, `echo 1;`}, {`array_product($slice)`, `array_product($other)`}, {`$slice`, `$values`}, {`$slice`, `$width`}, {`$slice`, `$result`}, {`$slice`, `$i`}, {`$slice`, `$_GET`}} {
		bad := strings.ReplaceAll(src, c[0], c[1])
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}
	for _, variant := range []string{strings.Replace(src, "function windows", "class W{function windows", 1) + "}", strings.Replace(src, "function windows", "$fn=static function", 1) + ";"} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("scope.php", []byte(variant), syntax.Options{}))
		if len(got) != 1 {
			t.Fatal(variant, got)
		}
	}
	bad := strings.Replace(src, "function windows", "$fn=function", 1)
	bad = strings.Replace(bad, "){", ")use($slice){", 1) + ";"
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkMaterializedWindowProduct(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(materializedWindow()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestMaterializedBehavior(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.Parse("window.php", []byte(materializedWindow()), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := materializedWindow()[:edit.Span.Start] + edit.NewText + materializedWindow()[edit.Span.End:]
	f := syntax.Parse("fixed.php", []byte(fixed), syntax.Options{})
	if len(f.Errors) > 0 || len(e.Analyze(f)) > 0 || strings.Contains(fixed, "%!") {
		t.Fatal(fixed, f.Errors)
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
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
		{`array('a'=>1,9=>2,'q'=>3,-2=>4)`, `2`},
		{`array(0,0,0)`, `2`},
		{`array(1,-2,3)`, `2`},
		{`array(1.2,2.3,3.4)`, `2`},
		{`array(1,'2',3)`, `2`},
		{`array(1,true,null)`, `2`},
		{`array(array(1),'text',3)`, `2`},
		{`array(NAN,INF,1)`, `2`},
		{`array(PHP_INT_MAX,0,0)`, `2`},
		{`array(PHP_INT_MAX,1)`, `1`},
		{`array(PHP_INT_MAX,1)`, `2`},
		{`array(PHP_INT_MAX-2,1,1)`, `2`},
		{`array(&$cell,2,3)`, `2`},
		{`array(new Observed(1),new Observed(2),3)`, `2`},
		{`array(new Observed(1),new Observed(2))`, `3`},
		{`array(1)`, `PHP_INT_MAX`},
	} {
		invocation := `;class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}} set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$input=` + tt.input + `;$result=windows($input,` + tt.width + `);echo serialize(array($result,$input,$cell));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(materializedWindow(), "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("materializedWindow() %v: %v %s", tt, err, before)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%v: before %s after %s err %v", tt, before, after, err)
		}
	}
}

func TestMaterializedRandom(t *testing.T) {
	bin, err := exec.LookPath("php")
	if err != nil {
		t.Skip("PHP unavailable")
	}
	src := materializedWindow()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("random.php", []byte(src), syntax.Options{}))
	if len(got) != 1 {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
	program := strings.TrimPrefix(src, "<?php ") + strings.Replace(strings.TrimPrefix(fixed, "<?php "), "function windows", "function optimized", 1) + `;mt_srand(7891);for($case=0;$case<1300;$case++){$v=[];$n=$case%53;for($i=0;$i<$n;$i++){$v[$i%2?'v'.$i:-$i-1]=match($case%4){0=>1,1=>mt_rand(0,3),2=>mt_rand(-3,3),3=>$i===0?PHP_INT_MAX:1};}$w=$case%($n+4)+1;if(serialize(windows($v,$w))!==serialize(optimized($v,$w))){throw new Exception('Mismatch '.$case);}}echo 'pass';`
	out, err := exec.Command(bin, "-n", "-r", program).CombinedOutput()
	if err != nil || string(out) != "pass" {
		t.Fatal(err, string(out))
	}
}
