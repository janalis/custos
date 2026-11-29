package repeatedwindowbitwisexor

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatalf("%s %+v", src, got)
	}
	ed := got[0].Fixes[0].Edits()[0]
	return src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
}

func php(t testing.TB, bin, code string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testbudget.Of(30*time.Second))
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "-n", "-r", code).CombinedOutput()
	if err != nil {
		if len(out) > 3000 {
			out = out[len(out)-3000:]
		}
		t.Fatalf("%v %s", err, out)
	}
	return string(out)
}

func TestScopesAndObservers(t *testing.T) {
	for _, src := range []string{original, strings.Replace(original, "function windows", "class Worker{public function windows", 1) + "}", strings.Replace(original, "function windows", "$fn=function", 1) + ";", strings.Replace(original, "<?php ", "<?php declare(strict_types=1); ", 1)} {
		rewritten(t, src)
	}
	for _, capture := range []string{"&$other", "$i", "$values", "$width", "$result", "$mask", "$value"} {
		src := strings.Replace(original, "function windows", "$fn=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function windows", "$fn=function", 1) + ";"
	rewritten(t, strings.Replace(src, "){", ")use($other){", 1))
	file := syntax.ParseBest("memo.php", []byte(original), syntax.Options{})
	engine(t, phpversion.PHP80).Analyze(file)
	if got := file.Memo(ticksMemo{}, func() any { t.Fatal("repeated observer scan"); return true }); got != false {
		t.Fatal(got)
	}
	callable(syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{}))
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("line.php", []byte(original+"function line(){return __LINE__;}"), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
	rewritten(t, strings.ReplaceAll(original, "$result", "$__custosWindowXor"+strings.Repeat("_", 1<<17)+"Result"))
}

func TestDifferentialRandom(t *testing.T) {
	bin, err := exec.LookPath("php")
	if err != nil {
		t.Skip("PHP unavailable")
	}
	setup := `set_error_handler(function($n,$m){echo $n.':'.$m;return true;});$cell=2;$cases=[[[],0],[[],1],[[],2],[[1],0],[[1],1],[[1],2],[[PHP_INT_MAX,2,0],2],[[PHP_INT_MAX,0,2],2],[[PHP_INT_MAX,2,0],4],[[0,1,0,2,0,3],2],[[&$cell,2,3],2],[[1.5,2,3],2],[[PHP_INT_MIN,0,PHP_INT_MAX,-1],2],[[[],1,2],2],[[new \stdClass,1,2],2],[[-1,2,3],2]];mt_srand(971);for($c=0;$c<6000;$c++){$a=[];for($i=0,$n=mt_rand(0,40);$i<$n;$i++){$a[$i%2?'v'.$i:$i*3]=mt_rand(-3,3);}$cases[]=[$a,mt_rand(-2,$n+3)];}foreach($cases as $case){try{$r=windows($case[0],$case[1]);echo serialize([$r,key($r),current($r),key($case[0]),current($case[0])]);}catch(\Throwable $e){echo get_class($e).':'.$e->getMessage();}}echo serialize([$cases,$cell]);`
	for _, prefix := range []string{"", "declare(strict_types=1);", "namespace Proof; function count($a){throw new \\RuntimeException('shadow');} function array_product($a){throw new \\RuntimeException('shadow');}"} {
		for _, kind := range []string{"function", "method", "closure"} {
			src := original
			program := setup
			switch kind {
			case "method":
				src = strings.Replace(src, "function windows", "class Worker{public function windows", 1) + "}"
				program = strings.ReplaceAll(program, "windows(", "(new Worker)->windows(")
			case "closure":
				src = strings.Replace(src, "function windows", "$fn=function", 1) + ";"
				program = strings.ReplaceAll(program, "windows(", "$fn(")
			}
			if strings.Contains(prefix, "namespace") {
				for _, name := range []string{"count", "array_product", "array_slice"} {
					src = strings.ReplaceAll(src, name+"(", "\\"+name+"(")
				}
			}
			fixed := rewritten(t, src)
			before := php(t, bin, prefix+"ob_start();"+strings.TrimPrefix(src, "<?php ")+program+"$s=ob_get_clean();echo \\hash('sha256',$s);")
			after := php(t, bin, prefix+"ob_start();"+strings.TrimPrefix(fixed, "<?php ")+program+"$s=ob_get_clean();echo \\hash('sha256',$s);")
			if before != after {
				t.Fatalf("%s %s %s %s", prefix, kind, before, after)
			}
		}
	}
}
