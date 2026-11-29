package repeatedintervalcontainmentcount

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
		{`function intervals`, `function &intervals`},
		{`array $values`, `array &$values`},
		{`array $values`, `$values`},
		{`array $values`, `array $values=[]`},
		{`array $queries`, `...$queries`},
		{`array $queries`, `array &$queries`},
		{`array $queries`, `$queries`},
		{`$values`, `$_GET`},
		{`$queries`, `$this`},
		{`$result=[];`, `echo 1;`},
		{`$result=[];`, `$result=&$values;`},
		{`$result=[];`, `$result+=[];`},
		{`$result=[];`, `$result[0]=[];`},
		{`$result=[];`, `$result=[1];`},
		{`$result=[];`, `$values=[];`},
		{`$result=[];`, `$queries=[];`},
		{`$result=[];`, `$_POST=[];`},
		{`foreach($queries as $query)`, `while(true)`},
		{`foreach($queries as $query)`, `foreach($queries as &$query)`},
		{`foreach($queries as $query)`, `foreach($queries as $key=>$query)`},
		{`foreach($queries as $query)`, `foreach($values as $query)`},
		{`foreach($queries as $query)`, `foreach($queries as $values)`},
		{`foreach($queries as $query)`, `foreach($queries as $queries)`},
		{`foreach($queries as $query)`, `foreach($queries as $result)`},
		{`foreach($queries as $query)`, `foreach($queries as $_GET)`},
		{`$count=0;`, `echo 1;`},
		{`$count=0;`, `$count=1;`},
		{`$count=0;`, `$count='0';`},
		{`$count=0;`, `$query=0;`},
		{`$count=0;`, `$values=0;`},
		{`$count=0;`, `$queries=0;`},
		{`$count=0;`, `$result=0;`},
		{`$count=0;`, `$_GET=0;`},
		{`foreach($values as $value)`, `while(true)`},
		{`foreach($values as $value)`, `foreach($values as &$value)`},
		{`foreach($values as $value)`, `foreach($values as $key=>$value)`},
		{`foreach($values as $value)`, `foreach($other as $value)`},
		{`foreach($values as $value)`, `foreach($values as $values)`},
		{`foreach($values as $value)`, `foreach($values as $queries)`},
		{`foreach($values as $value)`, `foreach($values as $result)`},
		{`foreach($values as $value)`, `foreach($values as $query)`},
		{`foreach($values as $value)`, `foreach($values as $count)`},
		{`foreach($values as $value)`, `foreach($values as $_POST)`},
		{`if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}`, `echo 1;`},
		{`if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}`, `if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}else{echo 1;}`},
		{`$value[0]>=$query[0]&&$value[1]<=$query[1]`, `true`},
		{`$value[0]>=$query[0]&&$value[1]<=$query[1]`, `$value[0]>=$query[0]||$value[1]<=$query[1]`},
		{`$value[0]>=$query[0]&&$value[1]<=$query[1]`, `true&&$value[1]<=$query[1]`},
		{`$value[0]>=$query[0]&&$value[1]<=$query[1]`, `$value[0]>=$query[0]&&true`},
		{`$value[0]>=$query[0]`, `$value[0]>$query[0]`},
		{`$value[0]>=$query[0]`, `$other[0]>=$query[0]`},
		{`$value[0]>=$query[0]`, `$value[0]>=0`},
		{`$value[0]>=$query[0]`, `$value[0]>=$query[1]`},
		{`$value[0]>=$query[0]`, `$value[0]>=$other[0]`},
		{`$value[0]>=$query[0]`, `$value[0]>=$query['0']`},
		{`$value[1]<=$query[1]`, `$value[1]<$query[1]`},
		{`$value[1]<=$query[1]`, `$other[1]<=$query[1]`},
		{`$value[1]<=$query[1]`, `$value[1]<=$query[0]`},
		{`$count++;`, `echo 1;`},
		{`$count++;`, `$count--;`},
		{`$count++;`, `$count+=1;`},
		{`$count++;`, `$other++;`},
		{`$result[]=$count;`, `echo 1;`},
		{`$result[]=$count;`, `$result=$count;`},
		{`$result[]=$count;`, `$result[0]=$count;`},
		{`$result[]=$count;`, `$other[]=$count;`},
		{`$result[]=$count;`, `$result[]=$other;`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`$count=0;`, `$count=0;echo 1;`},
		{`$count++;`, `$count++;echo 1;`},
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
	for _, src := range []string{strings.ReplaceAll(original, "$queries", "$values"), `<?php function intervals(array $values,array $queries);`, strings.Replace(original, "$query[0]", "$query{0}", 1), strings.Replace(original, "$result[]", "$result{}", 1)} {
		if got := e.Analyze(syntax.Parse("unsupported.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
}

func TestFixBoundaries(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$result=[];", "/* keep */$result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1), original + "echo __LINE__;"} {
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
	src = strings.Replace(original, `foreach($values as $value){if($value[0]>=$query[0]&&$value[1]<=$query[1]){$count++;}}`, `foreach($values as $value)if($value[0]>=$query[0]&&$value[1]<=$query[1])$count++;`, 1)
	got = engine(t, phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
}

func TestBoundedNames(t *testing.T) {
	src := strings.NewReplacer("$values", "$__custosContainmentRows", "$queries", "$__custosContainment1Query", "$result", "$__custosContainment2Result", "$query", "$__custosContainment3Row", "$count", "$__custosContainment4Count", "$value", "$__custosContainment5Key").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosContainment6Rows = array()") {
		t.Fatal(got)
	}
	name := "$__custosContainment" + strings.Repeat("_", 1<<17) + "Result"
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
