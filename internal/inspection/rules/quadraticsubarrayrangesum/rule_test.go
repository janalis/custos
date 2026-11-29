package quadraticsubarrayrangesum

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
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

func engine(t testing.TB, version phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: version, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAlgorithm(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(sample), strings.Replace(sample, "function rangeSum", "class Example{function rangeSum", 1) + "}", strings.Replace(sample, "function rangeSum", "$run=function", 1) + ";"} {
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("lis.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatalf("%s: %+v", source, got)
		}
		out := fixing.FixSource(e, "lis.php", []byte(source), fixing.Options{AllowRisky: true})
		if out.Applied != 1 {
			t.Fatalf("%+v", out)
		}
		parsed := syntax.ParseBest("lis.php", out.Source, syntax.Options{})
		if len(parsed.Errors) != 0 {
			t.Fatal(parsed.Errors)
		}
		if len(e.Analyze(parsed)) != 0 {
			t.Fatal("remaining opportunity")
		}
		if safe := fixing.FixSource(e, "lis.php", []byte(source), fixing.Options{}); safe.Applied != 0 {
			t.Fatal("risky rewrite selected by default")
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
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatalf("%s: %+v", src, got)
		}
	}
	for _, prefix := range []string{`declare(ticks=1);`, `namespace Shadow;function count($value){return 1;}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("barrier.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("line.php", []byte(sample+`function observe(){return __LINE__;}`), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$total", "&$external", "$total", "$start", "$minimum"} {
		src := strings.Replace(sample, "function rangeSum(array $values)", "$run=function(array $values)use("+capture+")", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(capture, got)
		}
	}
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	if node, fixes := inspect(&analysis.Context{PHP: phpversion.PHP80}, &syntax.File{}); node != nil || len(fixes) != 0 {
		t.Fatal("noncallable accepted")
	}
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("empty.php", []byte("<?php function emptyBody(){}"), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestFreshName(t *testing.T) {
	file := syntax.ParseBest("name.php", []byte(sample), syntax.Options{})
	offset := file.Stmts[0].(*syntax.Function).Body.Span().Start
	name := fmt.Sprintf("$__custosRangeSum%d_0Ok", offset)
	src := strings.ReplaceAll(sample, "$total", name)
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("name.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, fmt.Sprintf("$__custosRangeSum%d_1Ok", offset)) {
		t.Fatal(got)
	}
}

func BenchmarkRangeSum(b *testing.B) {
	e := engine(b, phpversion.PHP80)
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
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestOnlyMultiple(t *testing.T) {
	f := syntax.ParseBest("only.php", []byte("<?php {echo 1;echo 2;}"), syntax.Options{})
	if only(f.Stmts[0]) != nil {
		t.Fatal("multiple statements accepted")
	}
}
