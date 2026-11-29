package repeatedrangekthselection

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function rangeSelections(array $values,array $queries){$result=[];foreach($queries as $query){$window=array_slice($values,$query[0],$query[1]);sort($window);$result[]=$window[$query[2]];}return $result;}`

func engine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: phpversion.PHP80})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t).Analyze(syntax.ParseBest("source.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(src, got)
	}
	out, _ := fixing.Apply([]byte(src), got[0].Fixes[0].Edits())
	f := syntax.ParseBest("fixed.php", out, syntax.Options{})
	if len(f.Errors) != 0 || len(engine(t).Analyze(f)) != 0 {
		t.Fatal(string(out), f.Errors)
	}
	return string(out)
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedRangeKthSelection" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	callable(nil)
}

func TestCallables(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function rangeSelections", "class Finder{public function rangeSelections", 1) + "}", strings.Replace(original, "function rangeSelections", "$fn=static function", 1) + ";"} {
		rewritten(t, src)
	}
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, original)
	setup := `;class Seen{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}class Access implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'read'.$i;return $i===0?0:($i===1?2:1);}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}class Bomb extends Access{function offsetGet($i):mixed{echo 'bomb'.$i;throw new RuntimeException('offset'.$i);}}set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=1;$query=[0,2,1];$offset=0;$length=2;$rank=1;$cases=[
 [[],[[0,1,0]]],[[1],[[0,1,0]]],[[1,2],[]],[[1,2],[[0,2,1]]],[[1,1],[[0,2,0],[0,2,1]]],
 [[PHP_INT_MIN,PHP_INT_MAX],[[0,PHP_INT_MAX,0],[0,PHP_INT_MAX,1]]],[[1,2],[[PHP_INT_MAX,PHP_INT_MAX,0],[0,2,0]]],[[1,2],[[0,0,0],[0,2,0]]],
 [[1,2],[[0,2,2],[0,2,0]]],[[1,2],[[0,2,PHP_INT_MAX],[0,2,0]]],[[1,2],[[0,2,-1],[0,2,0]]],[[1,2],[[-1,2,0],[0,-1,0]]],
 [[1,2],[[0],[0]]],[[1,2],[new Access,new Access]],[[1,2],[new Bomb,new Bomb]],[[1,2],[[0,1,0,3],[0,1,0,3]]],
 [[1,'a'],[[0,2,0],[0,2,1]]],[[1.5,NAN],[[0,2,0],[0,2,1]]],[[new Seen(1),0],[[0,1,0],[0,1,0]]],
 [[&$cell,0],[[0,2,0],[0,2,1]]],[[0,1],[&$query,[0,2,0]]],[[0,1],[[&$offset,&$length,&$rank],[0,2,1]]],
 [[0,1],[['0','2','1'],['0','2','1']]],[[0,1],[[0,2,true],[0,2,null]]]
 ];mt_srand(8767);$pool=[PHP_INT_MIN,PHP_INT_MIN+1,-3,-1,0,0,1,3,PHP_INT_MAX-1,PHP_INT_MAX];for($test=0;$test<3000;$test++){$n=mt_rand(0,70);$values=[];for($i=0;$i<$n;$i++){$values[$i%2?'k'.$i:-$i-1]=$pool[mt_rand(0,count($pool)-1)];}$queries=[];for($i=0,$q=mt_rand(max(1,$n),max(1,$n*2));$i<$q;$i++){$start=mt_rand(0,max(0,$n-1));$len=mt_rand(1,max(1,$n*2));$actual=min($len,$n-$start);$queries[$i%2?'q'.$i:$i]=[$start,$len,mt_rand(0,max(0,$actual-1))];}$cases[]=[$values,$queries];}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as$case){try{echo serialize(rangeSelections($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize([$cell,$query,$offset,$length,$rank,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("err %v\nbefore %s\nafter %s", err, before, after)
	}
}

func BenchmarkRangeKth(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
