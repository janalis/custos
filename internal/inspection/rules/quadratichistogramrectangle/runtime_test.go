package quadratichistogramrectangle

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestPHPDifferential(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{
		`$heights=[2,1,5,6,2,3];`, `$heights=[0,1,0,2,1,0,1,3,2,1,2,1];`, `$heights=[4,2,0,3,2,5];`, `$heights=[2,2,2];`, `$heights=[0,0,0];`,
		`$bound=intdiv(PHP_INT_MAX,2);$heights=[$bound,$bound];`,
		`$bound=intdiv(PHP_INT_MAX,2);$heights=[$bound+1,$bound+1];`,
		`$bound=intdiv(PHP_INT_MAX,2);$heights=[$bound,-$bound];`,
		`$heights=[PHP_INT_MAX];`, `$heights=[PHP_INT_MIN];`, `$heights=[-2,-1,-3];`, `$heights=[-2,1,-3,4,-1,2,1,-5,4];`,
		`$heights=[];`, `$heights=[1];`, `$heights=[1,2,3,4];`, `$heights=[4,3,2,1];`, `$heights=[2,2,2,2];`, `$heights=[10,9,2,5,3,7,101,18];`, `$heights=[3,1,2,2,3,0,4];`,
		`$heights=[PHP_INT_MIN,0,PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MAX];`, `$heights=[PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MIN+1,PHP_INT_MAX-1,PHP_INT_MAX];`,
		`$heights=['1',2,'2',3];`, `$heights=[1.5,2.5,null,true,false];`, `$heights=[[1],[2],[],[3]];`, `$heights=[new HistogramObserved(1),2,new HistogramObserved(3)];`,
		`$heights=[1=>3,0=>1,2=>2];`, `$heights=['a'=>3,'b'=>1];`, `$heights=[0=>2,2=>3];`, `$heights=rawIntegerKeys();`,
		`$external=3;$heights=[&$external,1,2,4];`, `$heights=[3,1,2,4];next($heights);next($heights);`,
	}
	for _, strict := range []bool{false, true} {
		src := sample
		if strict {
			src = strings.Replace(src, "<?php", "<?php declare(strict_types=1);", 1)
		}
		fixed := fixing.FixSource(engine(t, phpversion.PHP80), "lis.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal("missing fix")
		}
		invoke := `class HistogramObserved{function __construct(public $id){}function __destruct(){echo 'drop:'.$this->id.';';}}function rawIntegerKeys(){${"0"}=3;${"1"}=1;return get_defined_vars();}$warnings=[];set_error_handler(function($s,$m)use(&$warnings){$warnings[]=$m;return true;});`
		for _, setup := range cases {
			invoke += setup + `try{$result=histogramArea($heights);}catch(Throwable $error){$result=get_class($error).':'.$error->getMessage();}echo serialize([$result,$heights,current($heights),key($heights),isset($external)?$external:null,$warnings]);$warnings=[];unset($heights,$external,$result);`
		}
		invoke += `mt_srand(9121);for($case=0;$case<1800;$case++){$heights=[];for($i=0;$i<$case%43;$i++){$heights[]=mt_rand(0,15);}echo serialize(histogramArea($heights));}$heights=range(-128,127);echo serialize(histogramArea($heights));`
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("original %v %s", err, before)
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("strict%v: %v\nbefore%s\nafter%s", strict, err, before, after)
		}
	}
}

func TestPHPCallablesAndNamespaces(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, kind := range []string{"function", "method", "closure", "namespace"} {
		src := sample
		invoke := `echo serialize(histogramArea([3,1,2,2,4]));echo serialize(histogramArea([]));`
		switch kind {
		case "method":
			src = strings.Replace(src, "function histogramArea", "class Sequence{function histogramArea", 1) + "}"
			invoke = `$s=new Sequence;echo serialize($s->histogramArea([3,1,2,2,4]));echo serialize($s->histogramArea([]));`
		case "closure":
			src = strings.Replace(src, "function histogramArea", "$f=function", 1) + ";"
			invoke = `echo serialize($f([3,1,2,2,4]));echo serialize($f([]));`
		case "namespace":
			src = strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(", "min(", "\\min(", "PHP_INT_MAX", "\\PHP_INT_MAX").Replace(src)
			src = strings.Replace(src, "<?php", `<?php namespace HistogramProof;function count($v){throw new \RuntimeException('count');}function array_fill($a,$b,$c){throw new \RuntimeException('fill');}function intdiv($a,$b){throw new \RuntimeException('intdiv');}function is_int($v){throw new \RuntimeException('is_int');}class ReflectionReference{static function fromArrayElement($a,$b){throw new \RuntimeException('ref');}}const PHP_INT_MAX=2;`, 1)
		}
		fixed := fixing.FixSource(engine(t, phpversion.PHP80), "callable.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal(kind, "missing fix")
		}
		before, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(src, "<?php")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v %s", kind, err, before)
		}
		after, err := exec.Command(php, "-n", "-r", strings.TrimPrefix(string(fixed.Source), "<?php")+invoke).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatalf("%s: %v %s -> %s", kind, err, before, after)
		}
	}
}
