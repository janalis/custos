package repeatedrangeproduct

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func materialized(_ bool) string {
	return strings.Replace(original, `$result[]=array_product(array_slice($values,$query[0],$query[1]));`, `$slice=array_slice($values,$query[0],$query[1]);$result[]=array_product($slice);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materialized(false)
	for _, s := range []string{src, strings.Replace(src, "function rangeProducts", "class Counter{function rangeProducts", 1) + "}", strings.Replace(src, "function rangeProducts", "$fn=static function", 1) + ";"} {
		rewritten(t, s)
	}
	for _, c := range [][2]string{{`$slice=array_slice`, `$slice=&array_slice`}, {`$slice=array_slice`, `$slice[0]=array_slice`}, {`$slice=array_slice($values,$query[0],$query[1]);`, `echo 1;`}, {`array_product($slice)`, `array_product($other)`}, {`$slice`, `$values`}, {`$slice`, `$queries`}, {`$slice`, `$query`}, {`$slice`, `$result`}, {`$slice`, `$_GET`}, {`$result[]=array_product($slice);`, `$result[]=array_product($slice);echo $slice;`}} {
		bad := strings.ReplaceAll(src, c[0], c[1])
		if g := engine(t).Analyze(syntax.ParseBest("bad.php", []byte(bad), syntax.Options{})); len(g) != 0 {
			t.Fatal(bad, g)
		}
	}
	closure := strings.Replace(src, "function rangeProducts", "$fn=function", 1)
	closure = strings.Replace(closure, "){", ")use($slice){", 1) + ";"
	if g := engine(t).Analyze(syntax.ParseBest("capture.php", []byte(closure), syntax.Options{})); len(g) != 0 {
		t.Fatal(g)
	}
}

func TestMaterializedPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, first := range []bool{false} {
		src := materialized(first)
		fixed := rewritten(t, src)
		setup := `;class Access implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'read'.$i;return $i===0?0:2;}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=1;$query=[0,2];$cases=[[[PHP_INT_MIN,PHP_INT_MAX],[[0,PHP_INT_MAX],[PHP_INT_MAX,PHP_INT_MAX]]],[[&$cell,0],[[0,2],[0,2]]],[[0,1],[&$query,[0,2]]],[[0,1],[new Access,new Access]],[[1,'a'],[[0,2],[0,2]]],[[1,2],[[-1,2],[0,-1]]]];mt_srand(41123);$pool=[PHP_INT_MIN,-3,-1,0,1,3,PHP_INT_MAX];for($t=0;$t<800;$t++){$values=[];for($i=0,$n=mt_rand(0,45);$i<$n;$i++){$values[$i%2?'v'.$i:-$i-1]=$pool[mt_rand(0,count($pool)-1)];}$queries=[];for($i=0,$q=max(1,$n);$i<$q;$i++){$queries[]=[mt_rand(0,$n+1),mt_rand(0,$n*2+1)];}$cases[]=[$values,$queries];}foreach($cases as$case){try{echo serialize(rangeProducts($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cell,$query,$cases]);`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+setup).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(first, err, string(before), string(after))
		}
	}
}

func BenchmarkMaterializedProduct(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("bench.php", []byte(materialized(false)), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
