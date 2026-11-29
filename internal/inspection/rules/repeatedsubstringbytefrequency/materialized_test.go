package repeatedsubstringbytefrequency

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func materializedSource() string {
	return strings.Replace(original, `$result[]=substr_count(substr($text,$query[0],$query[1]),$query[2]);`, `$slice=substr($text,$query[0],$query[1]);$result[]=substr_count($slice,$query[2]);`, 1)
}

func TestMaterializedShapes(t *testing.T) {
	src := materializedSource()
	for _, text := range []string{src, strings.Replace(src, "function byteCounts", "class Counter{function byteCounts", 1) + "}", strings.Replace(src, "function byteCounts", "$fn=static function", 1) + ";"} {
		fixed := rewritten(t, text)
		f := syntax.ParseBest("fixed.php", []byte(fixed), syntax.Options{})
		if len(f.Errors) != 0 || len(engine(t).Analyze(f)) != 0 {
			t.Fatal(fixed, f.Errors)
		}
	}
	for _, change := range [][2]string{{`$slice=substr($text,$query[0],$query[1]);`, `echo 1;`}, {`$slice=substr($text,$query[0],$query[1]);`, `$slice[0]=substr($text,$query[0],$query[1]);`}, {`$slice=substr($text,$query[0],$query[1]);`, `$slice=0;`}, {`$slice`, `$text`}, {`$slice`, `$queries`}, {`$slice`, `$query`}, {`$slice`, `$result`}, {`$slice`, `$_GET`}, {`$slice=substr`, `$slice=&substr`}, {`substr_count($slice,`, `substr_count($other,`}, {`$slice=substr($text,$query[0],$query[1]);`, `$slice=substr($text,$query[0],$query[1]);echo $slice;`}} {
		text := strings.ReplaceAll(src, change[0], change[1])
		if got := engine(t).Analyze(syntax.ParseBest("bad.php", []byte(text), syntax.Options{})); len(got) != 0 {
			t.Fatal(text, got)
		}
	}
	closure := strings.Replace(src, "function byteCounts", "$fn=function", 1)
	closure = strings.Replace(closure, "){", ")use($slice){", 1) + ";"
	if got := engine(t).Analyze(syntax.ParseBest("capture.php", []byte(closure), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestMaterializedPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := materializedSource()
	fixed := rewritten(t, src)
	setup := `;class Access implements ArrayAccess{function offsetExists($i):bool{return true;}function offsetGet($i):mixed{echo 'read'.$i;return $i===0?0:($i===1?2:"a");}function offsetSet($i,$v):void{}function offsetUnset($i):void{}}class Needle{function __toString(){echo 'string';return 'a';}}set_error_handler(function($n,$m){throw new ErrorException($m,0,$n);});$offset=0;$length=2;$needle='a';$query=[0,2,'a'];$cases=[['aaaa',[[0,PHP_INT_MAX,'a'],[PHP_INT_MAX,PHP_INT_MAX,'a'],[1,0,'a'],[0,4,'b']]],['aaaa',[[0,4,'aa'],[0,4,'aa'],[0,4,'aa'],[0,4,'aa']]],['ab',[new Access,new Access]],['ab',[[0,2,new Needle],[0,2,new Needle]]],['ab',[[0,0,''],[0,2,'a']]],['ab',[[-1,1,'a'],[0,-1,'b']]],['ab',[&$query,[0,2,'a']]],['ab',[[&$offset,&$length,&$needle],[0,2,'a']]]];mt_srand(3923);for($t=0;$t<1000;$t++){$text='';for($i=0,$n=mt_rand(0,70);$i<$n;$i++){$text.=chr(mt_rand(0,255));}$queries=[];for($i=0,$q=max(1,$n);$i<$q;$i++){$queries[]=[mt_rand(0,$n+1),mt_rand(0,$n*2+1),chr(mt_rand(0,255))];}$cases[]=[$text,$queries];}foreach($cases as$case){try{echo serialize(byteCounts($case[0],$case[1]));}catch(Throwable$e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$offset,$length,$needle,$query,$cases]);`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+setup).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+setup).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after))
	}
}

func BenchmarkMaterializedByteFrequency(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("bench.php", []byte(materializedSource()), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
