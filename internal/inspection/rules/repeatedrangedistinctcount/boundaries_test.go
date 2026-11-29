package repeatedrangedistinctcount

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
		{`array_unique(array_slice($values,$query[0],$query[1]))`, `array_slice($values,$query[0],$query[1])`},
		{`array_unique(array_slice($values,$query[0],$query[1]))`, `array_unique(array_slice($values,$query[0],$query[1]),SORT_NUMERIC)`},

		{`function distinctRanges`, `function &distinctRanges`},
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
		{`$result[]=count`, `echo count`},
		{`$result[]=count`, `$result=count`},
		{`$result[]=count`, `$result[0]=count`},
		{`$result[]=count`, `$other[]=count`},
		{`count(array_unique(array_slice($values,$query[0],$query[1])))`, `0`},
		{`count(array_unique(array_slice($values,$query[0],$query[1])))`, `other($values)`},
		{`count(array_unique(array_slice($values,$query[0],$query[1])))`, `count($values)`},
		{`count(array_unique(array_slice($values,$query[0],$query[1])))`, `count(...$values)`},
		{`count(array_unique(array_slice($values,$query[0],$query[1])))`, `count(...)`},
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
		{`$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));`, `$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));echo 1;`},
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
	for _, src := range []string{strings.ReplaceAll(original, "$queries", "$values"), `<?php function distinctRanges(array $values,array $queries);`, strings.Replace(original, "$query[0]", "$query{0}", 1), strings.Replace(original, "$result[]", "$result{}", 1)} {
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
	src := strings.Replace(original, "{$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));}", "$result[]=count(array_unique(array_slice($values,$query[0],$query[1])));", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("bare.php", []byte(src), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(got)
	}
	src = strings.Replace(original, "<?php ", "<?php declare(strict_types=1);", 1)
	f := syntax.Parse("strict.php", []byte(src), syntax.Options{})
	got = engine(t, phpversion.PHP80).Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 || fileHasTicks(f) {
		t.Fatal(got)
	}
	f.Memo(ticksMemo{}, func() any { return true })
	if fileHasTicks(f) {
		t.Fatal("memo replaced")
	}
}

func TestBoundedNames(t *testing.T) {
	src := strings.NewReplacer("$result", "$__custosRangeDistinctResult", "$values", "$__custosRangeDistinct1Value", "$queries", "$__custosRangeDistinct2Query", "$query", "$__custosRangeDistinct3Offset").Replace(original)
	got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("collisions.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosRangeDistinct4Result") {
		t.Fatal(got)
	}
	name := "$__custosRangeDistinct" + strings.Repeat("_", 1<<17) + "Result"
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

func TestShadowedBuiltin(t *testing.T) {
	src := `<?php namespace Custom; function count($a){return 0;} ` + strings.TrimPrefix(original, "<?php ")
	if got := engine(t, phpversion.PHP80).Analyze(syntax.Parse("shadow.php", []byte(src), syntax.Options{})); len(got) > 0 {
		t.Fatal(got)
	}
}
