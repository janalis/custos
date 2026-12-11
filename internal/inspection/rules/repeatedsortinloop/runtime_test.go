package repeatedsortinloop

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// TestPHPBehavior compares independently executed original and rewritten
// programs, including values that must take the original-algorithm fallback.
func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, src := range []string{
		"<?php function ordered(array $xs, array $ys) { foreach($xs as $x) { sort($ys); } return $ys; }",
		"<?php function ordered(array $xs, array $k) { foreach($xs as $x) { $ok = rsort($k); } return [$k, $ok ?? null]; }",
		"<?php function ordered(array $xs, array $ys) { foreach($xs as $x) { $ok[] = !sort($ys) . 'x'; } return [$ys, $ok ?? null]; }",
	} {
		checkPHPBehavior(t, php, src)
	}
}

func checkPHPBehavior(t *testing.T, php, src string) {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	findings := e.Analyze(syntax.Parse("runtime.php", []byte(src), syntax.Options{}))
	if len(findings) != 1 || len(findings[0].Fixes) != 1 {
		t.Fatal(findings)
	}
	edit := findings[0].Fixes[0].Edits()[0]
	out := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
	for _, args := range []string{
		"array(new ComplexityObserved(1),new ComplexityObserved(2)),array(2,1)", "array(1,2),array(new ComplexityObserved(1),new ComplexityObserved(2))",
		"array(),array(3,1,2)",
		`array(1,2),array("1a",1,1,"10",1,0,2,10,1,10,0,"0a","10","1a",0,"10",0,"0a","20a",0,"0a",0,2,10,0,"1a","10","20a","20a",0,"2","10")`, "array(1),array(3,1,2)", "array(1,2),array(3,\"2\",1)", "array(1,2),array(\"z\",\"a\")", "array(1),array(array(2),array(1))", "array(1),array(null,true,false)",
		"array(1,2,3),array(3,&$cell,2)", "array(1,2),array(5,4,PHP_INT_MAX,-1)",
	} {
		invocation := "class ComplexityObserved { public $id; function __construct($id) {$this->id=$id;} function __destruct() {echo 'drop'.$this->id;} };error_reporting(0);$cell=1;echo serialize(ordered(" + args + "));"
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %v %s", args, err, before)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(out, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("fixed %s: %v %s", args, err, after)
		}
		if string(before) != string(after) {
			t.Errorf("%s: original %s != fixed %s", args, before, after)
		}
	}
}

func BenchmarkAlgorithm(b *testing.B) {
	src := []byte("<?php function ordered(array $xs, array $ys) { foreach($xs as $x) { sort($ys); } return $ys; }")
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		b.Fatal(err)
	}
	f := syntax.Parse("bench.php", src, syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
