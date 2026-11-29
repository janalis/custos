package repeatedsubstringbytefrequency

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRejectedShapes(t *testing.T) {
	for _, c := range [][2]string{
		{`$result[]=substr_count`, `echo 1;$result[]=substr_count`},
		{`$query[2]`, `$value`},
		{`function byteCounts`, `function &intervals`},
		{`string $text`, `array &$text`},
		{`string $text`, `$text`},
		{`string $text`, `string $text=[]`},
		{`array $queries`, `...$queries`},
		{`array $queries`, `array &$queries`},
		{`array $queries`, `$queries`},
		{`$text`, `$_GET`},
		{`$queries`, `$this`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result=&$text;`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$text=[];`},
		{`$result=[];`, `$queries=[];`},
		{`$result=[];`, `$_POST=[];`},
		{`foreach($queries as $query)`, `while(true)`},
		{`foreach($queries as $query)`, `foreach($queries as &$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $key=>$query)`},
		{`foreach($queries as $query)`, `foreach($text as $query)`},
		{`foreach($queries as $query)`, `foreach($queries as $text)`},
		{`foreach($queries as $query)`, `foreach($queries as $queries)`},
		{`foreach($queries as $query)`, `foreach($queries as $result)`},
		{`foreach($queries as $query)`, `foreach($queries as $_GET)`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $text;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`substr($text,$query[0],$query[1])`, `substr($text,$query[1],$query[0])`},
		{`substr($text,$query[0],$query[1])`, `substr($text,$query[0],$query[1],true)`},
		{`substr($text,$query[0],$query[1])`, `substr(array:$text,offset:$query[0],length:$query[1])`},
		{`substr($text,$query[0],$query[1])`, `substr(...$text)`},
		{`substr($text,$query[0],$query[1])`, `1`},
		{`substr($text,$query[0],$query[1])`, `other($text,$query[0],$query[1])`},
		{`$result[]=substr_count(substr($text,$query[0],$query[1]),$query[2]);`, `echo 1;`},
		{`$result[]`, `$result[0]`},
		{`substr_count(substr($text,$query[0],$query[1]),$query[2])`, `substr_count(substr($text,$query[0],$query[1]),$query[2],0)`},
		{`substr_count(substr($text,$query[0],$query[1]),$query[2])`, `1`},
		{`$query[2]`, `$query[1]`},
		{`$query[2]`, `$query`},
		{`substr($text,$query[0],$query[1])`, `substr($text,$query[0],$query[1],true)`},
		{`substr($text,$query[0],$query[1])`, `other($text,$query[0],$query[1])`},
	} {
		src := strings.Replace(original, c[0], c[1], 1)
		f := syntax.ParseBest("bad.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(src, f.Errors)
		}
		if got := engine(t).Analyze(f); len(got) > 0 {
			t.Fatalf("%s %+v", src, got)
		}
	}
}

func TestScopesGuardsAndMemo(t *testing.T) {
	for _, src := range []string{original + "function line(){return __LINE__;}", strings.Replace(original, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(original, "$result=[];", "/*keep*/$result=[];", 1)} {
		got := engine(t).Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
	}
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP74, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	got := e.Analyze(syntax.ParseBest("old.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$other", "$result"} {
		src := strings.Replace(original, "function byteCounts", "$f=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := engine(t).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function byteCounts", "$f=function", 1) + ";"
	rewritten(t, strings.Replace(src, "){", ")use($other){", 1))
	rewritten(t, strings.ReplaceAll(original, "$result", "$__custosByteFrequencyCount"))
	for _, src := range []string{"<?php function f(){}", strings.ReplaceAll(original, "$queries", "$text")} {
		if got := engine(t).Analyze(syntax.ParseBest("skip.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	f := syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{})
	callable(f)
	f = syntax.ParseBest("memo.php", []byte(original), syntax.Options{})
	engine(t).Analyze(f)
	if value := f.Memo(ticksMemo{}, func() any { t.Fatal("source scan repeated"); return true }); value != false {
		t.Fatal(value)
	}
	rewritten(t, strings.ReplaceAll(original, "$result", "$__custosByteFrequency"+strings.Repeat("_", 1<<17)+"Result"))
}

func TestBareLoop(t *testing.T) {
	src := strings.Replace(original, `foreach($queries as $query){$result[]=substr_count(substr($text,$query[0],$query[1]),$query[2]);}`, `foreach($queries as $query)$result[]=substr_count(substr($text,$query[0],$query[1]),$query[2]);`, 1)
	rewritten(t, src)
}
