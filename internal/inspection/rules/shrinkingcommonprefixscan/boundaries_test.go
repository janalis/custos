package shrinkingcommonprefixscan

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
		{`function common_prefix`, `function &common_prefix`},
		{`array $strings`, `array &$strings`},
		{`array $strings`, `...$strings`},
		{`array $strings`, `array $strings=[]`},
		{`array $strings`, `$strings`},
		{`$strings`, `$_GET`},
		{`$strings`, `$this`},
		{`$prefix=$strings[0];`, `echo 1;`},
		{`$prefix=$strings[0];`, `$prefix=&$strings[0];`},
		{`$prefix=$strings[0];`, `$prefix.=$strings[0];`},
		{`$prefix=$strings[0];`, `$strings=$strings[0];`},
		{`$prefix=$strings[0];`, `$_POST=$strings[0];`},
		{`$prefix=$strings[0];`, `$prefix[0]=$strings[0];`},
		{`$strings[0]`, `$strings[1]`},
		{`$strings[0]`, `$strings['0']`},
		{`$strings[0]`, `$other[0]`},
		{`$strings[0]`, `''`},
		{`foreach($strings as $string)`, `while(true)`},
		{`foreach($strings as $string)`, `foreach($strings as &$string)`},
		{`foreach($strings as $string)`, `foreach($strings as $key=>$string)`},
		{`foreach($strings as $string)`, `foreach($other as $string)`},
		{`foreach($strings as $string)`, `foreach($strings as $strings)`},
		{`foreach($strings as $string)`, `foreach($strings as $prefix)`},
		{`foreach($strings as $string)`, `foreach($strings as $_GET)`},
		{`while(strpos($string,$prefix)!==0)`, `for(;;)`},
		{`strpos($string,$prefix)!==0`, `true`},
		{`strpos($string,$prefix)!==0`, `strpos($string,$prefix)!=0`},
		{`strpos($string,$prefix)!==0`, `strpos($string,$prefix)!==false`},
		{`strpos($string,$prefix)!==0`, `strpos($string,$prefix)!==0.0`},
		{`strpos($string,$prefix)`, `0`},
		{`strpos($string,$prefix)`, `stripos($string,$prefix)`},
		{`strpos($string,$prefix)`, `strpos($string,$prefix,0)`},
		{`strpos($string,$prefix)`, `strpos(haystack:$string,needle:$prefix)`},
		{`strpos($string,$prefix)`, `strpos($string,...)`},
		{`strpos($string,$prefix)`, `strpos(...$string)`},
		{`strpos($string,$prefix)`, `strpos($other,$prefix)`},
		{`strpos($string,$prefix)`, `strpos($string,$other)`},
		{`$prefix=substr($prefix,0,-1);`, `echo 1;`},
		{`$prefix=substr($prefix,0,-1);`, `$other=substr($prefix,0,-1);`},
		{`substr($prefix,0,-1)`, `0`},
		{`substr($prefix,0,-1)`, `other($prefix,0,-1)`},
		{`substr($prefix,0,-1)`, `substr($prefix,0)`},
		{`substr($prefix,0,-1)`, `substr($other,0,-1)`},
		{`substr($prefix,0,-1)`, `substr($prefix,1,-1)`},
		{`substr($prefix,0,-1)`, `substr($prefix,0,1)`},
		{`substr($prefix,0,-1)`, `substr($prefix,0,-2)`},
		{`substr($prefix,0,-1)`, `substr($prefix,0,-1.0)`},
		{`return $prefix;`, `echo $prefix;`},
		{`return $prefix;`, `return $string;`},
		{`$prefix=$strings[0];`, `$prefix=$strings[0];echo 1;`},
		{`while(strpos($string,$prefix)!==0)`, `echo 1;while(strpos($string,$prefix)!==0)`},
		{`$prefix=substr($prefix,0,-1);`, `$prefix=substr($prefix,0,-1);echo 1;`},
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
	for _, src := range []string{`<?php function common_prefix(array $strings);`, strings.Replace(original, "$strings[0]", "$strings{0}", 1)} {
		if got := e.Analyze(syntax.Parse("unsupported.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
}

func TestFixBoundaries(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$prefix=$strings[0];", "/* keep */$prefix=$strings[0];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1)} {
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
	src = `<?php function common_prefix(array $strings){$prefix=$strings[0];foreach($strings as $string)while(strpos($string,$prefix)!==0)$prefix=substr($prefix,0,-1);return $prefix;}`
	got = engine(t, phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
}

func TestBoundedNames(t *testing.T) {
	src := strings.NewReplacer("$strings", "$__custosCommonPrefixPosition", "$prefix", "$__custosCommonPrefix1Prefix", "$string", "$__custosCommonPrefix2Value").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosCommonPrefix3Prefix = ") {
		t.Fatal(got)
	}
	name := "$__custosCommonPrefix" + strings.Repeat("_", 1<<17) + "Prefix"
	src = strings.ReplaceAll(original, "$prefix", name)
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
	for _, declaration := range []string{`function strpos($a,$b){return 0;}`, `function substr($a,$b,$c){return $a;}`} {
		src := `<?php namespace Custom; ` + declaration + strings.TrimPrefix(original, "<?php ")
		if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := `<?php namespace Custom; use function strpos as position; use function substr as piece; ` + strings.NewReplacer("strpos(", "position(", "substr(", "piece(").Replace(strings.TrimPrefix(original, "<?php "))
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("alias.php", []byte(src), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
}
