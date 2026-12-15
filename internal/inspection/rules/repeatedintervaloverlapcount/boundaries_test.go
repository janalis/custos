package repeatedintervaloverlapcount

import (
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestRejectedShapes(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP80)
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
		{`if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}`, `echo 1;`},
		{`if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}`, `if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}else{echo 1;}`},
		{`$value[0]<=$query[1]&&$value[1]>=$query[0]`, `true`},
		{`$value[0]<=$query[1]&&$value[1]>=$query[0]`, `$value[0]<=$query[1]||$value[1]>=$query[0]`},
		{`$value[0]<=$query[1]&&$value[1]>=$query[0]`, `true&&$value[1]>=$query[0]`},
		{`$value[0]<=$query[1]&&$value[1]>=$query[0]`, `$value[0]<=$query[1]&&true`},
		{`$value[0]<=$query[1]`, `$value[0]<$query[1]`},
		{`$value[0]<=$query[1]`, `$other[0]<=$query[1]`},
		{`$value[0]<=$query[1]`, `$value[0]<=0`},
		{`$value[0]<=$query[1]`, `$value[0]<=$query[0]`},
		{`$value[0]<=$query[1]`, `$value[0]<=$other[1]`},
		{`$value[0]<=$query[1]`, `$value[0]<=$query['1']`},
		{`$value[1]>=$query[0]`, `$value[1]>$query[0]`},
		{`$value[1]>=$query[0]`, `$other[1]>=$query[0]`},
		{`$value[1]>=$query[0]`, `$value[1]>=$query[1]`},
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

func TestReportedVariants(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$result=[];", "/* keep */$result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1), original + "echo __LINE__;", strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1), strings.Replace(original, `foreach($values as $value){if($value[0]<=$query[1]&&$value[1]>=$query[0]){$count++;}}`, `foreach($values as $value)if($value[0]<=$query[1]&&$value[1]>=$query[0])$count++;`, 1)} {
		reports(t, phpversion.PHP80, src)
	}
	reports(t, phpversion.PHP74, original)
}

func TestHostileNames(t *testing.T) {
	name := "$__custosOverlap" + strings.Repeat("_", 1<<17) + "Result"
	src := strings.ReplaceAll(original, "$result", name)
	f := syntax.Parse("hostile.php", []byte(src), syntax.Options{})
	e := ruletest.Engine(t, New(), phpversion.PHP80)
	start := testbudget.CPU()
	got := e.Analyze(f)
	if len(got) != 1 {
		t.Fatal(got)
	}
	if elapsed := testbudget.CPU() - start; elapsed > testbudget.Of(2*time.Second) {
		t.Fatalf("long variable used %v CPU", elapsed)
	}
}
