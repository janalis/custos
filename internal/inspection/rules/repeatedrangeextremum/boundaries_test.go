package repeatedrangeextremum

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
		{`function extrema`, `function &extrema`},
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
		{`$result[]=min`, `echo min`},
		{`$result[]=min`, `$result=min`},
		{`$result[]=min`, `$result[0]=min`},
		{`$result[]=min`, `$other[]=min`},
		{`min(array_slice($values,$query[0],$query[1]))`, `0`},
		{`min(array_slice($values,$query[0],$query[1]))`, `other($values)`},
		{`min(array_slice($values,$query[0],$query[1]))`, `min($values,$values)`},
		{`min(array_slice($values,$query[0],$query[1]))`, `min($values)`},
		{`min(array_slice($values,$query[0],$query[1]))`, `min(...$values)`},
		{`min(array_slice($values,$query[0],$query[1]))`, `min(...)`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($other,$query[0],$query[1])`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice($values,$query[0],$query[1],true)`},
		{`array_slice($values,$query[0],$query[1])`, `array_slice(array:$values,offset:$query[0],length:$query[1])`},
		{`$query[0]`, `$query[1]`},
		{`$query[0]`, `$query['0']`},
		{`$query[0]`, `$other[0]`},
		{`$query[0]`, `0`},
		{`$query[1]`, `$query[0]`},
		{`return $result;`, `echo $result;`},
		{`return $result;`, `return $values;`},
		{`$result=[];`, `$result=[];echo 1;`},
		{`$result[]=min(array_slice($values,$query[0],$query[1]));`, `$result[]=min(array_slice($values,$query[0],$query[1]));echo 1;`},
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
	for _, src := range []string{strings.ReplaceAll(original, "$queries", "$values"), `<?php function extrema(array $values,array $queries);`, strings.Replace(original, "$query[0]", "$query{0}", 1), strings.Replace(original, "$result[]", "$result{}", 1)} {
		if got := e.Analyze(syntax.Parse("unsupported.php", []byte(src), syntax.Options{Permissive: true})); len(got) > 0 {
			t.Fatal(got)
		}
	}
}

func TestReportedVariants(t *testing.T) {
	for _, src := range []string{strings.Replace(original, "$result=[];", "/* keep */$result=[];", 1), strings.Replace(original, "<?php ", "<?php declare(ticks=1);", 1), strings.Replace(original, "{$result[]=min(array_slice($values,$query[0],$query[1]));}", "$result[]=min(array_slice($values,$query[0],$query[1]));", 1), strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1)} {
		reports(t, phpversion.PHP80, src)
	}
	reports(t, phpversion.PHP74, original)
}

func TestHostileNames(t *testing.T) {
	name := "$__custosRangeExtremum" + strings.Repeat("_", 1<<17) + "Result"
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

func TestShadowedBuiltin(t *testing.T) {
	src := `<?php namespace Custom; function min($a){return 0;} ` + strings.TrimPrefix(original, "<?php ")
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
