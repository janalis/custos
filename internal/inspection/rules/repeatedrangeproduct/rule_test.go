package repeatedrangeproduct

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

const original = `<?php function rangeProducts(array $values,array $queries){$result=[];foreach($queries as $query){$result[]=array_product(array_slice($values,$query[0],$query[1]));}return $result;}`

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
	if r.ID() != "RepeatedRangeProduct" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function rangeProducts", "class Worker{function rangeProducts", 1) + "}", strings.Replace(original, "function rangeProducts", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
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
	setup := `set_error_handler(function($n,$m){echo $n.':'.$m;return true;});class Seen{function __destruct(){echo 'drop';}}class Access implements \ArrayAccess {function offsetExists($k):bool{return true;}function offsetGet($k):mixed{echo 'get'.$k;return [0,2][$k];}function offsetSet($k,$v):void{}function offsetUnset($k):void{}}$cell=2;$q=[0,2];$a=0;$b=2;$cases=[ [[PHP_INT_MAX,2],[[0,2],[0,1]]], [[PHP_INT_MAX,2,0],[[0,3],[0,2],[2,1]]], [[PHP_INT_MAX,0,2],[[0,3],[0,2],[2,1]]], [[],[]],[[1],[[0,1]]],[[3,1,2],[[0,1]]], [[2,1,4,8],[[0,4],[1,2],[2,PHP_INT_MAX],[3,0]]],[[0,PHP_INT_MAX],[[0,2],[1,1]]],[[1,2],[[2,2],[0,2]]],[[1,2],[[-1,2],[0,2]]],[[1,2],[[0,-1],[0,2]]],[[1,true],[[0,2],[0,2]]],[[new Seen,1],[[0,2],[0,2]]],[[1,2],[new Access,[0,2]]],[[&$cell,1],[[0,2],[0,2]]],[[1,2],[&$q,[0,2]]],[[1,2],[[&$a,&$b],[0,2]]], [['a'=>3,9=>1,'x'=>2],[[0,3],[1,2],[2,1]]],[[1,2],[[0,2,new Seen],[0,2]]],[[1,2],[[1=>2,0=>0],[0,2]]]];mt_srand(9813);$pool=[0,1,1,1,2,3];for($case=0;$case<6000;$case++){$values=[];$queries=[];for($i=0,$n=mt_rand(0,35);$i<$n;$i++){$values[$i%2?'v'.$i:$i*3]=$pool[mt_rand(0,count($pool)-1)];}for($i=0,$q=mt_rand(0,60);$i<$q;$i++){$queries[$i%2?'q'.$i:$i*3]=[mt_rand(0,$n+2),mt_rand(0,$n+3)];}$cases[]=[$values,$queries];}foreach([[-1,2],['1',2],[1.5,2],[null,2],[[1],2]] as $values){$cases[]=[$values,[[0,2],[0,2]]];}foreach([[],[0],[0,1,2],['x'=>0,1=>2],[0,'2'],[0,new Seen],[0,null],[-1,1],[0,-1]] as $query){$cases[]=[[1,2],[$query,[0,2]]];}foreach($cases as $case){try{$r=rangeProducts($case[0],$case[1]);echo serialize([$r,key($r),current($r),key($case[0]),current($case[0])]);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cases,$cell,$a,$b]);`
	for _, prefix := range []string{"", "declare(strict_types=1);", "namespace Proof; function array_slice($a,$b,$c){throw new \\RuntimeException('shadow');}"} {
		for _, kind := range []string{"function", "method", "closure"} {
			src := original
			program := setup
			switch kind {
			case "method":
				src = strings.Replace(src, "function rangeProducts", "class Worker{public function rangeProducts", 1) + "}"
				program = strings.ReplaceAll(program, "rangeProducts(", "(new Worker)->rangeProducts(")
			case "closure":
				src = strings.Replace(src, "function rangeProducts", "$fn=function", 1) + ";"
				program = strings.ReplaceAll(program, "rangeProducts(", "$fn(")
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

func BenchmarkRangeProduct(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
