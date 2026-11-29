package quadratichistogramrectangle

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func assignmentVariant(minCall, maxCall bool) string {
	src := sample
	if minCall {
		src = strings.Replace(src, "if ($heights[$j] < $minimum) {\n                $minimum = $heights[$j];\n            }", `$minimum = min($minimum,$heights[$j]);`, 1)
	}
	if maxCall {
		src = strings.Replace(src, "if ($area > $best) {\n                $best = $area;\n            }", `$best = max($best,$area);`, 1)
	}
	return src
}

func rewriteAssignment(t testing.TB, src string) string {
	t.Helper()
	e := engine(t, phpversion.PHP80)
	got := e.Analyze(syntax.ParseBest("assignment.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(src, got)
	}
	out := fixing.FixSource(e, "assignment.php", []byte(src), fixing.Options{AllowRisky: true})
	if out.Applied != 1 {
		t.Fatal(out)
	}
	f := syntax.ParseBest("fixed.php", out.Source, syntax.Options{})
	if len(f.Errors) != 0 || len(e.Analyze(f)) != 0 {
		t.Fatal(string(out.Source), f.Errors)
	}
	return string(out.Source)
}

func TestAssignmentShapes(t *testing.T) {
	for _, pair := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		src := assignmentVariant(pair[0], pair[1])
		for _, text := range []string{src, strings.Replace(src, "function histogramArea", "class Histogram{function histogramArea", 1) + "}", strings.Replace(src, "function histogramArea", "$fn=static function", 1) + ";"} {
			rewriteAssignment(t, text)
		}
	}
	src := assignmentVariant(true, true)
	for _, change := range [][2]string{{`min($minimum,$heights[$j])`, `min($heights[$j],$minimum)`}, {`min($minimum,$heights[$j])`, `min(value:$minimum,values:$heights[$j])`}, {`min($minimum,$heights[$j])`, `other($minimum,$heights[$j])`}, {`min($minimum,$heights[$j])`, `min($other,$heights[$j])`}, {`min($minimum,$heights[$j])`, `min($minimum,$other[$j])`}, {`$minimum = min`, `$other = min`}, {`max($best,$area)`, `max($area,$best)`}, {`max($best,$area)`, `max(value:$best,values:$area)`}, {`max($best,$area)`, `other($best,$area)`}, {`max($best,$area)`, `max($best,$other)`}, {`$best = max`, `$other = max`}} {
		text := strings.Replace(src, change[0], change[1], 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	for _, function := range []string{"min", "max"} {
		text := strings.Replace(src, "<?php", "<?php namespace Other;function "+function+"($a,$b){return 0;}", 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
}

func TestAssignmentPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, pair := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		src := assignmentVariant(pair[0], pair[1])
		fixed := rewriteAssignment(t, src)
		setup := `;set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=2;$cases=[[],[0],[PHP_INT_MAX],[PHP_INT_MAX,PHP_INT_MAX],[1,0,1],[2,2,2,2],[1,'2'],[null,true],[NAN,INF],[new stdClass,0],[&$cell,1,2],[1=>3,0=>1,2=>2]];mt_srand(13123);for($t=0;$t<1000;$t++){$values=[];$n=mt_rand(0,60);$bound=$n===0?PHP_INT_MAX:intdiv(PHP_INT_MAX,$n);for($i=0;$i<$n;$i++){$values[]=match($t%4){0=>mt_rand(0,30),1=>$bound,2=>$bound===PHP_INT_MAX?$bound:$bound+1,3=>mt_rand(-3,20)};}$cases[]=$values;}foreach($cases as$values){try{echo serialize(histogramArea($values));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cell,$cases]);`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php")+setup).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php")+setup).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(pair, err, string(before), string(after))
		}
	}
}

func BenchmarkAssignmentHistogram(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(assignmentVariant(true, true)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
