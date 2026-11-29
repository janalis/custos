package nestedloopjoin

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
	src := "<?php function pairs(array $xs, array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['ref']) { $out[]=[$x,$y]; } } } return $out; }"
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
	for _, args := range []string{"array(array('id'=>1,'extra'=>new ComplexityObserved(1))),array(array('ref'=>1,'extra'=>new ComplexityObserved(2)))", "array(array('id'=>2)),array(array('ref'=>1),array('ref'=>2,'extra'=>new ComplexityObserved(1)))", "array(),array()", "array(array('id'=>1)),array(array('ref'=>1))", "array(array('id'=>1),array('id'=>2)),array(array('ref'=>2),array('ref'=>1),array('ref'=>1))", "array(array('id'=>1)),array(array('ref'=>'1'))", "array(array('id'=>null)),array(array('ref'=>null))", "array(array('id'=>array(1))),array(array('ref'=>array(1)))", "array(array('id'=>1)),array(array('other'=>2))"} {
		invocation := "class ComplexityObserved { public $id; function __construct($id) {$this->id=$id;} function __destruct() {echo 'drop'.$this->id;} };error_reporting(0);echo serialize(pairs(" + args + "));"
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
	src := []byte("<?php function pairs(array $xs, array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['ref']) { $out[]=[$x,$y]; } } } return $out; }")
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
