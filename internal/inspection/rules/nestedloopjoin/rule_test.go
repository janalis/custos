package nestedloopjoin

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestRuleContract(t *testing.T) {
	r := New()
	if r.ID() != "NestedLoopJoin" || len(r.Kinds()) == 0 {
		t.Fatal("invalid contract")
	}
	if s, ok := r.(interface{ Semantic() }); ok {
		s.Semantic()
	}
}

func TestAlgorithm(t *testing.T) {
	src := "<?php function pairs(array $xs, array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['ref']) { $out[]=[$x,$y]; } } } return $out; }"
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	f := syntax.Parse("test.php", []byte(src), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal(f.Errors)
	}
	got := e.Analyze(f)
	if len(got) != 1 {
		t.Fatalf("got %d findings: %+v", len(got), got)
	}
	if len(got[0].Fixes) != 0 {
		t.Fatalf("got %d fixes", len(got[0].Fixes))
	}
}
