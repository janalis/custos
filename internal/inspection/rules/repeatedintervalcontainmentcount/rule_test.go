package repeatedintervalcontainmentcount

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function intervals(array $values,array $queries){$result=[];foreach($queries as $query){$count=0;foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}$result[]=$count;}return $result;}`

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
	parsed := syntax.ParseBest("fixed.php", out, syntax.Options{})
	if len(parsed.Errors) != 0 || len(engine(t, phpversion.PHP80).Analyze(parsed)) != 0 {
		t.Fatal(string(out), parsed.Errors)
	}
	return string(out)
}

func TestContract(t *testing.T) {
	if New().ID() != "RepeatedIntervalContainmentCount" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	callable(nil)
}

func TestCallableScopes(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function intervals", "class C { public function intervals", 1) + "}", strings.Replace(original, "function intervals", "$fn=static function", 1) + ";"} {
		rewritten(t, src)
	}
	for _, capture := range []string{"&$unused", "$result", "$values", "$queries", "$query", "$value", "$count"} {
		src := strings.Replace(original, "function intervals", "$fn=function", 1)
		src = strings.Replace(src, "){", ")use("+capture+"){", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := strings.Replace(original, "function intervals", "$fn=function", 1)
	src = strings.Replace(src, "){", ")use($unused){", 1) + ";"
	rewritten(t, src)
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, original)
	setup := `;class Seen{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}class Bomb implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'bomb'.$i;throw new RuntimeException('offset'.$i);}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}class Row implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'read'.$i;return $i===0?-1:2;}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$row=[0,1];$query=[0,1];$cases=[
 [[],[new Row]],[[[0,2],[1,3]],[new Bomb,new Bomb]],[[new Bomb,new Bomb],[[0,1],[0,1]]],[[[0,2]],[[1,1]]],[[[0,2],[1,3]],[]],[[[0,2],[1,3]],[[0,1]]],
 [[[0,2],[1,3]],[[3,1],[3,1]]],[[[3,1],[0,4]],[[0,4],[0,4]]],
 [[[0,2],[1,3]],[[0],[0]]],[[[0,2],[1,3]],[new Row,new Row]],[[new Row,new Row],[[0,1],[0,1]]],
 [[[0,2,3],[1,2]],[[0,1],[0,1]]],[[[0],[1]],[[0,1],[0,1]]],[[0,1],[[0,1],[0,1]]],
 [[[0,'2'],[1,3]],[[0,1],[0,1]]],[[[0,2],[1,3]],[['0','1'],['0','1']]],
 [[[null,true],[false,1]],[[0,1],[0,1]]],[[[NAN,INF],[-INF,INF]],[[0,1],[0,1]]],
 [[[new Seen(1),new Seen(2)],[0,2]],[[0,1],[0,1]]],[[[0,2],[1,3]],[[new Seen(3),new Seen(4)],[0,1]]],
 [[&$row,[0,2]],[[0,1],[0,1]]],[[[&$cell,2],[0,2]],[[0,1],[0,1]]],
 [[[0,2],[1,3]],[&$query,[0,1]]],[[[0,2],[1,3]],[[0,&$cell],[0,1]]],
 [[[1=>3,0=>0],[1=>2,0=>2]],[[1=>2,0=>1],[1=>3,0=>3]]],
 [[[PHP_INT_MIN,PHP_INT_MIN],[PHP_INT_MAX,PHP_INT_MAX],[0,0],[PHP_INT_MIN,PHP_INT_MAX]],[[PHP_INT_MIN,PHP_INT_MIN],[PHP_INT_MAX,PHP_INT_MAX],[0,0],[PHP_INT_MIN,PHP_INT_MAX],[PHP_INT_MIN,0],[0,PHP_INT_MAX]]],
 [[-3=>[0,2],'a'=>[1,4]],[PHP_INT_MAX=>[1,1],"x\0"=>[0,1]]],
 [[[0,2],[1,3]],[[2=>0,3=>1],[2=>0,3=>1]]]
 ];mt_srand(8103);foreach([0,1,2,3,5,9,16,33,65]as$n){$values=[];for($i=0;$i<$n;$i++){$a=mt_rand(-9,9);$b=mt_rand(-9,9);$values[$i%2?'key'.$i:-$i-1]=[min($a,$b),max($a,$b)];}$queries=[];for($a=-10;$a<=10;$a++){for($b=$a;$b<=10;$b++){$queries[]=[1=>$b,0=>$a];}}$queries[]=[PHP_INT_MIN,PHP_INT_MAX];$queries[]=[PHP_INT_MAX,PHP_INT_MAX];$queries[]=[PHP_INT_MIN,PHP_INT_MIN];$cases[]=[$values,$queries];$cases[]=[array_fill(0,$n,[PHP_INT_MIN,PHP_INT_MAX]),$queries];}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as$case){try{echo serialize(intervals($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize([$cell,$row,$query,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("err %v\nbefore %s\nafter %s", err, before, after)
	}
}

func BenchmarkContainmentCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestCallablePHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	variants := []struct{ src, call string }{
		{strings.Replace(original, "function intervals", "class Counter {public function intervals", 1) + "}", `(new Counter)->intervals`},
		{strings.Replace(strings.Replace(original, "function intervals", "$fn=static function", 1), "){", ")use($unused){", 1) + ";", `$fn`},
	}
	for _, variant := range variants {
		src := variant.src
		if strings.Contains(src, "use($unused)") {
			src = strings.Replace(src, "<?php ", `<?php class Seen {function __destruct(){echo 'drop';}}$unused=new Seen;`, 1)
		}
		fixed := rewritten(t, src)
		tail := `;echo serialize(` + variant.call + `([[0,2],[2,5]],[[2,2],[4,5]]));unset($fn,$unused);`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(err, string(before), string(after))
		}
	}
}
