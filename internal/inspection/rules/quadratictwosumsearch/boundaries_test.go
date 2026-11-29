package quadratictwosumsearch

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

func TestFixBoundaries(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$n=count", "/* keep */$n=count", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1)} {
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
	src = `<?php function has_pair(array $values,int $target){$n=count($values);for($i=0;$i<$n;$i++)for($j=$i+1;$j<$n;$j++)if($values[$i]+$values[$j]===$target)return true;return false;}`
	got = engine(t, phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
}

func TestBoundedNames(t *testing.T) {
	src := strings.NewReplacer("$values", "$__custosTwoSumSeen", "$target", "$__custosTwoSum1Complement", "$n", "$__custosTwoSum2Position", "$i", "$__custosTwoSum3Key", "$j", "$__custosTwoSum4Value").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosTwoSum5Seen = array();") {
		t.Fatal(got)
	}
	name := "$__custosTwoSum" + strings.Repeat("_", 1<<17) + "Seen"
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

func TestBuiltinResolution(t *testing.T) {
	src := `<?php namespace Custom; function count($a){return 0;} ` + strings.TrimPrefix(original, "<?php ")
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
	src = `<?php namespace Custom; use function count as size; ` + strings.Replace(strings.TrimPrefix(original, "<?php "), "count($values)", "size($values)", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("alias.php", []byte(src), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
}
