package repeatednearestvaluescan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func reverseSource(inline bool) string {
	src := original
	if inline {
		src = inlineOriginal
	}
	return strings.ReplaceAll(src, `abs($value-$query)`, `abs($query-$value)`)
}

func TestReverseShapes(t *testing.T) {
	for _, inline := range []bool{false, true} {
		src := reverseSource(inline)
		for _, text := range []string{src, strings.Replace(src, "function nearest", "class Finder{function nearest", 1) + "}", strings.Replace(src, "function nearest", "$fn=static function", 1) + ";"} {
			rewritten(t, text)
		}
	}
	for _, text := range []string{strings.Replace(reverseSource(true), `$distance=abs($query-$value);`, `$distance=abs($value-$query);`, 1), strings.Replace(inlineOriginal, `$distance=abs($value-$query);`, `$distance=abs($query-$value);`, 1), strings.Replace(reverseSource(false), `abs($query-$value)`, `abs($other-$value)`, 1)} {
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
}

func TestReversePHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, inline := range []bool{false, true} {
		src := reverseSource(inline)
		fixed := rewritten(t, src)
		setup := `;set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=1;$query=0;$bound=intdiv(PHP_INT_MAX,4);$cases=[[[2,0],[1,1]],[[0,2],[1,1]],[[4,0,4,0],[2,2,2,2]],[[PHP_INT_MIN,PHP_INT_MAX],[0,PHP_INT_MIN]],[[-$bound,$bound],[0,0]],[[&$cell,2],[0,1]],[[0,2],[&$query,1]],[[null,true],[0,1]],[[1,'2'],[0,1]],[[NAN,INF],[0,1]],[[new stdClass,0],[0,1]],[[0,1],[new stdClass,0]]];mt_srand(12123);for($test=0;$test<900;$test++){$values=[];$queries=[];for($i=0,$n=mt_rand(0,45);$i<$n;$i++){$values[$i%2?'v'.$i:-$i-1]=mt_rand(-9,9);}for($i=0,$q=max(1,$n);$i<$q;$i++){$queries[$i%2?'q'.$i:$i]=mt_rand(-12,12);}$cases[]=[$values,$queries];}foreach($cases as$case){try{echo serialize(nearest($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cell,$query,$cases]);`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+setup).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(inline, err, string(before), string(after))
		}
	}
}

func BenchmarkReverseNearest(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(reverseSource(true)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
