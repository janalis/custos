package repeatednearestvaluescan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const original = `<?php function nearest(array $values,array $queries){$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){$candidate=abs($value-$query);if($candidate<$distance){$distance=$candidate;$best=$value;}}$out[]=$best;}return $out;}`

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
	if New().ID() != "RepeatedNearestValueScan" || len(New().Kinds()) != 3 {
		t.Fatal(New())
	}
	New().(interface{ Semantic() }).Semantic()
	callable(nil)
}

func TestCallables(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function nearest", "class Finder{public function nearest", 1) + "}", strings.Replace(original, "function nearest", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(original, "function nearest", "$fn=function", 1), "){", ")use($unused){", 1) + ";"} {
		rewritten(t, src)
	}
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, original)
	setup := `;class Seen{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=1;$query=0;$limit=intdiv(PHP_INT_MAX,4);$cases=[
 [[],[0,1]],[[0],[0]],[[0,1],[]],[[0,1],[0]],[[2,0],[1,1]],[[0,2],[1,1]],[[4,0,4,0],[2,2,2,2]],
 [[-$limit,$limit],[0,0]],[[PHP_INT_MIN,PHP_INT_MAX],[0,PHP_INT_MIN]],[[PHP_INT_MAX,0],[0,1]],[[-$limit-1,0],[0,1]],[[0,$limit+1],[0,1]],
 [[0,1],[PHP_INT_MIN,PHP_INT_MAX]],[[1,'2'],[0,3]],[[1.2,2.3],[0,3]],[[null,true],[0,1]],[[NAN,INF],[0,1]],[[new Seen(1),0],[0,1]],[[0,1],[new Seen(2),0]],
 [[&$cell,0],[0,1]],[[0,1],[&$query,1]],[[0,1],['0','1']],[[0,1],[null,true]],[[0,1],[[],[]]],[[[],[]],[0,1]]
 ];mt_srand(4409);for($test=0;$test<3000;$test++){$n=mt_rand(0,55);$values=[];for($i=0;$i<$n;$i++){$values[$i%2?'k'.$i:-$i-1]=match($test%4){0=>mt_rand(-20,20),1=>$limit-mt_rand(0,100),2=>-$limit+mt_rand(0,100),3=>($i%2?2:0)};}$queries=[];for($i=0,$q=mt_rand(max(1,$n),max(1,$n*2));$i<$q;$i++){$queries[$i%2?'q'.$i:$i]=match($test%4){0=>mt_rand(-30,30),1=>$limit-mt_rand(0,110),2=>-$limit+mt_rand(0,110),3=>1};}$cases[]=[$values,$queries];}$beforeFunctions=get_defined_functions()['user'];gc_enable();gc_collect_cycles();foreach($cases as$case){try{echo serialize(nearest($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize(array_values(array_diff(get_defined_functions()['user'],$beforeFunctions)));echo 'cycles:'.gc_collect_cycles();echo serialize([$cell,$query,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(original, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("err %v\nbefore %s\nafter %s", err, before, after)
	}
}

func BenchmarkNearestScan(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
