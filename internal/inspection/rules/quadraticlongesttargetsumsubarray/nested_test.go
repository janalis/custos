package quadraticlongesttargetsumsubarray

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
		`$values=[1,2,1,-1,3];$target=3;`, `$values=[1,-1,5,-2,3];$target=3;`, `$values=[1,2,3];$target=6;`, `$values=[1,2,3];$target=99;`,
		`$values=[1.0,-1.0];$target=0;`, `$values=['1','-1'];$target=0;`,
		`$values=[0,0,0];$target=0;`, `$values=[1,-1,1,-1];$target=0;`, `$values=[1,2,3];$target=3;`,
		`$values=[PHP_INT_MAX];$target=PHP_INT_MAX;`, `$values=[PHP_INT_MIN];$target=PHP_INT_MIN;`,
		`$h=intdiv(PHP_INT_MAX,2);$b=intdiv($h,2);$values=[$b,$b];$target=$h;`,
		`$h=intdiv(PHP_INT_MAX,2);$b=intdiv($h,2);$values=[$b+1,$b+1];$target=$h;`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound,$bound];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound+1,$bound+1];`,
		`$bound=intdiv(PHP_INT_MAX,2);$values=[$bound,-$bound];`,
		`$values=[PHP_INT_MAX];`, `$values=[PHP_INT_MIN];`, `$values=[-2,-1,-3];`, `$values=[-2,1,-3,4,-1,2,1,-5,4];`,
		`$values=[];`, `$values=[1];`, `$values=[1,2,3,4];`, `$values=[4,3,2,1];`, `$values=[2,2,2,2];`, `$values=[10,9,2,5,3,7,101,18];`, `$values=[3,1,2,2,3,0,4];`,
		`$values=[PHP_INT_MIN,0,PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MAX];`, `$values=[PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MIN+1,PHP_INT_MAX-1,PHP_INT_MAX];`,
		`$values=['1',2,'2',3];`, `$values=[1.5,2.5,null,true,false];`, `$values=[[1],[2],[],[3]];`, `$values=[new TargetLengthObserved(1),2,new TargetLengthObserved(3)];`,
		`$values=[1=>3,0=>1,2=>2];`, `$values=['a'=>3,'b'=>1];`, `$values=[0=>2,2=>3];`, `$values=rawIntegerKeys();`,
		`$external=3;$values=[&$external,1,2,4];`, `$values=[3,1,2,4];next($values);next($values);`,
	}
	for _, strict := range []bool{false, true} {
		src := nestedTarget()
		if strict {
			src = strings.Replace(src, "<?php", "<?php declare(strict_types=1);", 1)
		}
		fixed := fixing.FixSource(engine(t, phpversion.PHP80), "lis.php", []byte(src), fixing.Options{AllowRisky: true})
		if fixed.Applied != 1 {
			t.Fatal("missing fix")
		}
		invoke := `class TargetLengthObserved{function __construct(public $id){}function __destruct(){echo 'drop:'.$this->id.';';}}function rawIntegerKeys(){${"0"}=3;${"1"}=1;return get_defined_vars();}$warnings=[];set_error_handler(function($s,$m)use(&$warnings){$warnings[]=$m;return true;});`
		for _, setup := range cases {
			invoke += "$target=0;" + setup + `try{$result=longestTargetSum($values,$target);}catch(Throwable $error){$result=get_class($error).':'.$error->getMessage();}echo serialize([$result,$values,current($values),key($values),isset($external)?$external:null,$warnings]);$warnings=[];unset($values,$external,$result);`
		}
		invoke += `$target=0;mt_srand(9121);for($case=0;$case<1800;$case++){$values=[];for($i=0;$i<$case%43;$i++){$values[]=mt_rand(-15,15);}$target=mt_rand(-25,25);echo serialize(longestTargetSum($values,$target));}$values=range(-128,127);echo serialize(longestTargetSum($values,$target));`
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
		src := nestedTarget()
		invoke := `echo serialize(longestTargetSum([3,1,2,2,4],3));echo serialize(longestTargetSum([],0));`
		switch kind {
		case "method":
			src = strings.Replace(src, "function longestTargetSum", "class Sequence{function longestTargetSum", 1) + "}"
			invoke = `$s=new Sequence;echo serialize($s->longestTargetSum([3,1,2,2,4],3));echo serialize($s->longestTargetSum([],0));`
		case "closure":
			src = strings.Replace(src, "function longestTargetSum", "$f=function", 1) + ";"
			invoke = `echo serialize($f([3,1,2,2,4],3));echo serialize($f([],0));`
		case "namespace":
			src = strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(src)
			src = strings.Replace(src, "<?php", `<?php namespace TargetLengthProof;function count($v){throw new \RuntimeException('count');}function array_fill($a,$b,$c){throw new \RuntimeException('fill');}function intdiv($a,$b){throw new \RuntimeException('intdiv');}function is_int($v){throw new \RuntimeException('is_int');}class ReflectionReference{static function fromArrayElement($a,$b){throw new \RuntimeException('ref');}}const PHP_INT_MAX=2;`, 1)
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

func nestedTarget() string {
	return strings.Replace(sample, `if ($sum === $target && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }`, `if ($sum === $target) {if ($end - $start + 1 > $best) {$best = $end - $start + 1;}}`, 1)
}

func TestNestedShapes(t *testing.T) {
	src := nestedTarget()
	for _, c := range [][2]string{{`if ($sum === $target)`, `if ($sum == $target)`}, {`if ($sum === $target)`, `if ($sum !== $target)`}, {`{if ($end`, `{echo 1;if ($end`}, {`if ($end - $start + 1 > $best)`, `if ($end - $start + 1 >= $best)`}, {`{$best = $end - $start + 1;}`, `{$best = $end - $start + 1;}else{echo 1;}`}, {`if ($end - $start + 1 > $best) {$best = $end - $start + 1;}`, `echo 1;`}} {
		bad := strings.Replace(src, c[0], c[1], 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(got) != 0 {
			t.Fatal(bad, got)
		}
	}
}

func BenchmarkNestedTarget(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(nestedTarget()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
