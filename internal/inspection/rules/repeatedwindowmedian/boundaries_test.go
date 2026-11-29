package repeatedwindowmedian

import (
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestRejectedShapes(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	for _, change := range [][2]string{
		{`function middle_windows`, `function &middle_windows`},
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`array $values`, `array $values=[]`},
		{`int $width`, `int &$width`},
		{`int $width`, `...$width`},
		{`int $width`, `int $width=1`},
		{`int $width`, `$width`},
		{`$values`, `$_GET`},
		{`$width`, `$this`},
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
		{`$window=array_slice($values,$i,$width);`, `echo 1;`},
		{`$window=array_slice($values,$i,$width);`, `$values=array_slice($values,$i,$width);`},
		{`$window=array_slice($values,$i,$width);`, `$width=array_slice($values,$i,$width);`},
		{`$window=array_slice($values,$i,$width);`, `$i=array_slice($values,$i,$width);`},
		{`$window=array_slice($values,$i,$width);`, `$result=array_slice($values,$i,$width);`},
		{`$window=array_slice($values,$i,$width);`, `$_GET=array_slice($values,$i,$width);`},
		{`array_slice($values,$i,$width)`, `array_slice($values,$i,$other)`},
		{`array_slice($values,$i,$width)`, `array_slice($values,0,$width)`},
		{`array_slice($values,$i,$width)`, `array_slice($other,$i,$width)`},
		{`array_slice($values,$i,$width)`, `array_slice($values,$i,$width,true)`},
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
	} {
		src := strings.Replace(original, change[0], change[1], 1)
		if src == original {
			t.Fatalf("missing mutation %v", change)
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("%v parse errors %v", change, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("%v: %+v", change, got)
		}
	}
	src := strings.Replace(original, `for($i=0;$i<=count($values)-$width;$i++)`, `while(true)`, 1)
	for _, src := range []string{src, strings.ReplaceAll(original, "$width", "$values"), `<?php function middle_windows(array $values,int $width);`, strings.Replace(original, "$window[intdiv(count($window),2)]", "$window{intdiv(count($window),2)}", 1), strings.Replace(original, "$result[]", "$result{}", 1)} {
		if got := e.Analyze(syntax.Parse("unsupported.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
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
	src := strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1)
	f := syntax.Parse("strict.php", []byte(src), syntax.Options{})
	got = engine(t, phpversion.PHP80).Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 || fileHasTicks(f) {
		t.Fatal(got)
	}
	f.Memo(ticksMemo{}, func() any { return true })
	if fileHasTicks(f) {
		t.Fatal("memo replaced")
	}
}

func TestBoundedNames(t *testing.T) {
	src := strings.NewReplacer("$values", "$__custosWindowMedianValues", "$width", "$__custosWindowMedian1Requested", "$result", "$__custosWindowMedian2Result", "$i", "$__custosWindowMedian3Position", "$window", "$__custosWindowMedian4Sorted").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosWindowMedian5Tree = \\array_fill") {
		t.Fatal(got)
	}
	name := "$__custosWindowMedian" + strings.Repeat("_", 1<<17) + "Result"
	src = strings.ReplaceAll(original, "$result", name)
	f := syntax.Parse("hostile.php", []byte(src), syntax.Options{})
	e := engine(t, phpversion.PHP80)
	start := testbudget.CPU()
	got = e.Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatalf("long variable used %v CPU", elapsed)
	}
}

func TestBuiltinResolution(t *testing.T) {
	src := `<?php namespace Custom; function sort($a){return true;} ` + strings.TrimPrefix(original, "<?php ")
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
	src = `<?php namespace Custom; use function rsort as order_window; ` + strings.Replace(strings.TrimPrefix(original, "<?php "), "sort($window)", "order_window($window)", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("alias.php", []byte(src), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "Requested = $width - \\intdiv($width, 2);") {
		t.Fatal(got)
	}
}
