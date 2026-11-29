package repeatedrangekthselection

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestDescendingShapes(t *testing.T) {
	src := strings.Replace(original, "sort($window)", "rsort($window)", 1)
	for _, text := range []string{src, strings.Replace(src, "function rangeSelections", "class Finder{function rangeSelections", 1) + "}", strings.Replace(src, "function rangeSelections", "$fn=static function", 1) + ";"} {
		rewritten(t, text)
	}
	shadow := strings.Replace(src, "<?php ", "<?php namespace Other;function rsort(&$a){return true;}", 1)
	if got := engine(t).Analyze(syntax.ParseBest("shadow.php", []byte(shadow), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestDescendingPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := strings.Replace(original, "sort($window)", "rsort($window)", 1)
	fixed := rewritten(t, src)
	setup := `;set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=1;$query=[0,2,0];$cases=[[[PHP_INT_MIN,PHP_INT_MAX],[[0,PHP_INT_MAX,0],[0,PHP_INT_MAX,1]]],[[0,1],[[1,PHP_INT_MAX,1],[0,2,0]]],[[1,2],[[0,0,0],[0,2,0]]],[[1,2],[[0,2,PHP_INT_MAX],[0,2,0]]],[[1,2],[[0,2,-1],[0,2,0]]],[[&$cell,0],[[0,2,0],[0,2,1]]],[[0,1],[&$query,[0,2,1]]],[[1,'2'],[[0,2,0],[0,2,1]]]];mt_srand(1923);$pool=[PHP_INT_MIN,-2,-1,0,0,1,2,PHP_INT_MAX];for($t=0;$t<1200;$t++){$values=[];for($i=0,$n=mt_rand(0,50);$i<$n;$i++){$values[$i%2?'v'.$i:-$i-1]=$pool[mt_rand(0,count($pool)-1)];}$queries=[];for($i=0,$q=max(1,$n);$i<$q;$i++){$offset=mt_rand(0,max(0,$n-1));$length=mt_rand(1,max(1,$n*2));$actual=min($length,$n-$offset);$queries[]=[$offset,$length,mt_rand(0,max(0,$actual-1))];}$cases[]=[$values,$queries];}foreach($cases as$case){try{echo serialize(rangeSelections($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cell,$query,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after))
	}
}

func BenchmarkDescendingKth(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("bench.php", []byte(strings.Replace(original, "sort($window)", "rsort($window)", 1)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
