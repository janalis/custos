package repeatedrangepredecessorscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRejectedShapes(t *testing.T) {
	for _, c := range [][2]string{
		{`($count===null||$value>$count)`, `true`},
		{`if($value<=`, `if($value<`},
		{`&&`, `||`},
		{`$count===null`, `true`},
		{`$count===null`, `$count==null`},
		{`$value>$count`, `$value>=$count`},
		{`$value>$count`, `$count>$value`},
		{`$count=$value;`, `$count=$query;`},
		{`$count=$value;`, `echo 1;`},
		{`$count=$value;`, `$count=$value;echo 1;`},
		{`$count=null;`, `$count=0;`},
		{`$query[2]`, `$query[1]`},
		{`if($value<=$query[2]&&($count===null||$value>$count)){$count=$value;}`, `echo 1;`},

		{`$query[0]`, `0`},
		{`as $value)`, `as &$value)`},
		{`as $value)`, `as $key=>$value)`},
		{`as $value)`, `as $result)`},

		{`function predecessors`, `function &intervals`},
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`array $values`, `array $values=[]`},
		{`array $queries`, `...$queries`},
		{`array $queries`, `array &$queries`},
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
		{`$result=[];`, `$_POST=[];`},
		{`foreach($queries as $query)`, `while(true)`},
		{`foreach($queries as $query)`, `foreach($queries as &$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $key=>$query)`},
		{`foreach($queries as $query)`, `foreach($values as $query)`},
		{`foreach($queries as $query)`, `foreach($queries as $values)`},
		{`foreach($queries as $query)`, `foreach($queries as $queries)`},
		{`foreach($queries as $query)`, `foreach($queries as $result)`},
		{`foreach($queries as $query)`, `foreach($queries as $_GET)`},
		{`$count=null;`, `echo 1;`},
		{`$count=null;`, `$count=1;`},
		{`$count=null;`, `$count='0';`},
		{`$count=null;`, `$query=0;`},
		{`$count=null;`, `$values=0;`},
		{`$count=null;`, `$queries=0;`},
		{`$count=null;`, `$result=0;`},
		{`$count=null;`, `$_GET=0;`},
		{`$result[]=$count;`, `echo 1;`},
		{`$result[]=$count;`, `$result=$count;`},
		{`$result[]=$count;`, `$result[0]=$count;`},
		{`$result[]=$count;`, `$other[]=$count;`},
		{`$result[]=$count;`, `$result[]=$other;`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`$count=null;`, `$count=null;echo 1;`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($values,$query[1],$query[0])`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($values,$query[0],$query[1],true)`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice(array:$values,offset:$query[0],length:$query[1])`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice(...$values)`},
		{`array_slice($values,$query[0],$query[1])`, `1`},
		{`array_slice($values,$query[0],$query[1])`, `other($values,$query[0],$query[1])`},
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

func TestFixBarriers(t *testing.T) {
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
	for _, capture := range []string{"&$other", "$count"} {
		src := strings.Replace(original, "function predecessors", "$f=function", 1) + ";"
		src = strings.Replace(src, "){", ")use("+capture+"){", 1)
		if got := engine(t).Analyze(syntax.ParseBest("closure.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(original, "function predecessors", "$f=function", 1) + ";"
	rewritten(t, strings.Replace(src, "){", ")use($other){", 1))
	rewritten(t, strings.ReplaceAll(original, "$result", "$__custosRangePredecessorCount"))
	for _, src := range []string{"<?php function f(){}", strings.ReplaceAll(original, "$queries", "$values")} {
		if got := engine(t).Analyze(syntax.ParseBest("skip.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	f := syntax.ParseBest("plain.php", []byte("<?php 1;"), syntax.Options{})
	callable(f)
}

func TestBareIfAndMemo(t *testing.T) {
	src := strings.Replace(original, `foreach(array_slice($values,$query[0],$query[1]) as $value){if($value<=$query[2]&&($count===null||$value>$count)){$count=$value;}}`, `foreach(array_slice($values,$query[0],$query[1]) as $value)if($value<=$query[2]&&($count===null||$value>$count)){$count=$value;}`, 1)
	rewritten(t, src)
	f := syntax.ParseBest("memo.php", []byte(original), syntax.Options{})
	engine(t).Analyze(f)
	if value := f.Memo(ticksMemo{}, func() any { t.Fatal("source scan repeated"); return true }); value != false {
		t.Fatal(value)
	}
	name := "$__custosRangePredecessor" + strings.Repeat("_", 1<<17) + "Result"
	rewritten(t, strings.ReplaceAll(original, "$result", name))
}
