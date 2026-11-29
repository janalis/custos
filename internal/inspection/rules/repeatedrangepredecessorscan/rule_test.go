package repeatedrangepredecessorscan

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

const original = `<?php function predecessors(array $values,array $queries){$result=[];foreach($queries as $query){$count=null;foreach(array_slice($values,$query[0],$query[1]) as $value){if($value<=$query[2]&&($count===null||$value>$count)){$count=$value;}}$result[]=$count;}return $result;}`

func engine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP80, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatalf("%s %+v", src, got)
	}
	e := got[0].Fixes[0].Edits()[0]
	return src[:e.Span.Start] + e.NewText + src[e.Span.End:]
}

func TestContractAndScopes(t *testing.T) {
	r := New()
	if r.ID() != "RepeatedRangePredecessorScan" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function predecessors", "class Worker{function predecessors", 1) + "}", strings.Replace(original, "function predecessors", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		fixed := rewritten(t, src)
		f := syntax.ParseBest("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) > 0 || len(engine(t).Analyze(f)) > 0 {
			t.Fatal(fixed, f.Errors)
		}
	}
}

func php(t testing.TB, bin, source string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testbudget.Of(30*time.Second))
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "-n", "-r", source).CombinedOutput()
	if err != nil {
		if len(out) > 3000 {
			out = out[len(out)-3000:]
		}
		t.Fatalf("%v %s", err, out)
	}
	return out
}

func TestDifferential(t *testing.T) {
	bin, err := exec.LookPath("php")
	if err != nil {
		t.Skip("PHP unavailable")
	}
	setup := `set_error_handler(function($n,$m){echo $n.':'.$m;return true;});class Seen{function __destruct(){echo 'drop';}}class Access implements \ArrayAccess{function offsetExists($k):bool{return true;}function offsetGet($k):mixed{echo 'get'.$k;return [0,2,1][$k];}function offsetSet($k,$v):void{}function offsetUnset($k):void{}}$cell=2;$q=[0,2,1];$a=0;$b=2;$c=1;$cases=[[[],[]],[[1],[[0,1,1]]],[[PHP_INT_MIN,PHP_INT_MAX],[[0,2,PHP_INT_MIN],[0,2,PHP_INT_MAX]]],[[2,1,2,3],[[0,4,2],[0,4,3],[0,4,4],[1,0,1]]],[[1,2],[[2,2,1],[0,PHP_INT_MAX,1]]],[[1,2],[[-1,2,1],[0,2,1]]],[[1,true],[[0,2,1],[0,2,1]]],[[new Seen,1],[[0,2,1],[0,2,1]]],[[1,2],[new Access,[0,2,1]]],[[&$cell,1],[[0,2,1],[0,2,1]]],[[1,2],[&$q,[0,2,1]]],[[1,2],[[&$a,&$b,&$c],[0,2,1]]],[['a'=>3,9=>1,'x'=>2],[[0,3,2],[1,2,1],[2,1,2]]]];mt_srand(617);$pool=[PHP_INT_MIN,-10,-2,-1,0,1,2,3,10,PHP_INT_MAX];for($case=0;$case<5000;$case++){$values=[];$queries=[];for($i=0,$n=mt_rand(0,35);$i<$n;$i++){$values[$i%2?'v'.$i:$i*3]=$pool[mt_rand(0,count($pool)-1)];}for($i=0,$q=mt_rand(0,60);$i<$q;$i++){$queries[$i%2?'q'.$i:$i*3]=[mt_rand(0,$n+2),mt_rand(0,$n+3),$pool[mt_rand(0,count($pool)-1)]];}$cases[]=[$values,$queries];}foreach([[-1,'2'],[null,2],[1.5,2],[[1],2]] as $values){$cases[]=[$values,[[0,2,1],[0,2,1]]];}foreach([[],[0,1],[0,1,2,3],['x'=>0,1=>2,2=>1],[0,'2',1],[0,new Seen,1],[0,2,null],[-1,1,1],[0,-1,1]] as $query){$cases[]=[[1,2],[$query,[0,2,1]]];}foreach($cases as $case){try{$r=predecessors($case[0],$case[1]);echo serialize([$r,key($r),current($r),key($case[0]),current($case[0])]);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cases,$cell,$a,$b,$c]);`
	for _, prefix := range []string{"", "declare(strict_types=1);", "namespace Proof; function array_slice($a,$b,$c){throw new \\RuntimeException('shadow');}"} {
		for _, kind := range []string{"function", "method", "closure"} {
			src := original
			program := setup
			switch kind {
			case "method":
				src = strings.Replace(src, "function predecessors", "class Worker{public function predecessors", 1) + "}"
				program = strings.ReplaceAll(program, "predecessors(", "(new Worker)->predecessors(")
			case "closure":
				src = strings.Replace(src, "function predecessors", "$fn=function", 1) + ";"
				program = strings.ReplaceAll(program, "predecessors(", "$fn(")
			}
			if strings.Contains(prefix, "namespace") {
				src = strings.ReplaceAll(src, "array_slice(", "\\array_slice(")
			}
			out := rewritten(t, src)
			before := php(t, bin, prefix+"ob_start();"+strings.TrimPrefix(src, "<?php ")+program+"$s=ob_get_clean();echo \\hash('sha256',$s);")
			after := php(t, bin, prefix+"ob_start();"+strings.TrimPrefix(out, "<?php ")+program+"$s=ob_get_clean();echo \\hash('sha256',$s);")
			if string(before) != string(after) {
				t.Fatalf("%s %s %s %s", prefix, kind, before, after)
			}
		}
	}
}

func BenchmarkRangePredecessor(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
