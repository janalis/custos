package repeatedmembershipscan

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
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { if(unknown($x,$ys,true)) { return true; } } return false; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { if(in_array($x,$ys)) { return true; } } return false; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { if(in_array($x,$ys,false)) { return true; } } return false; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { if(in_array($x,$ys,1)) { return true; } } return false; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as &$x) { if(in_array($x,$ys,true)) { return true; } } return false; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { if(in_array($x,$xs,true)) { return true; } } return false; }`,
		`<?php function f(array $xs,$ys) { foreach($xs as $x) { if(in_array($x,$ys,true)) { return true; } } return false; }`,
		`<?php function f(array $xs,array $ys) { if ($xs) foreach($xs as $x) { if(in_array($x,$ys,true)) { return true; } } return false; }`,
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
