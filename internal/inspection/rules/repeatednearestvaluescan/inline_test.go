package repeatednearestvaluescan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const inlineOriginal = `<?php function nearest(array $values,array $queries){$out=[];foreach($queries as $query){$best=null;$distance=PHP_INT_MAX;foreach($values as $value){if(abs($value-$query)<$distance){$distance=abs($value-$query);$best=$value;}}$out[]=$best;}return $out;}`

func TestInlineShapes(t *testing.T) {
	for _, src := range []string{inlineOriginal, strings.Replace(inlineOriginal, "function nearest", "class Finder{function nearest", 1) + "}", strings.Replace(inlineOriginal, "function nearest", "$fn=static function", 1) + ";", strings.Replace(strings.Replace(inlineOriginal, "function nearest", "$fn=function", 1), "){", ")use($candidate){", 1) + ";"} {
		rewritten(t, src)
	}
	for _, change := range [][2]string{
		{`abs($value-$query)<$distance`, `abs($value+$query)<$distance`},
		{"abs($value-$query)<$distance", "abs($query-$value)<$distance"},
		{"abs($value-$query)<$distance", "abs($value-$query)<=$distance"},
		{"$distance=abs($value-$query);", "$distance=abs($value+$query);"},
		{"$distance=abs($value-$query);", "$distance=$value;"},
		{"$distance=abs($value-$query);", "$distance=custom($value-$query);"},
		{"$distance=abs($value-$query);", "$distance=abs(num:$value-$query);"},
	} {
		src := strings.Replace(inlineOriginal, change[0], change[1], 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := strings.Replace(original, "$candidate=abs($value-$query);", "$candidate[0]=abs($value-$query);", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bad.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestInlinePHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, inlineOriginal)
	setup := `;set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$cell=1;$query=0;$bound=intdiv(PHP_INT_MAX,4);$cases=[[[2,0],[1,1]],[[0,2],[1,1]],[[4,0,4,0],[2,2,2,2]],[[PHP_INT_MIN,PHP_INT_MAX],[0,PHP_INT_MIN]],[[-$bound,$bound],[0,0]],[[&$cell,2],[0,1]],[[0,2],[&$query,1]],[[null,true],[0,1]],[[1,'2'],[0,1]],[[NAN,INF],[0,1]],[[new stdClass,0],[0,1]]];mt_srand(811);for($test=0;$test<1500;$test++){$values=[];$queries=[];for($i=0,$n=mt_rand(0,45);$i<$n;$i++){$values[$i%2?'v'.$i:-$i-1]=mt_rand(-9,9);}for($i=0,$q=max(1,$n);$i<$q;$i++){$queries[$i%2?'q'.$i:$i]=mt_rand(-12,12);}$cases[]=[$values,$queries];}foreach($cases as$case){try{echo serialize(nearest($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cell,$query,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(inlineOriginal, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after))
	}
}
