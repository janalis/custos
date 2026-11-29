package repeatedsortinloop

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
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { unknown($ys); } return $ys; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { sort($ys, SORT_REGULAR); } return $ys; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as &$x) { sort($ys); } return $ys; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { sort($xs); } return $ys; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { sort($x); } return $ys; }`,
		`<?php function f(array $xs,array $ys) { foreach($xs as $x) { sort($ys[0]); } return $ys; }`,

		`<?php function f(array $xs,$ys) { foreach($xs as $x) { sort($ys); } return $ys; }`,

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
