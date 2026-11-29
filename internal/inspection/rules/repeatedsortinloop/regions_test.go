package repeatedsortinloop

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestRegionsAndLiveOut(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`<?php function region(array $xs,array $ys){$trace=[];foreach($xs as $x){if($x<0){continue;}$ok=sort($ys);$trace[]=$x;}return [$ys,$trace,$ok??null];}`, `<?php class Worker {public function region(array $xs,array $ys){$trace=[];foreach($xs as $x){if($x<0){continue;}$ok=sort($ys);$trace[]=$x;}return [$ys,$trace,$ok??null];}}`, `<?php $region=function(array $xs,array $ys){$trace=[];foreach($xs as $x){if($x<0){continue;}$ok=sort($ys);$trace[]=$x;}return [$ys,$trace,$ok??null];};`} {
		f := syntax.ParseBest("region.php", []byte(src), syntax.Options{})
		got := e.Analyze(f)
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s %v", src, got)
		}
		edit := got[0].Fixes[0].Edits()[0]
		fixed := src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
		parsed := syntax.ParseBest("fixed.php", []byte(fixed), syntax.Options{})
		if len(parsed.Errors) > 0 || len(e.Analyze(parsed)) > 0 {
			t.Fatal(fixed, parsed.Errors)
		}
		php, err := exec.LookPath("php")
		if err != nil {
			t.Skip("php unavailable")
		}
		invoke := "region"
		if strings.Contains(src, "class Worker") {
			invoke = "(new Worker)->region"
		}
		if strings.Contains(src, "$region=function") {
			invoke = "$region"
		}
		for _, args := range []string{`array(),array(3,1,2)`, `array(-1,-2),array(3,1,2)`, `array(1,2,3),array(3,1,2)`, `array(1,2),array("x",1,true)`, `array(1,2),array(array(2),array(1))`} {
			tail := "echo serialize(" + invoke + "(" + args + "));"
			before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
			if err != nil {
				t.Fatalf("before %v %s", err, before)
			}
			after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
			if err != nil || string(before) != string(after) {
				t.Fatalf("before %s after %s %v", before, after, err)
			}
		}
	}
}

func TestRejectMutationAliasesAndOpaqueEffects(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		`<?php function f(array $xs,array $ys){foreach($xs as $x){sort(array:$ys);}}`,
		`<?php function f(array $xs,array $ys){foreach($xs as $x){sort(...$ys);}}`,

		`<?php function f(array $xs,array &$ys){foreach($xs as $x){sort($ys);}}`,
		`<?php function f(array $xs,array $ys){$alias=&$ys;foreach($xs as $x){sort($ys);}}`,
		`<?php function f(array $xs,array $ys){foreach($xs as $x){sort($ys);$ys[]=1;}}`,
		`<?php function f(array $xs,array $ys){foreach($xs as $x){unknown();sort($ys);}}`,
		`<?php function f(array $xs,array $ys){foreach($xs as $x){sort($ys);$snapshot=get_defined_vars();}}`,
		`<?php declare(ticks=1); function f(array $xs,array $ys){foreach($xs as $x){sort($ys);}}`,
	} {
		if got := e.Analyze(syntax.ParseBest("reject.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatalf("%s %v", src, got)
		}
	}
	for _, src := range []string{
		`<?php function f(array $xs,array $ys){if($xs)foreach($xs as $x){sort($ys);}}`,
		`<?php function f(array $xs,array $ys){foreach($xs as $x){sort(/*keep*/$ys);}}`,
	} {
		got := e.Analyze(syntax.ParseBest("diagnose.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatalf("%s %v", src, got)
		}
	}
}

func TestFreshSortNames(t *testing.T) {
	f := syntax.ParseBest("names.php", []byte(`<?php function f(){$__custosSortCache=1;$__custosSort1Value=1;}`), syntax.Options{})
	if got := fresh(&analysis.Context{File: f}, f.Stmts[0]); got != "$__custosSort2" {
		t.Fatal(got)
	}
}
