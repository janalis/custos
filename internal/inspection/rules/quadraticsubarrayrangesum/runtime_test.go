package quadraticsubarrayrangesum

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
		`$values=[1,2,3];`, `$values=[1,3,1,3];`, `$values=[3,1,2,4];`, `$values=[2,2,2,2];`,
		`$values=[3,1,2,4];`, `$values=[1,3,1];`, `$values=[2,2,2,2];`, `$bound=intdiv(PHP_INT_MAX,6);$values=[$bound,$bound,$bound];`, `$bound=intdiv(PHP_INT_MAX,6);$values=[$bound+1,$bound+1,$bound+1];`,
		`$values=[2,1,5,6,2,3];`, `$values=[0,1,0,2,1,0,1,3,2,1,2,1];`, `$values=[4,2,0,3,2,5];`, `$values=[2,2,2];`, `$values=[0,0,0];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound,$bound];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound+1,$bound+1];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound,-$bound];`,
		`$values=[PHP_INT_MAX];`, `$values=[PHP_INT_MIN];`, `$values=[-2,-1,-3];`, `$values=[-2,1,-3,4,-1,2,1,-5,4];`,
		`$values=[];`, `$values=[1];`, `$values=[1,2,3,4];`, `$values=[4,3,2,1];`, `$values=[2,2,2,2];`, `$values=[10,9,2,5,3,7,101,18];`, `$values=[3,1,2,2,3,0,4];`,
		`$values=[PHP_INT_MIN,0,PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MAX];`, `$values=[PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MIN+1,PHP_INT_MAX-1,PHP_INT_MAX];`,
		`$values=['1',2,'2',3];`, `$values=[1.5,2.5,null,true,false];`, `$values=[[1],[2],[],[3]];`, `$values=[new RangeSumObserved(1),2,new RangeSumObserved(3)];`,
		`$values=[1=>3,0=>1,2=>2];`, `$values=['a'=>3,'b'=>1];`, `$values=[0=>2,2=>3];`, `$values=rawIntegerKeys();`,
		`$external=3;$values=[&$external,1,2,4];`, `$values=[3,1,2,4];next($values);next($values);`,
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
		invoke := `class RangeSumObserved{function __construct(public $id){}function __destruct(){echo 'drop:'.$this->id.';';}}function rawIntegerKeys(){${"0"}=3;${"1"}=1;return get_defined_vars();}$warnings=[];set_error_handler(function($s,$m)use(&$warnings){$warnings[]=$m;return true;});`
		for _, setup := range cases {
			invoke += setup + `try{$result=rangeSum($values);}catch(Throwable $error){$result=get_class($error).':'.$error->getMessage();}echo serialize([$result,$values,current($values),key($values),isset($external)?$external:null,$warnings]);$warnings=[];unset($values,$external,$result);`
		}
		invoke += `mt_srand(9121);for($case=0;$case<1800;$case++){$values=[];for($i=0;$i<$case%43;$i++){$values[]=mt_rand(0,15);}echo serialize(rangeSum($values));}$values=range(-128,127);echo serialize(rangeSum($values));`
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
		invoke := `echo serialize(rangeSum([3,1,2,2,4]));echo serialize(rangeSum([]));`
		switch kind {
		case "method":
			src = strings.Replace(src, "function rangeSum", "class Sequence{function rangeSum", 1) + "}"
			invoke = `$s=new Sequence;echo serialize($s->rangeSum([3,1,2,2,4]));echo serialize($s->rangeSum([]));`
		case "closure":
			src = strings.Replace(src, "function rangeSum", "$f=function", 1) + ";"
			invoke = `echo serialize($f([3,1,2,2,4]));echo serialize($f([]));`
		case "namespace":
			src = strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(", "min(", "\\min(", "PHP_INT_MAX", "\\PHP_INT_MAX").Replace(src)
			src = strings.Replace(src, "<?php", `<?php namespace RangeSumProof;function count($v){throw new \RuntimeException('count');}function array_fill($a,$b,$c){throw new \RuntimeException('fill');}function intdiv($a,$b){throw new \RuntimeException('intdiv');}function is_int($v){throw new \RuntimeException('is_int');}class ReflectionReference{static function fromArrayElement($a,$b){throw new \RuntimeException('ref');}}const PHP_INT_MAX=2;`, 1)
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
