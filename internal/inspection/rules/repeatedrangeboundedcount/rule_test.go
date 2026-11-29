package repeatedrangeboundedcount

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function bounded(array $values,array $queries){$out=[];foreach($queries as $query){$count=0;foreach(array_slice($values,$query[0],$query[1])as$value){if($value>=$query[2]&&$value<=$query[3]){$count++;}}$out[]=$count;}return $out;}`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: v})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(src, got)
	}
	out, _ := fixing.Apply([]byte(src), got[0].Fixes[0].Edits())
	f := syntax.ParseBest("fixed.php", out, syntax.Options{})
	if len(f.Errors) != 0 || len(engine(t, phpversion.PHP80).Analyze(f)) != 0 {
		t.Fatal(string(out), f.Errors)
	}
	return string(out)
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedRangeBoundedCount" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	callable(nil)
}

func TestCallables(t *testing.T) {
	rewritten(t, strings.Replace(original, "{if($value>=$query[2]&&$value<=$query[3]){$count++;}}", "if($value>=$query[2]&&$value<=$query[3])$count++;", 1))
	for _, src := range []string{original, strings.Replace(original, "function bounded", "class Counter{public function bounded", 1) + "}", strings.Replace(original, "function bounded", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function bounded", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		rewritten(t, src)
	}
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, original)
	setup := `;class Seen{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}class QueryAccess implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'read'.$i;return $i===0?0:($i===1?2:1);}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}class Bomb extends QueryAccess{function offsetGet($i):mixed{echo 'bomb'.$i;throw new RuntimeException('offset'.$i);}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$query=[0,2,1];$offset=0;$length=2;$threshold=1;$upper=3;$cases=[
 [[],[new QueryAccess]],[[0],[[0,1,0]]],[[1,2],[]],[[1,2],[[0,2,1]]],[[1,1],[[0,2,1],[0,2,2]]],
 [[PHP_INT_MIN,PHP_INT_MAX],[[0,PHP_INT_MAX,PHP_INT_MIN],[0,PHP_INT_MAX,PHP_INT_MAX]]],[[1,2],[[PHP_INT_MAX,PHP_INT_MAX,1],[2,1,1]]],[[1,2],[[0,0,0],[1,0,PHP_INT_MAX]]],
 [[1,2],[[-1,2,1],[0,-1,2]]],[[1,2],[[0],[0]]],[[1,2],[new QueryAccess,new QueryAccess]],[[1,2],[new Bomb,new Bomb]],[[1,2],[[0,1,2,3],[0,1,2,3]]],
 [[1,'a'],[[0,2,1],[0,2,3]]],[[1.5,NAN],[[0,2,1],[0,2,3]]],[[new Seen(1),0],[[0,0,0],[0,0,0]]],[[0,1],[[0,0,new Seen(2)],[0,0,new Seen(3)]]],
 [[&$cell,0],[[0,2,1],[0,2,1]]],[[0,1],[&$query,[0,2,1]]],[[0,1],[[&$offset,&$length,&$threshold],[0,2,1]]],
 [[0,1],[['0','2','1'],['0','2','1']]],[[0,1],[[0,2,true],[0,2,null]]]
 ];foreach([[0,2,0,3],[0,2,3,0],[0,PHP_INT_MAX,PHP_INT_MIN,PHP_INT_MAX],[PHP_INT_MAX,PHP_INT_MAX,0,3],[0,2,'0',3],[0,2,0,new Seen(9)],[-1,2,0,3],[0,-1,0,3],[0,2,0,null],[0,2,0,3,4],[&$offset,2,0,3],[0,&$length,0,3],[0,2,&$threshold,3],[0,2,0,&$upper]]as$q4){$cases[]=[[0,1],[$q4,$q4]];}$referenced=[0,2,0,3];$cases[]=[[0,1],[&$referenced,[0,2,0,3]]];$cases[]=[[&$cell,1],[[0,2,0,3],[0,2,0,3]]];mt_srand(5027);$pool=[PHP_INT_MIN,PHP_INT_MIN+1,-3,-1,0,0,1,3,PHP_INT_MAX-1,PHP_INT_MAX];for($test=0;$test<3000;$test++){$n=mt_rand(0,70);$values=[];for($i=0;$i<$n;$i++){$values[$i%2?'k'.$i:-$i-1]=$pool[mt_rand(0,count($pool)-1)];}$queries=[];for($i=0,$q=mt_rand(max(1,$n),max(1,$n*2));$i<$q;$i++){$queries[$i%2?'q'.$i:$i]=[mt_rand(0,$n+2),mt_rand(0,$n*2+1),$pool[mt_rand(0,count($pool)-1)],$pool[mt_rand(0,count($pool)-1)]];}$cases[]=[$values,$queries];}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as$case){try{echo serialize(bounded($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize([$cell,$query,$offset,$length,$threshold,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("err %v\nbefore %s\nafter %s", err, before, after)
	}
}

func BenchmarkRangeBoundedCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestBoundedScopesRuntime(t *testing.T) {
	bin, err := exec.LookPath("php")
	if err != nil {
		t.Skip("PHP unavailable")
	}
	for _, kind := range []string{"function", "method", "closure", "namespace", "strict"} {
		src := original
		call := "bounded($values,$queries)"
		switch kind {
		case "method":
			src = strings.Replace(src, "function bounded", "class C{function bounded", 1) + "}"
			call = "(new C)->bounded($values,$queries)"
		case "closure":
			src = strings.Replace(src, "function bounded", "$fn=static function", 1) + ";"
			call = "$fn($values,$queries)"
		case "namespace":
			src = strings.Replace(src, "<?php ", `<?php namespace Proof;function count($v){throw new \Exception('count');}function usort($a,$b){throw new \Exception('sort');}function array_fill($a,$b,$c){throw new \Exception('fill');}`, 1)
			src = strings.ReplaceAll(src, "array_slice(", "\\array_slice(")
		case "strict":
			src = strings.Replace(src, "<?php ", "<?php declare(strict_types=1);", 1)
		}
		fixed := rewritten(t, src)
		program := `mt_srand(4731);$pool=[PHP_INT_MIN,-3,-1,0,0,1,3,PHP_INT_MAX];for($t=0;$t<700;$t++){$values=[];$queries=[];$n=$t%41;for($i=0;$i<$n;$i++){$values[$i%2?'v'.$i:-$i-1]=$pool[mt_rand(0,7)];}for($i=0;$i<$n+2;$i++){$queries[]=[mt_rand(0,$n+2),$t%9===0?PHP_INT_MAX:mt_rand(0,$n+4),$pool[mt_rand(0,7)],$pool[mt_rand(0,7)]];}echo serialize(CALL);}foreach([[[PHP_INT_MIN,PHP_INT_MAX],[[0,2,PHP_INT_MIN,PHP_INT_MAX],[0,2,PHP_INT_MAX,PHP_INT_MAX]]],[[1,1,1],[[0,3,1,1],[0,3,1,1],[0,3,1,1]]]]as$case){[$values,$queries]=$case;echo serialize(CALL);}`
		program = strings.ReplaceAll(program, "CALL", call)
		before, err := exec.Command(bin, "-n", "-r", strings.TrimPrefix(src, "<?php ")+program).CombinedOutput()
		if err != nil {
			t.Fatal(kind, err, string(before))
		}
		after, err := exec.Command(bin, "-n", "-r", strings.TrimPrefix(fixed, "<?php ")+program).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(kind, err, string(before), string(after))
		}
	}
}
