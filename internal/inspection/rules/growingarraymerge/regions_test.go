package growingarraymerge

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
	for _, src := range []string{`<?php function region(array $xs){$trace=[];$out=[];foreach($xs as $x){if($x<0){continue;}$out=array_merge($out,[$x]);$trace[]=$x;}return [$out,$trace];}`, `<?php class Worker {public function region(array $xs){$trace=[];$out=[];foreach($xs as $x){if($x<0){continue;}$out=array_merge($out,[$x]);$trace[]=$x;}return [$out,$trace];}}`, `<?php $region=function(array $xs){$trace=[];$out=[];foreach($xs as $x){if($x<0){continue;}$out=array_merge($out,[$x]);$trace[]=$x;}return [$out,$trace];};`} {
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
		for _, args := range []string{`array()`, `array(-1,-2)`, `array(1,2,3)`, `array(2=>1,7=>2)`} {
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

func TestRejectAliasesEffectsAndRetainedSnapshots(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		`<?php function f(array $xs){$out=[];foreach($xs as $x){$out=array_merge(foo:$out,bar:[$x]);}}`,
		`<?php function f(array $xs){$out=[];foreach($xs as $x){$out=array_merge($out,...[$x]);}}`,

		`<?php function f(array $xs){$alias=&$out;$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);}}`,
		`<?php function f(array $xs){$out=[];foreach($xs as $x){$snapshot=$out;$out=array_merge($out,[$x]);}}`,
		`<?php function f(array $xs){$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);$out[]=1;}}`,
		`<?php function f(array $xs){$out=[];foreach($xs as $x){unknown();$out=array_merge($out,[$x]);}}`,
		`<?php function f(array $xs){$out=[];foreach($xs as $x){return ($out=array_merge($out,[$x]));}}`,
		`<?php function f(array $xs){$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);extract([]);}}`,
		`<?php declare(ticks=1);function f(array $xs){$out=[];foreach($xs as $x){$out=array_merge($out,[$x]);}}`,
	} {
		if got := e.Analyze(syntax.ParseBest("reject.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatalf("%s %v", src, got)
		}
	}
}
