package repeatedstringslicedrain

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
	for _, change := range [][2]string{
		{`function bytes`, `function &bytes`},
		{`string $remaining`, `string &$remaining`},
		{`string $remaining`, `...$remaining`},
		{`string $remaining`, `string $remaining=''`},
		{`string $remaining`, `$remaining`},
		{`$remaining`, `$_GET`},
		{`$remaining`, `$this`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result=&$remaining;`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$remaining=[];`},
		{`$result=[];`, `$_GET=[];`},
		{`$result=[];`, `$this=[];`},
		{`while($remaining!=='')`, `for(;;)`},
		{`$remaining!==''`, `true`},
		{`$remaining!==''`, `$remaining!=''`},
		{`$remaining!==''`, `$other!==''`},
		{`$remaining!==''`, `$remaining!==0`},
		{`$remaining!==''`, `$remaining!=='x'`},
		{`$result[]=$remaining[0];`, `echo 1;`},
		{`$result[]=$remaining[0];`, `$result=$remaining[0];`},
		{`$result[]=$remaining[0];`, `$result[0]=$remaining[0];`},
		{`$result[]=$remaining[0];`, `$other[]=$remaining[0];`},
		{`$result[]=$remaining[0];`, `$result[]=0;`},
		{`$result[]=$remaining[0];`, `$result[]=$other[0];`},
		{`$result[]=$remaining[0];`, `$result[]=$remaining[1];`},
		{`$remaining=substr($remaining,1);`, `echo 1;`},
		{`$remaining=substr($remaining,1);`, `$other=substr($remaining,1);`},
		{`$remaining=substr($remaining,1);`, `$remaining=1;`},
		{`substr($remaining,1)`, `other($remaining,1)`},
		{`substr($remaining,1)`, `substr($remaining)`},
		{`substr($remaining,1)`, `substr(string:$remaining,offset:1)`},
		{`substr($remaining,1)`, `substr(...$remaining)`},
		{`substr($remaining,1)`, `substr($remaining,...)`},
		{`substr($remaining,1)`, `substr($other,1)`},
		{`substr($remaining,1)`, `substr($remaining,0)`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $remaining;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`$result[]=$remaining[0];`, `$result[]=$remaining[0];echo 1;`},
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
	if got := e.Analyze(syntax.Parse("abstract.php", []byte(`<?php function bytes(string $remaining);`), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}

func TestVersionAndFixBoundaries(t *testing.T) {
	got := ruletest.Engine(t, New(), phpversion.PHP74).Analyze(syntax.Parse("old.php", []byte(original), syntax.Options{}))
	if len(got) != 0 {
		t.Fatal(got)
	}
	for _, src := range []string{strings.Replace(original, "$result=[];", "/* keep */$result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1)} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("boundary.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
	for _, src := range []string{strings.Replace(original, "!==''", "!==\"\"", 1), strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1)} {
		f := syntax.Parse("supported.php", []byte(src), syntax.Options{})
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f)
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatal(got)
		}
		if astquery.DeclaresTicks(f) {
			t.Fatal("unexpected ticks")
		}
	}
}

func TestShadowedBuiltin(t *testing.T) {
	src := `<?php namespace Custom; function substr($s,$offset){return $s;} ` + strings.TrimPrefix(original, "<?php ")
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}

func TestLegacyCurlyOffsets(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$remaining[0]", "$remaining{0}", 1), strings.Replace(original, "$result[]", "$result{}", 1)} {
		f := syntax.Parse("legacy.php", []byte(src), syntax.Options{Permissive: true})
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f); len(got) != 0 {
			t.Fatal(got)
		}
	}
}
