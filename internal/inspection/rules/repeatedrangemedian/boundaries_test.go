package repeatedrangemedian

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRejectedShapes(t *testing.T) {
	e := engine(t)
	for _, c := range [][2]string{
		{`$window=array_slice($values,$query[0],$query[1]);`, `echo 1;`},
		{`function rangeMedians`, `function &rangeMedians`},
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`array $values`, `array $values=[]`},
		{`array $queries`, `int &$queries`},
		{`array $queries`, `...$queries`},
		{`array $queries`, `array $queries=1`},
		{`array $queries`, `$queries`},
		{`$values`, `$_GET`},
		{`$queries`, `$this`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result=&$values;`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$values=[];`},
		{`$result=[];`, `$queries=[];`},
		{`$result=[];`, `$_GET=[];`},
		{`sort($window);`, `echo 1;`},
		{`sort($window);`, `$x=1;`},
		{`sort($window);`, `other($window);`},
		{`sort($window);`, `sort();`},
		{`sort($window);`, `sort($window,SORT_NUMERIC);`},
		{`sort($window);`, `sort(array:$window);`},
		{`sort($window);`, `sort($other);`},
		{`$result[]=$window[intdiv(count($window),2)];`, `echo 1;`},
		{`$result[]=$window[intdiv(count($window),2)];`, `$result=$window[intdiv(count($window),2)];`},
		{`$result[]=$window[intdiv(count($window),2)];`, `$result[0]=$window[intdiv(count($window),2)];`},
		{`$result[]=$window[intdiv(count($window),2)];`, `$other[]=$window[intdiv(count($window),2)];`},
		{`$window[intdiv(count($window),2)]`, `$window`},
		{`$window[intdiv(count($window),2)]`, `$other[intdiv(count($window),2)]`},
		{`intdiv(count($window),2)`, `0`},
		{`intdiv(count($window),2)`, `intdiv(count($window),3)`},
		{`intdiv(count($window),2)`, `intdiv(count($window),2.0)`},
		{`count($window)`, `count($other)`},
		{`count($window)`, `count()`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`sort($window);`, `sort($window);echo 1;`},
		{`foreach($queries as $query)`, `while(true)`},
		{`foreach($queries as $query)`, `foreach($queries as &$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $key=>$query)`},
		{`foreach($queries as $query)`, `foreach($values as $query)`},
		{`foreach($queries as $query)`, `foreach($queries as $result)`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($values,$query[1],$query[0])`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($values,0,$query[1])`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($values,$query[0],1)`},
		{`$window=array_slice`, `$query=array_slice`},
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

func TestBoundaries(t *testing.T) {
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
	if got := e.Analyze(syntax.ParseBest("old.php", []byte(original), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$counter", "$window"} {
		src := strings.Replace(original, "function rangeMedians", "$f=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := engine(t).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function rangeMedians", "$f=function", 1) + ";"
	rewritten(t, strings.Replace(src, "){", ")use($other){", 1))
	rewritten(t, strings.ReplaceAll(original, "$result", "$__custosRangeMedianCount"))
	for _, src := range []string{"<?php function f(){}", "<?php function f(array $values,array $queries);", strings.ReplaceAll(original, "$queries", "$values")} {
		if got := engine(t).Analyze(syntax.ParseBest("skip.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	f := syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{})
	callable(f)
}

func TestMemoAndHostileNames(t *testing.T) {
	f := syntax.ParseBest("memo.php", []byte(original), syntax.Options{})
	engine(t).Analyze(f)
	if value := f.Memo(ticksMemo{}, func() any { t.Fatal("source scan repeated"); return true }); value != false {
		t.Fatal(value)
	}
	src := strings.ReplaceAll(original, "$result", "$__custosRangeMedian"+strings.Repeat("_", 1<<17)+"Result")
	f = syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	if got := engine(t).Analyze(f); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal("hostile name", len(got))
	}
}
