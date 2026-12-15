package quadraticstockprofit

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
function stockProfit(array $prices) {
    $size = count($prices);
    $best = 0;
    for ($buy = 0; $buy < $size; $buy++) {
        for ($sell = $buy + 1; $sell < $size; $sell++) {
            $profit = $prices[$sell] - $prices[$buy];
            if ($profit > $best) {
                $best = $profit;
            }
        }
    }
    return $best;
}
`

func TestAlgorithm(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(sample), strings.Replace(sample, "function stockProfit", "class Example{function stockProfit", 1) + "}", strings.Replace(sample, "function stockProfit", "$run=function", 1) + ";"} {
		e := ruletest.Engine(t, New(), phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("lis.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{`function stockProfit`, `function &stockProfit`},
		{`function stockProfit`, `class Example{function &stockProfit`},
		{`function stockProfit`, `$run=function &`},
		{`array $prices`, `array &$prices`},
		{`array $prices`, `array ...$prices`},
		{`array $prices`, `array $prices=[]`},
		{`array $prices`, `$prices`},
		{`array $prices`, `string $prices`},
		{`$size = count($prices);`, `echo 1;`},
		{`$size = count($prices);`, `$size += count($prices);`},
		{`$size = count($prices);`, `$size[0] = count($prices);`},
		{`count($prices)`, `wrong($prices)`},
		{`count($prices)`, `count(value:$prices)`},
		{`count($prices)`, `count(...$prices)`},
		{`count($prices)`, `count($prices,1)`},
		{`$best = 0;`, `echo 1;`},
		{`$best = 0;`, `$best = 1;`},
		{`for ($buy = 0; $buy < $size; $buy++)`, `while(false)`},
		{`$buy = 0; $buy < $size; $buy++`, `$buy += 0; $buy < $size; $buy++`},
		{`$buy = 0; $buy < $size; $buy++`, `$buy = 1; $buy < $size; $buy++`},
		{`$buy = 0; $buy < $size; $buy++`, `$buy = 0, $x=1; $buy < $size; $buy++`},
		{`$buy = 0; $buy < $size; $buy++`, `$buy = 0; $buy <= $size; $buy++`},
		{`$buy = 0; $buy < $size; $buy++`, `$buy = 0; $buy < $size; $buy--`},
		{`for ($sell = $buy + 1; $sell < $size; $sell++)`, `while(false)`},
		{`$sell = $buy + 1; $sell < $size; $sell++`, `$sell = 0; $sell < $size; $sell++`},
		{`$prices`, `$_GET`},
		{`$best = 0;`, `/*keep*/$best = 0;`},
		{`return $best;`, `echo 1;`},
		{`return $best;`, `return $size;`},
		{`$best`, `$size`},
		{`$profit = $prices[$sell] - $prices[$buy];`, `echo 1;`},
		{`$profit = $prices[$sell] - $prices[$buy];`, `$profit = $prices[$sell] - $prices[$buy];echo 1;`},
		{`$prices[$sell] - $prices[$buy]`, `$prices[$sell] + $prices[$buy]`},
		{`if ($profit > $best)`, `while(false)`},
		{`$profit > $best`, `$profit >= $best`},
		{`$best = $profit;`, `echo 1;`},
		{`$best = $profit;`, `$best = $size;`},
		{`$best = $profit;`, `$best = $profit;echo 1;`},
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
	for _, capture := range []string{"&$best", "&$external", "$best", "$buy", "$profit"} {
		src := strings.Replace(sample, "function stockProfit(array $prices)", "$run=function(array $prices)use("+capture+")", 1) + ";"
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

func BenchmarkStock(b *testing.B) {
	e := ruletest.Engine(b, New(), phpversion.PHP80)
	file := syntax.ParseBest("lis.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestBare(t *testing.T) {
	src := strings.Replace(sample, `if ($profit > $best) {
                $best = $profit;
            }`, `if ($profit > $best) $best = $profit;`, 1)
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
