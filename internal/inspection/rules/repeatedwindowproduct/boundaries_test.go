package repeatedwindowproduct

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRejectedShapes(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	for _, change := range [][2]string{
		{`function windows`, `function &windows`},
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`array $values`, `array $values=[]`},
		{`int $width`, `int &$width`},
		{`int $width`, `...$width`},
		{`int $width`, `int $width=1`},
		{`int $width`, `$width`},
		{`$values`, `$_GET`},
		{`$width`, `$_POST`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result=&$values;`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$values=[];`},
		{`$result=[];`, `$width=[];`},
		{`$result=[];`, `$_GET=[];`},
		{`for($i=0;`, `for($i=1;`},
		{`for($i=0;`, `for(++$i;`},
		{`for($i=0;`, `for($values=0;`},
		{`for($i=0;`, `for($width=0;`},
		{`for($i=0;`, `for($result=0;`},
		{`for($i=0;`, `for($_POST=0;`},
		{`for($i=0;`, `for($a[0]=0;`},
		{`for($i=0;`, `for($i=0,$j=0;`},
		{`$i<=count($values)-$width`, `$i<count($values)-$width`},
		{`$i<=count($values)-$width`, `true`},
		{`count($values)-$width`, `count($values)+$width`},
		{`count($values)-$width`, `count($values)-$other`},
		{`count($values)-$width`, `1`},
		{`count($values)`, `count($other)`},
		{`count($values)`, `other($values)`},
		{`count($values)`, `count()`},
		{`count($values)`, `count(value:$values)`},
		{`count($values)`, `count(...$values)`},
		{`count($values)`, `count(...)`},
		{`count($values)`, `1`},
		{`$i++`, `$i--`},
		{`$i++`, `$j++`},
		{`$i++`, `$i+=1`},
		{`$result[]=array_product`, `echo array_product`},
		{`$result[]=array_product`, `$result=array_product`},
		{`$result[]=array_product`, `$result[0]=array_product`},
		{`$result[]=array_product`, `$other[]=array_product`},
		{`array_product(array_slice($values,$i,$width))`, `other($values)`},
		{`array_product(array_slice($values,$i,$width))`, `array_product($values)`},
		{`array_slice($values,$i,$width)`, `array_slice($values,$i,$other)`},
		{`array_slice($values,$i,$width)`, `array_slice($values,0,$width)`},
		{`array_slice($values,$i,$width)`, `array_slice($other,$i,$width)`},
		{`array_slice($values,$i,$width)`, `array_slice($values,$i,$width,true)`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`$result[]=array_product(array_slice($values,$i,$width));`, `$result[]=array_product(array_slice($values,$i,$width));echo 1;`},
	} {
		src := strings.Replace(original, change[0], change[1], 1)
		if src == original {
			t.Fatalf("missing mutation %v", change)
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("%v parse errors: %v", change, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("%v: %+v", change, got)
		}
	}
	src := strings.Replace(original, `for($i=0;$i<=count($values)-$width;$i++)`, `while(true)`, 1)
	if got := e.Analyze(syntax.Parse("while.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
	if got := e.Analyze(syntax.Parse("abstract.php", []byte(`<?php function windows(array $values,int $width);`), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}

func TestFixBoundaries(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$result=[];", "/* keep */$result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1)} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("boundary.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.Parse("old.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
	src := strings.ReplaceAll(original, "$result", "$__custosWindowProductCount")
	got = engine(t, phpversion.PHP80).Analyze(syntax.Parse("names.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosWindowProduct1Count") {
		t.Fatal(got)
	}
}

func TestBareLoopBody(t *testing.T) {
	src := strings.Replace(original, `{$result[]=array_product(array_slice($values,$i,$width));}`, `$result[]=array_product(array_slice($values,$i,$width));`, 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}
