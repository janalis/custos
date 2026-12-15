package quadraticsubarrayrangesum

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

const sample = `<?php
function rangeSum(array $values) {
    $size = count($values);
    $total = 0;
    for ($start = 0; $start < $size; $start++) {
        $minimum = PHP_INT_MAX;
        $maximum = 0;
        for ($end = $start; $end < $size; $end++) {
            if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }
            if ($values[$end] > $maximum) {
                $maximum = $values[$end];
            }
            $total += $maximum - $minimum;
        }
    }
    return $total;
}
`

func TestAlgorithm(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(sample), strings.Replace(sample, "function rangeSum", "class Example{function rangeSum", 1) + "}", strings.Replace(sample, "function rangeSum", "$run=function", 1) + ";"} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("lis.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{`$maximum = 0;`, `echo 1;`},
		{`$maximum = 0;`, `$maximum = 1;`},
		{`$values[$end] > $maximum`, `$values[$end] >= $maximum`},
		{`$total += $maximum - $minimum;`, `$total += $maximum + $minimum;`},
		{`function rangeSum`, `function &rangeSum`},
		{`function rangeSum`, `class Example{function &rangeSum`},
		{`function rangeSum`, `$run=function &`},
		{`array $values`, `array &$values`},
		{`array $values`, `array ...$values`},
		{`array $values`, `array $values=[]`},
		{`array $values`, `$values`},
		{`array $values`, `string $values`},
		{`$size = count($values);`, `echo 1;`},
		{`$size = count($values);`, `$size += count($values);`},
		{`$size = count($values);`, `$size[0] = count($values);`},
		{`count($values)`, `wrong($values)`},
		{`count($values)`, `count(value:$values)`},
		{`count($values)`, `count(...$values)`},
		{`count($values)`, `count($values,1)`},
		{`$total = 0;`, `echo 1;`},
		{`$total = 0;`, `$total = 1;`},
		{`for ($start = 0; $start < $size; $start++)`, `while(false)`},
		{`$start = 0; $start < $size; $start++`, `$start += 0; $start < $size; $start++`},
		{`$start = 0; $start < $size; $start++`, `$start = 1; $start < $size; $start++`},
		{`$start = 0; $start < $size; $start++`, `$start = 0, $x=1; $start < $size; $start++`},
		{`$start = 0; $start < $size; $start++`, `$start = 0; $start <= $size; $start++`},
		{`$start = 0; $start < $size; $start++`, `$start = 0; $start < $size; $start--`},
		{`for ($end = $start; $end < $size; $end++)`, `while(false)`},
		{`$end = $start; $end < $size; $end++`, `$end = 0; $end < $size; $end++`},
		{`$values`, `$_GET`},
		{`$total = 0;`, `/*keep*/$total = 0;`},
		{`return $total;`, `echo 1;`},
		{`return $total;`, `return $size;`},
		{`$total`, `$size`},
		{`$minimum = PHP_INT_MAX;`, `echo 1;`},
		{`$minimum = PHP_INT_MAX;`, `$minimum = 0;`},
		{`$minimum = PHP_INT_MAX;`, `$minimum = PHP_INT_MAX;echo 1;`},
		{`$minimum = $values[$end];`, `echo 1;`},
		{`$minimum = $values[$end];`, `$minimum = $size;`},
		{`if ($values[$end] < $minimum)`, `while(false)`},
		{`$values[$end] < $minimum`, `$values[$end] <= $minimum`},
		{`$total += $maximum - $minimum;`, `return 1;`},
		{`$total += $maximum - $minimum;`, `echo 1;`},
		{`$total += $maximum - $minimum;`, `$total -= $maximum - $minimum;`},
		{`$total += $maximum - $minimum;`, `$total += $maximum - $minimum;echo 1;`},
	}

	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if strings.Contains(change[1], "class Example") {
			src += "}"
		}
		if strings.Contains(change[1], "$run=") {
			src += ";"
		}
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatalf("%s: %+v", src, got)
		}
	}
	for _, prefix := range []string{`declare(ticks=1);`, `namespace Shadow;function count($value){return 1;}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("barrier.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("line.php", []byte(sample+`function observe(){return __LINE__;}`), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$total", "&$external", "$total", "$start", "$minimum"} {
		src := strings.Replace(sample, "function rangeSum(array $values)", "$run=function(array $values)use("+capture+")", 1) + ";"
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(capture, got)
		}
	}
	if got := ruletest.Engine(t, New(), phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	if node := inspect(&analysis.Context{PHP: phpversion.PHP80}, &syntax.File{}); node != nil {
		t.Fatal("noncallable accepted")
	}
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("empty.php", []byte("<?php function emptyBody(){}"), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkRangeSum(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	file := syntax.ParseBest("lis.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestBare(t *testing.T) {
	src := strings.Replace(sample, `if ($values[$end] < $minimum) {
                $minimum = $values[$end];
            }`, `if ($values[$end] < $minimum) $minimum = $values[$end];`, 1)
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestOnlyMultiple(t *testing.T) {
	f := syntax.ParseBest("only.php", []byte("<?php {echo 1;echo 2;}"), syntax.Options{})
	if astquery.SoleStatement(f.Stmts[0]) != nil {
		t.Fatal("multiple statements accepted")
	}
}
