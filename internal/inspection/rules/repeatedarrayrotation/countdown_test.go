package repeatedarrayrotation

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestCountdownPHPDifferential(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, kind := range []string{"function", "method", "closure", "strict", "namespace"} {
		src := strings.Replace(sample, "$i = 0; $i < $steps; $i++", "$i = $steps; $i > 0; $i--", 1)
		call := "rotateList($values,$steps)"
		switch kind {
		case "method":
			src = strings.Replace(src, "function rotateList", "class Lists{function rotateList", 1) + "}"
			call = "(new Lists)->rotateList($values,$steps)"
		case "closure":
			src = strings.Replace(src, "function rotateList", "$run=function", 1) + ";"
			call = "$run($values,$steps)"
		case "strict":
			src = strings.Replace(src, "<?php", "<?php declare(strict_types=1);", 1)
		case "namespace":
			src = strings.Replace(src, "array_shift(", "\\array_shift(", 1)
			src = strings.Replace(src, "<?php", `<?php namespace RotationProof;function count($v){throw new \RuntimeException('count');}function array_slice($a,$b,$c=null){throw new \RuntimeException('slice');}function array_merge(...$v){throw new \RuntimeException('merge');}function reset(&$v){throw new \RuntimeException('reset');}function is_scalar($v){throw new \RuntimeException('scalar');}class ReflectionReference{static function fromArrayElement($a,$k){throw new \RuntimeException('ref');}}`, 1)
		}
		fixed := fixing.FixSource(engine(t, phpversion.PHP80), "rotation.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal(kind, "no fix")
		}
		invoke := `class RotationSeen{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}$cell=7;$row=[1,2];$handle=\fopen("php://memory","r+");$cases=[[],[1],[1,2],[1,2,3],[0,false,null,'',"\0\xff",1.5,NAN,INF],['a'=>1,2=>2],[1=>1,0=>2],[&$cell,2],[&$row,[3]],[[1],[2]],[new RotationSeen(1),new RotationSeen(2)],[$handle,2]];set_error_handler(function($s,$m){echo $s.':'.$m;return true;});foreach($cases as $case){foreach([-2,0,1,2,3,4,5,12]as$steps){foreach([0,1,2,3]as$pointer){$values=$case;for($p=0;$p<$pointer;$p++){\next($values);}try{$out=CALL;$state=[\current($out),\key($out)];$out[]=99;}catch(\Throwable $e){$out=\get_class($e).':'.$e->getMessage();$state=null;}echo \serialize([$out,$state,$values,\current($values),\key($values),$cell,$row]);}}}mt_srand(1281);for($case=0;$case<1000;$case++){$values=[];for($i=0;$i<$case%19;$i++){$values[]=mt_rand(-20,20);}$steps=$case%53;echo \serialize(CALL);}`
		invoke = strings.ReplaceAll(invoke, "CALL", call)
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v %s", kind, err, before)
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s %v before%s after%s", kind, err, before, after)
		}
	}
}

func TestCountdownRejected(t *testing.T) {
	for _, control := range []string{"$i=$steps;$i;$i--", "$i=$steps;$other>0;$i--", "$i=$steps;$i>0;$i-=1", "$i=$steps;$i>0;$other--", "$i=$steps;$i>=0;$i--", "$i=$steps;$i>1;$i--", "$i=$steps;$i>0;$i++"} {
		src := strings.Replace(sample, "$i = 0; $i < $steps; $i++", control, 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(control, got)
		}
	}
}

func BenchmarkCountdown(b *testing.B) {
	src := strings.Replace(sample, "$i = 0; $i < $steps; $i++", "$i=$steps;$i>0;$i--", 1)
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(src), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
