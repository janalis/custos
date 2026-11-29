package repeatedsubstringbytefrequency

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

const original = `<?php function byteCounts(string $text,array $queries){$result=[];foreach($queries as $query){$result[]=substr_count(substr($text,$query[0],$query[1]),$query[2]);}return $result;}`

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
	if r.ID() != "RepeatedSubstringByteFrequency" || len(r.Kinds()) != 3 {
		t.Fatal(r)
	}
	r.(interface{ Semantic() }).Semantic()
	for _, src := range []string{original, strings.Replace(original, "function byteCounts", "class Worker{function byteCounts", 1) + "}", strings.Replace(original, "function byteCounts", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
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
	fixed := rewritten(t, original)
	setup := `set_error_handler(function($n,$m){echo $n.':'.$m;return true;});class Access implements \ArrayAccess{function offsetExists($k):bool{return true;}function offsetGet($k):mixed{echo 'get'.$k;return [0,4,'a'][$k];}function offsetSet($k,$v):void{}function offsetUnset($k):void{}}class Seen{function __destruct(){echo 'drop';}}class TextNeedle{function __toString(){echo 'cast';return 'a';}function __destruct(){echo 'dropText';}}$offset=0;$length=4;$needle='a';$tuple=[0,4,'a'];$cases=[['',[]],['a',[[0,1,'a']]],['abba',[[0,4,'a']]],['abba',[[0,4,'a'],[1,2,'b'],[2,PHP_INT_MAX,'a'],[PHP_INT_MAX,PHP_INT_MAX,'a']]],['abba',[[-1,2,'a'],[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[[0,-1,'a'],[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[[null,true,'a'],[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[[1.2,2.8,'a'],[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[[0,new Seen,'a'],[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[new Access,[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[[&$offset,&$length,&$needle],[0,4,'a'],[1,2,'b'],[2,2,'x']]],['abba',[&$tuple,[0,4,'a'],[1,2,'b'],[2,2,'x']]]];foreach(['', 'aa', 'é', null, true, 1, [], new TextNeedle,new Seen] as $needleCase){$cases[]=['aaaa',[[0,4,$needleCase],[0,0,$needleCase],[4,4,$needleCase],[0,4,'a']]];}$bytes='';for($i=0;$i<256;$i++)$bytes.=chr($i);$queries=[];for($i=0;$i<256;$i++)$queries[]=[0,PHP_INT_MAX,chr($i)];$cases[]=[$bytes,$queries];$cases[]=["a\0a\xffa",array_fill(0,5,[0,5,"\0"])];$cases[]=['aaaa',[[0,4,'aa'],[0,3,'aa'],[1,3,'aa'],[0,4,'a']]];mt_srand(419);for($case=0;$case<5000;$case++){$text='';for($i=0,$n=mt_rand(0,64);$i<$n;$i++)$text.=chr($case%2?mt_rand(0,255):mt_rand(97,99));$queries=[];$q=$case%3?($n+mt_rand(0,20)):mt_rand(0,90);for($i=0;$i<$q;$i++){$queries[$i%2?'q'.$i:$i*3]=[mt_rand($case%3?0:-2,$n+2),mt_rand($case%3?0:-2,$n+3),chr($case%2?mt_rand(0,255):mt_rand(97,100))];}$cases[]=[$text,$queries];}foreach($cases as $case){try{$r=byteCounts($case[0],$case[1]);echo serialize([$r,key($r),current($r)]);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cases,$offset,$length,$tuple]);`
	for _, prefix := range []string{"", "declare(strict_types=1);", "namespace Proof; function substr($v,$a,$b){throw new \\RuntimeException('shadow');} function substr_count($v,$n){throw new \\RuntimeException('shadow');} function strlen($v){throw new \\RuntimeException('shadow');}"} {
		src := original
		out := fixed
		if strings.Contains(prefix, "namespace") {
			src = strings.NewReplacer("substr(", "\\substr(", "substr_count(", "\\substr_count(").Replace(src)
			out = rewritten(t, src)
		}
		before := php(t, bin, prefix+"ob_start();"+strings.TrimPrefix(src, "<?php ")+setup+"$s=ob_get_clean();echo \\hash('sha256',$s);")
		after := php(t, bin, prefix+"ob_start();"+strings.TrimPrefix(out, "<?php ")+setup+"$s=ob_get_clean();echo \\hash('sha256',$s);")
		if string(before) != string(after) {
			t.Fatalf("%s %s %s", prefix, before, after)
		}
	}
}

func BenchmarkByteFrequency(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("b.php", []byte(original), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}
