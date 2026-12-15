package quadratictwosumsearch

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
		{`function has_pair`, `function &has_pair`},
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`array $values`, `array $values=[]`},
		{`int $target`, `int &$target`},
		{`int $target`, `...$target`},
		{`int $target`, `int $target=0`},
		{`int $target`, `$target`},
		{`$values`, `$_GET`},
		{`$target`, `$this`},
		{`$n=count($values);`, `echo count($values);`},
		{`$n=count($values);`, `$n+=count($values);`},
		{`$n=count($values);`, `$n=&$values;`},
		{`$n=count($values);`, `$values=count($values);`},
		{`$n=count($values);`, `$target=count($values);`},
		{`$n=count($values);`, `$_POST=count($values);`},
		{`$n=count($values);`, `$n[0]=count($values);`},
		{`count($values)`, `1`},
		{`count($values)`, `other($values)`},
		{`count($values)`, `count()`},
		{`count($values)`, `count(value:$values)`},
		{`count($values)`, `count(...$values)`},
		{`count($values)`, `count(...)`},
		{`count($values)`, `count($other)`},
		{`for($i=0;$i<$n;$i++)`, `while(true)`},
		{`for($i=0;`, `for($i=0,$k=0;`},
		{`for($i=0;`, `for(++$i;`},
		{`for($i=0;`, `for($i=1;`},
		{`for($i=0;`, `for($values=0;`},
		{`for($i=0;`, `for($target=0;`},
		{`for($i=0;`, `for($n=0;`},
		{`for($i=0;`, `for($_GET=0;`},
		{`$i<$n`, `$i<=$n`},
		{`$i<$n`, `true`},
		{`$i<$n`, `$i<$other`},
		{`$i++`, `$i--`},
		{`$i++`, `$i+=1`},
		{`;$i++)`, `;)`},
		{`for($j=$i+1;$j<$n;$j++)`, `while(true)`},
		{`for($j=$i+1;`, `for($j=$i+1,$k=0;`},
		{`for($j=$i+1;`, `for(++$j;`},
		{`for($j=$i+1;`, `for($i=$i+1;`},
		{`for($j=$i+1;`, `for($values=$i+1;`},
		{`for($j=$i+1;`, `for($target=$i+1;`},
		{`for($j=$i+1;`, `for($n=$i+1;`},
		{`for($j=$i+1;`, `for($_POST=$i+1;`},
		{`for($j=$i+1;`, `for($j=$i;`},
		{`for($j=$i+1;`, `for($j=$i-1;`},
		{`for($j=$i+1;`, `for($j=$k+1;`},
		{`for($j=$i+1;`, `for($j=$i+2;`},
		{`$j<$n`, `$j<=$n`},
		{`if($values[$i]+$values[$j]===$target){return true;}`, `echo 1;`},
		{`if($values[$i]+$values[$j]===$target){return true;}`, `if($values[$i]+$values[$j]===$target){return true;}else{return false;}`},
		{`$values[$i]+$values[$j]===$target`, `true`},
		{`===$target`, `==$target`},
		{`===$target`, `===$other`},
		{`$values[$i]+$values[$j]`, `$values[$i]`},
		{`$values[$i]+$values[$j]`, `$values[$i]-$values[$j]`},
		{`$values[$i]+$values[$j]`, `$other[$i]+$values[$j]`},
		{`$values[$i]+$values[$j]`, `$values[$i]+$values[$i]`},
		{`return true;`, `echo 1;`},
		{`return true;`, `return false;`},
		{`return true;`, `return 1;`},
		{`return false;`, `echo 1;`},
		{`return false;`, `return true;`},
		{`return false;`, `return 0;`},
		{`$n=count($values);`, `$n=count($values);echo 1;`},
		{`for($j=$i+1;$j<$n;$j++){if`, `echo 1;for($j=$i+1;$j<$n;$j++){if`},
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
	for _, src := range []string{`<?php function has_pair(array $values,int $target);`, strings.ReplaceAll(original, "$target", "$values"), strings.Replace(original, "$values[$i]", "$values{$i}", 1)} {
		if got := e.Analyze(syntax.Parse("unsupported.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
}

func TestBareBodies(t *testing.T) {
	src := `<?php function has_pair(array $values,int $target){$n=count($values);for($i=0;$i<$n;$i++)for($j=$i+1;$j<$n;$j++)if($values[$i]+$values[$j]===$target)return true;return false;}`
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestBuiltinResolution(t *testing.T) {
	src := `<?php namespace Custom; function count($a){return 0;} ` + strings.TrimPrefix(original, "<?php ")
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
	src = `<?php namespace Custom; use function count as size; ` + strings.Replace(strings.TrimPrefix(original, "<?php "), "count($values)", "size($values)", 1)
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("alias.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}
