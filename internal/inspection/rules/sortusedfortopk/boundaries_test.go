package sortusedfortopk

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestRejectedShapes(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	for _, change := range [][2]string{
		{`function topk`, `function &topk`},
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
		{`return array_slice($values,0,3);`, `echo 1;`},
		{`array_slice($values,0,3)`, `$values`},
		{`array_slice($values,0,3)`, `other($values,0,3)`},
		{`array_slice($values,0,3)`, `array_slice($other,0,3)`},
		{`array_slice($values,0,3)`, `array_slice(array:$values,offset:0,length:3)`},
		{`array_slice($values,0,3)`, `array_slice($values,0)`},
		{`array_slice($values,0,3)`, `array_slice($values,1,3)`},
		{`array_slice($values,0,3)`, `array_slice($values,'0',3)`},
		{`array_slice($values,0,3)`, `array_slice($values,$i,3)`},
		{`array_slice($values,0,3)`, `array_slice($values,0,0)`},
		{`array_slice($values,0,3)`, `array_slice($values,0,-1)`},
		{`array_slice($values,0,3)`, `array_slice($values,0,3.0)`},
		{`array_slice($values,0,3)`, `array_slice($values,0,2+1)`},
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
	if got := e.Analyze(syntax.Parse("abstract.php", []byte(`<?php function topk(array $values);`), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}

func TestCountBoundaries(t *testing.T) {
	for _, tt := range []struct {
		raw  string
		want int64
		ok   bool
	}{
		{"1", 1, true}, {"9223372036854775807", 9223372036854775807, true}, {"0", 0, false}, {"", 0, false}, {"01", 0, false}, {"0x10", 0, false}, {"1_000", 0, false}, {"9223372036854775808", 0, false}, {"100000000000000000000", 0, false},
	} {
		value, ok := positiveCount(&syntax.Literal{LitKind: syntax.LitInt, Raw: tt.raw})
		if ok != tt.ok || (ok && value != tt.want) {
			t.Fatalf("%s: %d %v", tt.raw, value, ok)
		}
	}
}

func TestReportedVariants(t *testing.T) {
	for _, src := range []string{
		strings.Replace(original, "sort(", "/* keep */sort(", 1),
		strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1),
		strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1),
	} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("variant.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestShadowedBuiltin(t *testing.T) {
	src := `<?php namespace Custom; function array_slice($a,$b,$c){return array();} ` + strings.TrimPrefix(original, "<?php ")
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
