package repeatedsubstringanagramqueries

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

const original = `<?php function anagramQueries(string $values,array $queries){$result=[];foreach($queries as $query){$result[]=count_chars(substr($values,$query[0],$query[2]),1)===count_chars(substr($values,$query[1],$query[2]),1);}return $result;}`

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
	if r.ID() != "RepeatedSubstringAnagramQueries" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function anagramQueries", "class Worker{function anagramQueries", 1) + "}", strings.Replace(original, "function anagramQueries", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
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
	setup := `set_error_handler(function($n,$m){echo $n.':'.$m;return true;});class Seen{function __destruct(){echo 'drop';}function __toString(){echo 'cast';return '2';}}class Access implements \ArrayAccess{function offsetExists($k):bool{return true;}function offsetGet($k):mixed{echo 'get'.$k;return [0,1,2][$k];}function offsetSet($k,$v):void{}function offsetUnset($k):void{}}$q=[0,1,2];$a=0;$b=1;$c=2;$cases=[['',[]],['a',[[0,0,1]]],['abba',[[0,2,2],[0,1,2],[3,0,99],[4,PHP_INT_MAX,1]]],['abcd',[[0,0,PHP_INT_MAX],[0,1,PHP_INT_MAX],[PHP_INT_MAX,PHP_INT_MAX,PHP_INT_MAX],[3,2,0]]],['ab',[[0,-1,2],[0,1,2]]],['ab',[[0,1,-1],[0,1,2]]],['ab',[new Access,[0,1,1]]],['ab',[&$q,[0,1,1]]],['ab',[[&$a,&$b,&$c],[0,1,1]]]];$bytes='';for($i=0;$i<256;$i++){$bytes.=chr($i);}$cases[]=[$bytes.strrev($bytes),array_fill(0,512,[0,256,256])];mt_srand(1743);for($case=0;$case<2000;$case++){$text='';for($i=0,$n=mt_rand(0,35);$i<$n;$i++){$text.=chr(mt_rand(0,7));}$queries=[];for($i=0,$q=mt_rand(0,60);$i<$q;$i++){$queries[$i%2?'q'.$i:$i*3]=[mt_rand(0,$n+2),mt_rand(0,$n+2),mt_rand(0,$n+3)];}$cases[]=[$text,$queries];}foreach([[],[0,1],[0,1,2,3],['x'=>0,1=>1,2=>1],[0,'1',2],[0,new Seen,2],[0,null,2],[-1,1,1],[0,1,-1],[0,1,[]]] as $query){$cases[]=['ab',[$query,[0,1,1]]];}foreach($cases as $case){try{$r=anagramQueries($case[0],$case[1]);echo serialize([$r,key($r),current($r)]);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cases,$a,$b,$c]);`
	for _, prefix := range []string{"", "declare(strict_types=1);", "namespace Proof; function count_chars($a,$b){throw new \\RuntimeException('shadow');}"} {
		for _, kind := range []string{"function", "method", "closure"} {
			src := original
			program := setup
			switch kind {
			case "method":
				src = strings.Replace(src, "function anagramQueries", "class Worker{public function anagramQueries", 1) + "}"
				program = strings.ReplaceAll(program, "anagramQueries(", "(new Worker)->anagramQueries(")
			case "closure":
				src = strings.Replace(src, "function anagramQueries", "$fn=function", 1) + ";"
				program = strings.ReplaceAll(program, "anagramQueries(", "$fn(")
			}
			if strings.Contains(prefix, "namespace") {
				src = strings.ReplaceAll(src, "count_chars(", "\\count_chars(")
				src = strings.ReplaceAll(src, "substr(", "\\substr(")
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

func BenchmarkAnagramQueries(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
