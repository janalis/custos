package shrinkingcommonprefixscan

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

func TestBareBodies(t *testing.T) {
	src := `<?php function common_prefix(array $strings){$prefix=$strings[0];foreach($strings as $string)while(strpos($string,$prefix)!==0)$prefix=substr($prefix,0,-1);return $prefix;}`
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestBuiltinResolution(t *testing.T) {
	for _, declaration := range []string{`function strpos($a,$b){return 0;}`, `function substr($a,$b,$c){return $a;}`} {
		src := `<?php namespace Custom; ` + declaration + strings.TrimPrefix(original, "<?php ")
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(got)
		}
	}
	src := `<?php namespace Custom; use function strpos as position; use function substr as piece; ` + strings.NewReplacer("strpos(", "position(", "substr(", "piece(").Replace(strings.TrimPrefix(original, "<?php "))
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("alias.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}
