package repeatedprefixsum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRejectedShapes(t *testing.T) {
	e := engine(t)
	cases := [][2]string{
		{`function totals`, `function &totals`},
		{`array $values`, `array &$values`},
		{`array $values`, `...$values`},
		{`array $values`, `array $values=[]`},
		{`array $values`, `$values`},
		{`$values`, `$_GET`},
		{`$result=[];`, `$_GET=[];`},
		{`for($i=1;`, `for($_POST=1;`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result =& $values;`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$values=[];`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`for($i=1;`, `for($i=0;`},
		{`for($i=1;$i<=count($values);$i++)`, `while(true)`},
		{`for($i=1;`, `for($i=1,$j=1;`},
		{`for($i=1;`, `for(++$i;`},
		{`for($i=1;`, `for($values=1;`},
		{`for($i=1;`, `for($result=1;`},
		{`for($i=1;`, `for($a[0]=1;`},
		{`$i<=count($values)`, `$i<count($values)`},
		{`$i<=count($values)`, `true`},
		{`count($values)`, `count($other)`},
		{`count($values)`, `count(value:$values)`},
		{`count($values)`, `count(...$values)`},
		{`count($values)`, `count(...)`},
		{`count($values)`, `count()`},
		{`count($values)`, `other($values)`},
		{`count($values)`, `1`},
		{`$i++`, `$i--`},
		{`$i++`, `$j++`},
		{`$i++`, `$i+=1`},
		{`$result[]=array_sum`, `echo array_sum`},
		{`$result[]=array_sum`, `$result=array_sum`},
		{`$result[]=array_sum`, `$result[0]=array_sum`},
		{`$result[]=array_sum`, `$other[]=array_sum`},
		{`array_sum(array_slice($values,0,$i))`, `array_sum($values)`},
		{`array_sum(array_slice($values,0,$i))`, `other($values)`},
		{`array_slice($values,0,$i)`, `array_slice($values,1,$i)`},
		{`array_slice($values,0,$i)`, `array_slice($values,0,$j)`},
		{`array_slice($values,0,$i)`, `array_slice($other,0,$i)`},
		{`array_slice($values,0,$i)`, `array_slice($values,0,$i,true)`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result[]=array_sum(array_slice($values,0,$i));`, `$result[]=array_sum(array_slice($values,0,$i)); echo 1;`},
		{`$result=[];`, `$result=[]; echo 1;`},
	}
	for _, change := range cases {
		src := strings.Replace(original, change[0], change[1], 1)
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("%v parse errors: %v", change, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("%v: %+v", change, got)
		}
	}
	// Abstract declarations never have an algorithm body.
	if got := e.Analyze(syntax.Parse("abstract.php", []byte(`<?php function totals(array $values);`), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestFixBoundaries(t *testing.T) {
	e := engine(t)
	for _, src := range []string{strings.Replace(original, "$result=[];", "/* explanation */ $result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1); ", 1)} {
		got := e.Analyze(syntax.Parse("boundary.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
	src := strings.ReplaceAll(original, "$result", "$__custosResult")
	got := e.Analyze(syntax.Parse("names.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custos_Result") {
		t.Fatal(got)
	}
}

func TestBareLoopBody(t *testing.T) {
	src := strings.Replace(original, `{ $result[]=array_sum(array_slice($values,0,$i)); }`, `$result[]=array_sum(array_slice($values,0,$i));`, 1)
	if got := engine(t).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestLegacyArraySyntax(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}, PHP: phpversion.PHP53})
	if err != nil {
		t.Fatal(err)
	}
	got := e.Analyze(syntax.Parse("legacy.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "= array();") {
		t.Fatal(got)
	}
}
