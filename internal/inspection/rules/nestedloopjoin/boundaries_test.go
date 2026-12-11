package nestedloopjoin

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestUnsupportedAlgorithmShapes(t *testing.T) {
	engine, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as &$x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as &$y) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($xs as $y) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $x) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']==$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if(true) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x[0]===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y[0]) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { return true; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[1]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $xs[]=[$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[$x]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[0=>$x,$y]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[$y,$x]; } } } return $out; }`,
		`<?php function f(array $xs,array $ys) { $out=[]; if ($xs) foreach($xs as $x) { foreach($ys as $y) { if($x['id']===$y['id']) { $out[]=[$x,$y]; } } } return $out; }`,
		`<?php function f() { foreach([] as $x) { echo 1; echo 2; } }`,
		`<?php function f() { unknown(); sort([]); in_array(1,[],true); array_merge([],[]); }`,
	}
	for _, src := range cases {
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("invalid boundary: %s: %v", src, f.Errors)
		}
		if got := engine.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding for %s: %+v", src, got)
		}
	}
}
