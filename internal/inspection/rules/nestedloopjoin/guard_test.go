package nestedloopjoin

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestStatementShapes(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;}", "<?php {;;}"} {
		f := syntax.ParseBest("shape.php", []byte(src), syntax.Options{})
		only(f.Stmts[0])
	}
	variable(nil)
}

func TestFixRequiresRecognizedResults(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	src := "<?php function pairs(array $xs, array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['ref']) { $out[]=[$x,$y]; } } } return $out; }"
	for _, change := range [][2]string{{"{", "{ $extra = 1;"}, {"array $xs, array $ys", "array $ys, array $xs"}, {"$out=[];", "echo 1;"}, {"$out=[];", "sort($xs);"}, {"$out=[];", "$out=[1];"}, {"$out=[];", "$other=[];"}, {"return $out;", "return $xs;"}, {"return $out;", "echo 1;"}} {
		text := strings.Replace(src, change[0], change[1], 1)
		f := syntax.ParseBest("guard.php", []byte(text), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(text, f.Errors)
		}
		for _, finding := range e.Analyze(f) {
			if len(finding.Fixes) > 0 {
				t.Errorf("unexpected fix for %s", text)
			}
		}
	}
}

func TestJoinVariableCollisions(t *testing.T) {
	src := "<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }"
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{{"foreach($xs as $x)", "foreach($xs as $ys=>$x)"}, {"foreach($xs as $x)", "foreach($xs as $out=>$x)"}, {"foreach($ys as $y)", "foreach($ys as $ys)"}, {"if($x['id']===$y['id']) { $out[]=[$x,$y]; }", "echo 1;"}, {"$out[]=[$x,$y]", "$out[]+=[$x,$y]"}} {
		text := strings.Replace(src, change[0], change[1], 1)
		f := syntax.ParseBest("guard.php", []byte(text), syntax.Options{})
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding for %s", text)
		}
	}
}
