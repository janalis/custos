package sortusedformedian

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
		{`function middle`, `function &middle`},
		{`array $values`, `array &$values`},
		{`array $values`, `...$values`},
		{`array $values`, `array $values=[]`},
		{`array $values`, `$values`},
		{`$values`, `$_GET`},
		{`$values`, `$this`},
		{`sort($values);`, `sort($values);echo 1;`},
		{`sort($values);`, `echo 1;`},
		{`sort($values);`, `$x=1;`},
		{`sort($values);`, `other($values);`},
		{`sort($values);`, `sort();`},
		{`sort($values);`, `sort($values,SORT_NUMERIC);`},
		{`sort($values);`, `sort(array:$values);`},
		{`sort($values);`, `sort(...$values);`},
		{`sort($values);`, `sort(...);`},
		{`sort($values);`, `sort($other);`},
		{`sort($values);`, `sort($values[0]);`},
		{`return $values[intdiv(count($values),2)];`, `echo 1;`},
		{`return $values[intdiv(count($values),2)];`, `return $values;`},
		{`return $values[intdiv(count($values),2)];`, `return $other[intdiv(count($values),2)];`},
		{`intdiv(count($values),2)`, `0`},
		{`intdiv(count($values),2)`, `other(count($values),2)`},
		{`intdiv(count($values),2)`, `intdiv(count($values),2,3)`},
		{`intdiv(count($values),2)`, `intdiv(num1:count($values),num2:2)`},
		{`intdiv(count($values),2)`, `intdiv(count($values),3)`},
		{`intdiv(count($values),2)`, `intdiv(count($values),2.0)`},
		{`intdiv(count($values),2)`, `intdiv(count($values),1+1)`},
		{`count($values)`, `count($other)`},
		{`count($values)`, `count()`},
		{`count($values)`, `count($values,COUNT_RECURSIVE)`},
		{`count($values)`, `count(...)`},
		{`count($values)`, `count(...$values)`},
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
	for _, src := range []string{`<?php function middle(array $values);`, strings.Replace(original, `$values[intdiv(count($values),2)]`, `$values{intdiv(count($values),2)}`, 1)} {
		if got := e.Analyze(syntax.Parse("unsupported.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
}

func TestFixBoundaries(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "sort(", "/* keep */sort(", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1)} {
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
	src := strings.ReplaceAll(original, "$values", "$__custosMedianSelect")
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosMedian1Select = static function") {
		t.Fatal(got)
	}
	name := "$__custosMedian" + strings.Repeat("_", 1<<17) + "Select"
	src = strings.ReplaceAll(original, "$values", name)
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

func TestShadowedBuiltin(t *testing.T) {
	src := `<?php namespace Custom; function intdiv($a,$b){return 0;} ` + strings.TrimPrefix(original, "<?php ")
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
