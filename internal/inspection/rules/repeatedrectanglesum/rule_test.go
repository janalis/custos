package repeatedrectanglesum

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function rectangles(array $matrix,array $queries){$out=[];foreach($queries as $query){$sum=0;for($row=$query[0];$row<=$query[2];$row++){for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}$out[]=$sum;}return $out;}`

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
	if New().ID() != "RepeatedRectangleSum" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	callable(nil)
}

func TestCallables(t *testing.T) {
	rewritten(t, strings.Replace(original, "{for($col=$query[1];$col<=$query[3];$col++){$sum+=$matrix[$row][$col];}}", "for($col=$query[1];$col<=$query[3];$col++)$sum+=$matrix[$row][$col];", 1))
	for _, src := range []string{original, strings.Replace(original, "function rectangles", "class Counter{public function rectangles", 1) + "}", strings.Replace(original, "function rectangles", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function rectangles", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		rewritten(t, src)
	}
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, original)
	setup := `;class Seen{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}class Access implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'read'.$i;return $i<2?0:1;}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}class Bomb extends Access{function offsetGet($i):mixed{echo 'bomb'.$i;throw new RuntimeException('offset'.$i);}}set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=1;$row=[1,2];$query=[0,0,0,1];$lo=0;$hi=1;$cases=[
 [[],[[0,0,-1,-1],[0,0,-1,-1]]],[[[1]],[[0,0,0,0],[0,0,0,0]]],[[[1,2]],[[0,0,0,1]]],[[[1,2]],[]],
 [[[PHP_INT_MAX,0],[0,0]],[[0,0,1,1],[1,1,1,1],[0,1,1,1],[0,0,0,0]]],
 [[[PHP_INT_MAX,1],[0,0]],[[0,0,0,0],[0,1,0,1],[0,0,1,1]]],[[[-1,2]],[[0,0,0,1],[0,0,0,1]]],
 [[[1,2],[3]],[[0,0,0,1],[0,0,0,1]]],[[[],[]],[[0,0,-1,-1],[0,0,-1,-1]]],[[1,2],[[0,0,-1,-1],[0,0,-1,-1]]],
 [[[1.5,NAN]],[[0,0,0,1],[0,0,0,1]]],[[['1','a']],[[0,0,0,1],[0,0,0,1]]],[[[new Seen(1),0]],[[0,1,0,1],[0,1,0,1]]],
 [[new Access,[0,0]],[[0,0,1,1],[0,0,1,1]]],[[new Bomb,[0,0]],[[0,0,1,1],[0,0,1,1]]],
 [[[1,2],[3,4]],[new Access,new Access]],[[[1,2],[3,4]],[new Bomb,new Bomb]],
 [[[1,2]],[[0],[0]]],[[[1,2]],[[0,0,0,1,2],[0,0,0,1,2]]],[[[1,2]],[['0','0','0','1'],['0','0','0','1']]],
 [[[1,2]],[[0,0,0,2],[0,0,0,2]]],[[[1,2]],[[0,0,PHP_INT_MAX,0],[0,0,0,0]]],[[[1,2]],[[PHP_INT_MAX,0,PHP_INT_MIN,0],[0,0,0,0]]],
 [[&$row,[0,0]],[[0,0,0,1],[0,0,0,1]]],[[[&$cell,0]],[[0,0,0,1],[0,0,0,1]]],[[[1,2]],[&$query,[0,0,0,1]]],[[[1,2]],[[&$lo,&$lo,&$lo,&$hi],[0,0,0,1]]],
 [[1=>[1,2],0=>[3,4]],[[0,0,1,1],[0,0,1,1]]],[[[1=>1,0=>2]],[[0,0,0,1],[0,0,0,1]]]
 ];mt_srand(6017);for($test=0;$test<2500;$test++){$r=mt_rand(1,7);$c=mt_rand(1,8);$matrix=[];for($i=0;$i<$r;$i++){$line=[];for($j=0;$j<$c;$j++){$line[]=mt_rand(0,50);}$matrix[]=$line;}$queries=[];for($i=0,$q=mt_rand(2,15);$i<$q;$i++){$a=mt_rand(0,$r-1);$b=mt_rand($a,$r-1);$x=mt_rand(0,$c-1);$y=mt_rand($x,$c-1);$queries[$i%2?'q'.$i:$i]=[$a,$x,$b,$y];}$cases[]=[$matrix,$queries];}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as$case){try{echo serialize(rectangles($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize([$cell,$row,$query,$lo,$hi,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("err %v\nbefore %s\nafter %s", err, before, after)
	}
}

func BenchmarkRectangleSum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
