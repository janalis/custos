package repeatedsubstringpalindrome

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestRejectedShapes(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	for _, c := range [][2]string{
		{`$window=substr`, `echo 1;$window=substr`},
		{`$window=substr($text,$query[0],$query[1]);`, `echo 1;`},
		{`function palindromeRanges`, `function &palindromeRanges`},
		{`string $text`, `array &$text`},
		{`string $text`, `$text`},
		{`string $text`, `string $text=[]`},
		{`array $queries`, `int &$queries`},
		{`array $queries`, `...$queries`},
		{`array $queries`, `array $queries=1`},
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
		{`$result=[];`, `$_GET=[];`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $text;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`foreach($queries as $query)`, `while(true)`},
		{`foreach($queries as $query)`, `foreach($queries as &$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $key=>$query)`},
		{`foreach($queries as $query)`, `foreach($text as $query)`},
		{`foreach($queries as $query)`, `foreach($queries as $result)`},
		{`substr($text,$query[0],$query[1])`, `substr($text,$query[1],$query[0])`},
		{`substr($text,$query[0],$query[1])`, `substr($text,0,$query[1])`},
		{`substr($text,$query[0],$query[1])`, `substr($text,$query[0],1)`},
		{`$window=substr`, `$query=substr`},
		{`$result[]=$window===strrev($window);`, `echo 1;`},
		{`$result[]=$window===strrev($window);`, `$result=$window===strrev($window);`},
		{`$result[]=$window===strrev($window);`, `$result[0]=$window===strrev($window);`},
		{`$window===strrev($window)`, `$window==strrev($window)`},
		{`$window===strrev($window)`, `strrev($window)===$text`},
		{`$window===strrev($window)`, `$window`},
		{`strrev($window)`, `strrev()`},
		{`strrev($window)`, `strrev(value:$window)`},
		{`strrev($window)`, `strrev(...$window)`},
		{`strrev($window)`, `strrev(...)`},
		{`strrev($window)`, `strrev($other)`},
		{`strrev($window)`, `other($window)`},
		{`substr($text,$query[0],$query[1])`, `1`},
		{`substr($text,$query[0],$query[1])`, `substr()`},
		{`substr($text,$query[0],$query[1])`, `substr(...$query)`},
	} {
		src := strings.Replace(original, c[0], c[1], 1)
		f := syntax.ParseBest("bad.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("%s %+v", src, got)
		}
	}
}

func TestGuardedScopes(t *testing.T) {
	for _, src := range []string{original + "function observed(){return __LINE__;}", strings.Replace(original, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(original, "$result=[];", "/*keep*/$result=[];", 1)} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
	}
	e := ruletest.Engine(t, New(), phpversion.PHP74)
	if got := e.Analyze(syntax.ParseBest("old.php", []byte(original), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$other", "$window"} {
		src := strings.Replace(original, "function palindromeRanges", "$f=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function palindromeRanges", "$f=function", 1) + ";"
	reported(t, strings.Replace(src, "){", ")use($other){", 1))
	for _, src := range []string{"<?php function f(){}", "<?php function f(string $text,array $queries);", strings.ReplaceAll(original, "$queries", "$text")} {
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("skip.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	f := syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{})
	astquery.FunctionParts(f)
}
