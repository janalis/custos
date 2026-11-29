package repeatedintervalexistencescan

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
		{`break;}}`, `break;}echo 1;}`},
		{`$count=true;break;`, `echo 1;break;`},
		{`$count=true;break;`, `$value=true;break;`},
		{`$count=true;break;`, `$count=1;break;`},
		{`$count=true;break;`, `$count=false;break;`},
		{`$count=true;break;`, `$count=true;continue;`},
		{`$count=true;break;`, `$count=true;break 2;`},
		{`if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}`, `{$count=true;break;echo 1;}`},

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
		{`$count=false;`, `echo 1;`},
		{`$count=false;`, `$count=1;`},
		{`$count=false;`, `$count='0';`},
		{`$count=false;`, `$query=0;`},
		{`$count=false;`, `$values=0;`},
		{`$count=false;`, `$queries=0;`},
		{`$count=false;`, `$result=0;`},
		{`$count=false;`, `$_GET=0;`},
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
		{`if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}`, `echo 1;`},
		{`if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}`, `if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}else{echo 1;}`},
		{`$value>=$query[0]&&$value<=$query[1]`, `true`},
		{`$value>=$query[0]&&$value<=$query[1]`, `$value>=$query[0]||$value<=$query[1]`},
		{`$value>=$query[0]&&$value<=$query[1]`, `true&&$value<=$query[1]`},
		{`$value>=$query[0]&&$value<=$query[1]`, `$value>=$query[0]&&true`},
		{`$value>=$query[0]`, `$value>$query[0]`},
		{`$value>=$query[0]`, `$other>=$query[0]`},
		{`$value>=$query[0]`, `$value>=0`},
		{`$value>=$query[0]`, `$value>=$query[1]`},
		{`$value>=$query[0]`, `$value>=$other[0]`},
		{`$value>=$query[0]`, `$value>=$query['0']`},
		{`$value<=$query[1]`, `$value<$query[1]`},
		{`$value<=$query[1]`, `$other<=$query[1]`},
		{`$value<=$query[1]`, `$value<=$query[0]`},
		{`$count=true;break;`, `echo 1;`},
		{`$count=true;break;`, `$count--;`},
		{`$count=true;break;`, `$count+=1;`},
		{`$count=true;break;`, `$other++;`},
		{`$result[]=$count;`, `echo 1;`},
		{`$result[]=$count;`, `$result=$count;`},
		{`$result[]=$count;`, `$result[0]=$count;`},
		{`$result[]=$count;`, `$other[]=$count;`},
		{`$result[]=$count;`, `$result[]=$other;`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`$count=false;`, `$count=false;echo 1;`},
		{`$count=true;break;`, `$count=true;break;echo 1;`},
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
	if len(got) != 1 || len(got[0].Fixes) != 1 || hasObservableSource(f) {
		t.Fatal(got)
	}
	f.Memo(sourceObservabilityKey{}, func() any { return true })
	if hasObservableSource(f) {
		t.Fatal("memo replaced")
	}
	src = strings.Replace(original, `foreach($values as $value){if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}}`, `foreach($values as $value)if($value>=$query[0]&&$value<=$query[1]){$count=true;break;}`, 1)
	got = engine(t, phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
}

func TestBoundedNames(t *testing.T) {
	src := strings.NewReplacer("$values", "$__custosIntervalExistsSorted", "$queries", "$__custosIntervalExists1Query", "$result", "$__custosIntervalExists2Result", "$query", "$__custosIntervalExists3Value", "$count", "$__custosIntervalExists4Count", "$value", "$__custosIntervalExists5Key").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosIntervalExists6Sorted = \\array_values") {
		t.Fatal(got)
	}
	name := "$__custosIntervalExists" + strings.Repeat("_", 1<<17) + "Result"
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
