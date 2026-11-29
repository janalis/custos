package quadratictrappedrainwater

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
function trappedWater(array $heights) {
    $size = count($heights);
    $water = 0;
    for ($i = 0; $i < $size; $i++) {
        $left = 0;
        for ($j = 0; $j <= $i; $j++) {
            if ($heights[$j] > $left) {
                $left = $heights[$j];
            }
        }
        $right = 0;
        for ($j = $i; $j < $size; $j++) {
            if ($heights[$j] > $right) {
                $right = $heights[$j];
            }
        }
        $water += min($left, $right) - $heights[$i];
    }
    return $water;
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
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(sample), strings.Replace(sample, "function trappedWater", "class Example{function trappedWater", 1) + "}", strings.Replace(sample, "function trappedWater", "$run=function", 1) + ";"} {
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
		{`function trappedWater`, `function &trappedWater`},
		{`function trappedWater`, `class Example{function &trappedWater`},
		{`function trappedWater`, `$run=function &`},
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
		{`$water = 0;`, `echo 1;`},
		{`$water = 0;`, `$water = 1;`},
		{`$left = 0;`, `echo 1;`},
		{`$left = 0;`, `$left = 1;`},
		{`$left = 0;`, `$left = 0;echo 1;`},
		{`for ($j = 0; $j <= $i; $j++)`, `while(false)`},
		{`$j = 0; $j <= $i; $j++`, `$j = 1; $j <= $i; $j++`},
		{`if ($heights[$j] > $left)`, `while(false)`},
		{`$heights[$j] > $left`, `$heights[$j] >= $left`},
		{`$left = $heights[$j];`, `echo 1;`},
		{`$left = $heights[$j];`, `$left = $size;`},
		{`for ($j = $i; $j < $size; $j++)`, `while(false)`},
		{`$j = $i; $j < $size; $j++`, `$j = 0; $j < $size; $j++`},
		{`$water += min($left, $right) - $heights[$i];`, `return 1;`},
		{`$water += min($left, $right) - $heights[$i];`, `echo 1;`},
		{`$water += min($left, $right) - $heights[$i];`, `$water -= min($left, $right) - $heights[$i];`},
		{`min($left, $right) - $heights[$i]`, `min($left, $right) + $heights[$i]`},
		{`min($left, $right)`, `max($left, $right)`},
		{`return $water;`, `echo $water;`},
		{`return $water;`, `return $size;`},
		{`$left`, `$water`},
		{`$water = 0;`, `/*keep*/$water = 0;`},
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
	for _, capture := range []string{"&$water", "&$external", "$water", "$i", "$left"} {
		src := strings.Replace(sample, "function trappedWater(array $heights)", "$run=function(array $heights)use("+capture+")", 1) + ";"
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
	name := fmt.Sprintf("$__custosRainWater%d_0Ok", offset)
	src := strings.ReplaceAll(sample, "$water", name)
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("name.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, fmt.Sprintf("$__custosRainWater%d_1Ok", offset)) {
		t.Fatal(got)
	}
}

func BenchmarkRainWater(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	file := syntax.ParseBest("lis.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestBareBest(t *testing.T) {
	src := strings.Replace(sample, `if ($heights[$j] > $left) {
                $left = $heights[$j];
            }`, `if ($heights[$j] > $left) $left = $heights[$j];`, 1)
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

func TestSeparateIndices(t *testing.T) {
	source := strings.Replace(sample, "for ($j = $i; $j < $size; $j++) {\n            if ($heights[$j] > $right) {\n                $right = $heights[$j];", "for ($k = $i; $k < $size; $k++) {\n            if ($heights[$k] > $right) {\n                $right = $heights[$k];", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("indices.php", []byte(source), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}
