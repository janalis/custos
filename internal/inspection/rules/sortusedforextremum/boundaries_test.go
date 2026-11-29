package sortusedforextremum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRejectedShapes(t *testing.T) {
	e := engine(t, phpversion.PHP80)
	for _, change := range [][2]string{
		{`function extremum`, `function &extremum`},
		{`array $values`, `array &$values`},
		{`array $values`, `...$values`},
		{`array $values`, `array $values=[]`},
		{`array $values`, `$values`},
		{`$values`, `$_GET`},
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
		{`return $values[0];`, `echo 1;`},
		{`return $values[0];`, `return $values;`},
		{`return $values[0];`, `return $other[0];`},
		{`return $values[0];`, `return $values[1];`},
		{`return $values[0];`, `return $values['0'];`},
		{`return $values[0];`, `return $values[$i];`},
	} {
		src := strings.Replace(original, change[0], change[1], 1)
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("%v: %v", change, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Fatalf("%v: %+v", change, got)
		}
	}
	if got := e.Analyze(syntax.Parse("abstract.php", []byte(`<?php function extremum(array $values);`), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}

func TestFixBoundaries(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "sort(", "/* keep */ sort(", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1); ", 1)} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("boundary.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.Parse("old.php", []byte(original), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
	src := strings.ReplaceAll(original, "$values", "$__custosExtremumValues")
	got = engine(t, phpversion.PHP80).Analyze(syntax.Parse("names.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosExtremum_Key") {
		t.Fatal(got)
	}
}

func TestShadowedBuiltin(t *testing.T) {
	src := `<?php namespace Custom; function sort($x){} function f(array $a){sort($a);return $a[0];}`
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
