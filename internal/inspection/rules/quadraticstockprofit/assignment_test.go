package quadraticstockprofit

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func assignmentVariant() string {
	return strings.Replace(sample, "if ($profit > $best) {\n                $best = $profit;\n            }", `$best = max($best,$profit);`, 1)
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
	src := assignmentVariant()
	for _, text := range []string{src, strings.Replace(src, "function stockProfit", "class Stock{function stockProfit", 1) + "}", strings.Replace(src, "function stockProfit", "$fn=static function", 1) + ";"} {
		rewriteAssignment(t, text)
	}
	for _, change := range [][2]string{{`max($best,$profit)`, `max($profit,$best)`}, {`max($best,$profit)`, `max(value:$best,values:$profit)`}, {`max($best,$profit)`, `other($best,$profit)`}, {`max($best,$profit)`, `max($other,$profit)`}, {`max($best,$profit)`, `max($best,$prices[$sell]-$prices[$buy])`}, {`$best = max`, `$other = max`}} {
		text := strings.Replace(src, change[0], change[1], 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	shadow := strings.Replace(src, "<?php", "<?php namespace Other;function max($a,$b){return 0;}", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("shadow.php", []byte(shadow), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestAssignmentPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := assignmentVariant()
	fixed := rewriteAssignment(t, src)
	setup := `;set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=2;$cases=[[],[0],[PHP_INT_MAX],[0,PHP_INT_MAX],[PHP_INT_MAX,0],[PHP_INT_MIN,PHP_INT_MAX],[1,'2'],[null,true],[NAN,INF],[new stdClass,0],[&$cell,1,2],[1=>3,0=>1,2=>2]];mt_srand(43123);for($t=0;$t<1500;$t++){$values=[];for($i=0,$n=mt_rand(0,70);$i<$n;$i++){$values[]=match($t%4){0=>mt_rand(0,30),1=>PHP_INT_MAX-mt_rand(0,30),2=>$i%2===0?0:PHP_INT_MAX,3=>mt_rand(-3,20)};}$cases[]=$values;}foreach($cases as$values){try{echo serialize(stockProfit($values));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cell,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after))
	}
}

func BenchmarkAssignmentStock(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(assignmentVariant()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
