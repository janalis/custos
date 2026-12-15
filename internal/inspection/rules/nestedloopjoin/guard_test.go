package nestedloopjoin

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestStatementShapes(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;}", "<?php {;;}"} {
		f := syntax.ParseBest("shape.php", []byte(src), syntax.Options{})
		astquery.SoleStatement(f.Stmts[0])
	}
	astquery.BareVariableName(nil)
}

func TestJoinVariableCollisions(t *testing.T) {
	src := "<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }"
	e := ruletest.Engine(t, New(), 0)
	for _, change := range [][2]string{{"foreach($xs as $x)", "foreach($xs as $ys=>$x)"}, {"foreach($xs as $x)", "foreach($xs as $out=>$x)"}, {"foreach($ys as $y)", "foreach($ys as $ys)"}, {"if($x['id']===$y['id']) { $out[]=[$x,$y]; }", "echo 1;"}, {"$out[]=[$x,$y]", "$out[]+=[$x,$y]"}} {
		text := strings.Replace(src, change[0], change[1], 1)
		f := syntax.ParseBest("guard.php", []byte(text), syntax.Options{})
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding for %s", text)
		}
	}
}
