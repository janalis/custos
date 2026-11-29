package repeatedmembershipscan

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
	src := "<?php function overlaps(array $xs, array $ys) { foreach($xs as $x) { if(in_array($x,$ys,true)) {return true;} } return false; }"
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
	for _, args := range []string{"array(new ComplexityObserved(1),new ComplexityObserved(2)),array(new ComplexityObserved(3))", "array(1),array(2,new ComplexityObserved(3))", "array(),array()", "array(1,2),array(2,3)", "array(1),array(\"1\")", "array(\"1\"),array(\"1\")", "array(true),array(1)", "array(array(1)),array(array(1))", "array(null),array(null)", "array(\"a\\0b\"),array(\"a\\0b\")", "array(\"a\"),array(\"b\",\"a\")", "array(1.5),array(1.5)"} {
		invocation := "class ComplexityObserved { public $id; function __construct($id) {$this->id=$id;} function __destruct() {echo 'drop'.$this->id;} };error_reporting(0);echo serialize(overlaps(" + args + "));"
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
	src := []byte("<?php function overlaps(array $xs, array $ys) { foreach($xs as $x) { if(in_array($x,$ys,true)) {return true;} } return false; }")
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
