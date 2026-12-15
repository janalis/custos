package repeatedrangeproduct

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestRejectedShapes(t *testing.T) {
	for _, c := range [][2]string{
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`$values`, `$_GET`},
		{`array_product(array_slice`, `array_product(array:array_slice`},
		{`array_product(array_slice($values,$query[0],$query[1]))`, `array_product(...$values)`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice(array:$values,offset:$query[0],length:$query[1])`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice(...$values)`},
		{`$query[0]`, `0`},

		{`function rangeProducts`, `function &intervals`},
		{`array $queries`, `...$queries`},
		{`array $queries`, `array &$queries`},
		{`array $queries`, `$queries`},
		{`$queries`, `$this`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$queries=[];`},
		{`$result=[];`, `$_POST=[];`},
		{`foreach($queries as $query)`, `while(true)`},
		{`foreach($queries as $query)`, `foreach($queries as &$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $key=>$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $queries)`},
		{`foreach($queries as $query)`, `foreach($queries as $result)`},
		{`foreach($queries as $query)`, `foreach($queries as $_GET)`},
		{`return $result;`, `echo $result;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`array_product(array_slice($values,$query[0],$query[1]))`, `array_product(array_slice($queries,$query[0],$query[1]))`},
		{`array_product(array_slice($values,$query[0],$query[1]))`, `array_product(array_slice($values,$query[0],$query[1]),0)`},
		{`array_product(array_slice($values,$query[0],$query[1]))`, `other(array_slice($values,$query[0],$query[1]))`},
		{`array_product(array_slice($values,$query[0],$query[1]))`, `1`},
		{`$result[]=array_product`, `echo array_product`},
		{`$result[]=array_product`, `$result[0]=array_product`},
		{`$result[]=array_product`, `$other[]=array_product`},
		{`$result[]=array_product`, `$result=array_product`},
		{`$result[]=array_product(array_slice($values,$query[0],$query[1]));`, `$result[]=array_product(array_slice($values,$query[0],$query[1]));echo 1;`},
	} {
		src := strings.Replace(original, c[0], c[1], 1)
		f := syntax.ParseBest("bad.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(src, f.Errors)
		}
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f); len(got) > 0 {
			t.Fatalf("%s %+v", src, got)
		}
	}
}

func TestReportBarriers(t *testing.T) {
	for _, src := range []string{original + "function line(){return __LINE__;}", strings.Replace(original, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(original, "$result=[];", "/*keep*/$result=[];", 1)} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
	}
	e := ruletest.Engine(t, New(), phpversion.PHP74)
	got := e.Analyze(syntax.ParseBest("old.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$other", "$query"} {
		src := strings.Replace(original, "function rangeProducts", "$f=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function rangeProducts", "$f=function", 1) + ";"
	reported(t, strings.Replace(src, "){", ")use($other){", 1))
	for _, src := range []string{"<?php function f(){}", strings.ReplaceAll(original, "$queries", "$values")} {
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("skip.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	f := syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{})
	astquery.FunctionParts(f)
}

func TestBareIf(t *testing.T) {
	src := strings.Replace(original, `foreach($queries as $query){$result[]=array_product(array_slice($values,$query[0],$query[1]));}`, `foreach($queries as $query)$result[]=array_product(array_slice($values,$query[0],$query[1]));`, 1)
	reported(t, src)
}
