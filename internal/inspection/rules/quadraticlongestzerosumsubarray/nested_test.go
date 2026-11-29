package quadraticlongestzerosumsubarray

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestNestedPHPDifferential(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	cases := []string{
		`$values=[0,0,0];`, `$values=[1,-1,1,-1];`, `$values=[3,4,-7,1,3,3,1,-4];`, `$values=[1.0,-1.0];`, `$values=['1','-1'];`, `$bound=intdiv(PHP_INT_MAX,3);$values=[$bound,-$bound,0];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound,$bound];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound+1,$bound+1];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound,-$bound];`,
		`$values=[PHP_INT_MAX];`, `$values=[PHP_INT_MIN];`, `$values=[-2,-1,-3];`, `$values=[-2,1,-3,4,-1,2,1,-5,4];`,
		`$values=[];`, `$values=[1];`, `$values=[1,2,3,4];`, `$values=[4,3,2,1];`, `$values=[2,2,2,2];`, `$values=[10,9,2,5,3,7,101,18];`, `$values=[3,1,2,2,3,0,4];`,
		`$values=[PHP_INT_MIN,0,PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MAX];`, `$values=[PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MIN+1,PHP_INT_MAX-1,PHP_INT_MAX];`,
		`$values=['1',2,'2',3];`, `$values=[1.5,2.5,null,true,false];`, `$values=[[1],[2],[],[3]];`, `$values=[new ZeroLengthObserved(1),2,new ZeroLengthObserved(3)];`,
		`$values=[1=>3,0=>1,2=>2];`, `$values=['a'=>3,'b'=>1];`, `$values=[0=>2,2=>3];`, `$values=rawIntegerKeys();`,
		`$external=3;$values=[&$external,1,2,4];`, `$values=[3,1,2,4];next($values);next($values);`,
	}
	for _, strict := range []bool{false, true} {
		src := nestedZero()
		if strict {
			src = strings.Replace(src, "<?php", "<?php declare(strict_types=1);", 1)
		}
		fixed := fixing.FixSource(engine(t, phpversion.PHP80), "lis.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal("missing fix")
		}
		invoke := `class ZeroLengthObserved{function __construct(public $id){}function __destruct(){echo 'drop:'.$this->id.';';}}function rawIntegerKeys(){${"0"}=3;${"1"}=1;return get_defined_vars();}$warnings=[];set_error_handler(function($s,$m)use(&$warnings){$warnings[]=$m;return true;});`
		for _, setup := range cases {
			invoke += setup + `try{$result=longestZeroSum($values);}catch(Throwable $error){$result=get_class($error).':'.$error->getMessage();}echo serialize([$result,$values,current($values),key($values),isset($external)?$external:null,$warnings]);$warnings=[];unset($values,$external,$result);`
		}
		invoke += `mt_srand(9121);for($case=0;$case<1800;$case++){$values=[];for($i=0;$i<$case%43;$i++){$values[]=mt_rand(-15,15);}echo serialize(longestZeroSum($values));}$values=range(-128,127);echo serialize(longestZeroSum($values));`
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

func TestNestedPHPCallablesAndNamespaces(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, kind := range []string{"function", "method", "closure", "namespace"} {
		src := nestedZero()
		invoke := `echo serialize(longestZeroSum([3,1,2,2,4]));echo serialize(longestZeroSum([]));`
		switch kind {
		case "method":
			src = strings.Replace(src, "function longestZeroSum", "class Sequence{function longestZeroSum", 1) + "}"
			invoke = `$s=new Sequence;echo serialize($s->longestZeroSum([3,1,2,2,4]));echo serialize($s->longestZeroSum([]));`
		case "closure":
			src = strings.Replace(src, "function longestZeroSum", "$f=function", 1) + ";"
			invoke = `echo serialize($f([3,1,2,2,4]));echo serialize($f([]));`
		case "namespace":
			src = strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(src)
			src = strings.Replace(src, "<?php", `<?php namespace ZeroLengthProof;function count($v){throw new \RuntimeException('count');}function array_fill($a,$b,$c){throw new \RuntimeException('fill');}function intdiv($a,$b){throw new \RuntimeException('intdiv');}function is_int($v){throw new \RuntimeException('is_int');}class ReflectionReference{static function fromArrayElement($a,$b){throw new \RuntimeException('ref');}}const PHP_INT_MAX=2;`, 1)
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

func nestedZero() string {
	return strings.Replace(sample, `if ($sum === 0 && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }`, `if ($sum === 0) {if ($end - $start + 1 > $best) {$best = $end - $start + 1;}}`, 1)
}

func TestNestedShapes(t *testing.T) {
	src := nestedZero()
	for _, c := range [][2]string{{`if ($sum === 0)`, `if ($sum == 0)`}, {`if ($sum === 0)`, `if ($sum !== 0)`}, {`{if ($end`, `{echo 1;if ($end`}, {`if ($end - $start + 1 > $best)`, `if ($end - $start + 1 >= $best)`}, {`{$best = $end - $start + 1;}`, `{$best = $end - $start + 1;}else{echo 1;}`}, {`if ($end - $start + 1 > $best) {$best = $end - $start + 1;}`, `echo 1;`}} {
		bad := strings.Replace(src, c[0], c[1], 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}
}

func BenchmarkNestedZero(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(nestedZero()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
