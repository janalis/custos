package quadratichistogramrectangle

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
function histogramArea(array $heights) {
    $size = count($heights);
    $best = 0;
    for ($i = 0; $i < $size; $i++) {
        $minimum = PHP_INT_MAX;
        for ($j = $i; $j < $size; $j++) {
            if ($heights[$j] < $minimum) {
                $minimum = $heights[$j];
            }
            $area = $minimum * ($j - $i + 1);
            if ($area > $best) {
                $best = $area;
            }
        }
    }
    return $best;
}
`

func TestAlgorithm(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(sample), strings.Replace(sample, "function histogramArea", "class Example{function histogramArea", 1) + "}", strings.Replace(sample, "function histogramArea", "$run=function", 1) + ";"} {
		e := ruletest.Engine(t, New(), phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("lis.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{`$area = $minimum * ($j - $i + 1);`, `$area = $minimum * ($j - $i + 1);echo 1;`},
		{`function histogramArea`, `function &histogramArea`},
		{`function histogramArea`, `class Example{function &histogramArea`},
		{`function histogramArea`, `$run=function &`},
		{`array $heights`, `array &$heights`},
		{`array $heights`, `array ...$heights`},
		{`array $heights`, `array $heights=[]`},
		{`array $heights`, `$heights`},
		{`array $heights`, `string $heights`},
		{`$size = count($heights);`, `echo 1;`},
		{`$size = count($heights);`, `$size += count($heights);`},
		{`$size = count($heights);`, `$size[0] = count($heights);`},
		{`count($heights)`, `wrong($heights)`},
		{`count($heights)`, `count(value:$heights)`},
		{`count($heights)`, `count(...$heights)`},
		{`count($heights)`, `count($heights,1)`},
		{`$i = 0; $i < $size; $i++`, `$i = 0, $x=1; $i < $size; $i++`},
		{`$i = 0; $i < $size; $i++`, `$i += 0; $i < $size; $i++`},
		{`$i = 0; $i < $size; $i++`, `$i = 1; $i < $size; $i++`},
		{`$i = 0; $i < $size; $i++`, `$i = 0; $i <= $size; $i++`},
		{`$i = 0; $i < $size; $i++`, `$i = 0; $i < $size; $i--`},
		{`for ($i = 0; $i < $size; $i++)`, `while(false)`},
		{`$heights`, `$_GET`},
		{`$best = 0;`, `echo 1;`},
		{`$best = 0;`, `$best = 1;`},
		{`$minimum = PHP_INT_MAX;`, `echo 1;`},
		{`$minimum = PHP_INT_MAX;`, `$minimum = 0;`},
		{`$minimum = PHP_INT_MAX;`, `$minimum = PHP_INT_MAX;echo 1;`},
		{`for ($j = $i; $j < $size; $j++)`, `while(false)`},
		{`$j = $i; $j < $size; $j++`, `$j = 0; $j < $size; $j++`},
		{`$minimum = $heights[$j];`, `$minimum = $heights[$j];echo 1;`},
		{`if ($heights[$j] < $minimum)`, `while(false)`},
		{`$heights[$j] < $minimum`, `$heights[$j] <= $minimum`},
		{`$minimum = $heights[$j];`, `echo 1;`},
		{`$area = $minimum * ($j - $i + 1);`, `echo 1;`},
		{`$minimum * ($j - $i + 1)`, `$minimum + ($j - $i + 1)`},
		{`$j - $i + 1`, `$j - $i + 2`},
		{`if ($area > $best)`, `while(false)`},
		{`$area > $best`, `$area >= $best`},
		{`$best = $area;`, `echo 1;`},
		{`$best = $area;`, `$best = $minimum;`},
		{`return $best;`, `echo $best;`},
		{`return $best;`, `return $size;`},
		{`$minimum`, `$best`},
		{`$best = 0;`, `/*keep*/$best = 0;`},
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
	for _, capture := range []string{"&$best", "&$external", "$best", "$i", "$minimum"} {
		src := strings.Replace(sample, "function histogramArea(array $heights)", "$run=function(array $heights)use("+capture+")", 1) + ";"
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

func BenchmarkHistogram(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	file := syntax.ParseBest("lis.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestBareBest(t *testing.T) {
	src := strings.Replace(sample, `if ($area > $best) {
                $best = $area;
            }`, `if ($area > $best) $best = $area;`, 1)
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
