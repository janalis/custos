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

func TestCompleteFunctionRequiresIsolatedScope(t *testing.T) {
	for _, src := range []string{
		`<?php function f($xs) { foreach($xs as $_GET) {} }`,
		`<?php foreach([] as $x) {}`,
		`<?php $f=function($xs) { foreach($xs as $x) {} };`,
		`<?php function &f($xs) { foreach($xs as $x) {} }`,
		`<?php function f(&$xs) { foreach($xs as $x) {} }`,
		`<?php function f(...$xs) { foreach($xs as $x) {} }`,
		`<?php function f($xs=[]) { foreach($xs as $x) {} }`,
		`<?php function f($xs) { /* comment */ foreach($xs as $x) {} }`,
		`<?php declare(ticks=1); function f($xs) { foreach($xs as $x) {} }`,
		`<?php function f($xs) { foreach($xs as $x) {} } echo __LINE__;`,
	} {
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		var loop *syntax.Foreach
		var walk func(syntax.Node)
		walk = func(n syntax.Node) {
			if l, ok := n.(*syntax.Foreach); ok {
				loop = l
			}
			syntax.Children(n, walk)
		}
		walk(f)
		if loop == nil {
			t.Fatal(src)
		}
		if got := completeFunction(&analysis.Context{File: f}, loop, 1, 1); got != nil {
			t.Errorf("accepted %s", src)
		}
	}
	f := syntax.ParseBest("a.php", []byte(`<?php function f($xs) { foreach($xs as $x) { $__custosComplexity=1; } }`), syntax.Options{})
	fn := f.Stmts[0].(*syntax.Function)
	ctx := &analysis.Context{File: f}
	if got := fresh(ctx, fn); got != "$__custosComplexity_" {
		t.Fatal(got)
	}
}
