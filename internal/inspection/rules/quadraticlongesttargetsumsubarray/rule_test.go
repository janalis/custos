package quadraticlongesttargetsumsubarray

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function longestTargetSum(array $values, int $target) {
    $size = count($values);
    $best = 0;
    for ($start = 0; $start < $size; $start++) {
        $sum = 0;
        for ($end = $start; $end < $size; $end++) {
            $sum += $values[$end];
            if ($sum === $target && $end - $start + 1 > $best) {
                $best = $end - $start + 1;
            }
        }
    }
    return $best;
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
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(").Replace(sample), strings.Replace(sample, "function longestTargetSum", "class Example{function longestTargetSum", 1) + "}", strings.Replace(sample, "function longestTargetSum", "$run=function", 1) + ";"} {
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("lis.php", []byte(source), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatalf("%s: %+v", source, got)
		}
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{`$end - $start + 1 > $best`, `$end - $start + 2 > $best`},
		{"$start = 0; $start < $size; $start++", "$start += 0; $start < $size; $start++"},
		{"function longestTargetSum", "function &longestTargetSum"},
		{"function longestTargetSum", "class Example{function &longestTargetSum"},
		{"function longestTargetSum", "$run=function &"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"array $values", "string $values"},
		{"$size = count($values);", "echo 1;"},
		{"$size = count($values);", "$size += count($values);"},
		{"$size = count($values);", "$size[0] = count($values);"},
		{"count($values)", "sizeof($values)"},
		{"count($values)", "count(value:$values)"},
		{"count($values)", "count(...$values)"},
		{"count($values)", "count($values,1)"},
		{"$best = 0;", "echo 1;"},
		{"$best = 0;", "$best = 1;"},
		{"for ($start = 0; $start < $size; $start++)", "while(false)"},
		{"$start = 0; $start < $size; $start++", "$start = 0, $x=1; $start < $size; $start++"},
		{"$start = 0; $start < $size; $start++", "echo 1; $start < $size; $start++"},
		{"$start = 0; $start < $size; $start++", "$start = 1; $start < $size; $start++"},
		{"$start = 0; $start < $size; $start++", "$start = 0; $start <= $size; $start++"},
		{"$start = 0; $start < $size; $start++", "$start = 0; $start < $size; $start--"},
		{"$sum = 0;", "echo 1;"},
		{"$sum = 0;", "$sum = 1;"},
		{"$sum = 0;", "$sum = 0;echo 1;"},
		{"for ($end = $start; $end < $size; $end++)", "while(false)"},
		{"$end = $start; $end < $size; $end++", "$end = 0; $end < $size; $end++"},
		{"$sum += $values[$end];", "echo 1;echo 2;"},
		{"$sum += $values[$end];", "return 1;"},
		{"$sum += $values[$end];", "echo 1;"},
		{"$sum += $values[$end];", "$sum -= $values[$end];"},
		{"return $best;", "echo $best;"},
		{"return $best;", "return $size;"},
		{"$best", "$size"},
		{"$values", "$_GET"},
		{"$best = 0;", "/* keep */$best = 0;"},
		{`$best = $end - $start + 1;`, `echo 1;`},
		{`$best = $end - $start + 1;`, `$best = $size;`},
		{`$best = $end - $start + 1;`, `$best = $end - $start + 1;echo 1;`},
		{`int $target`, `int &$target`},
		{`int $target`, `int ...$target`},
		{`int $target`, `int $target=0`},
		{`int $target`, `$target`},
		{`int $target`, `string $target`},
		{`$sum === $target`, `$sum == $target`},
		{`$sum === $target`, `$sum === 0`},
		{`$target`, `$sum`},
		{`$sum === $target && $end - $start + 1 > $best`, `true`},
		{`$sum === $target && $end - $start + 1 > $best`, `$sum === $target || $end - $start + 1 > $best`},
		{`if ($sum === $target && $end - $start + 1 > $best)`, `while(false)`},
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
	for _, capture := range []string{"&$best", "&$external", "$best", "$start", "$sum"} {
		src := strings.Replace(sample, "function longestTargetSum(array $values, int $target)", "$run=function(array $values, int $target)use("+capture+")", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(capture, got)
		}
	}
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	if node := inspect(&analysis.Context{PHP: phpversion.PHP80}, &syntax.File{}); node != nil {
		t.Fatal("noncallable accepted")
	}
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("empty.php", []byte("<?php function emptyBody(){}"), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func BenchmarkTargetLength(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	file := syntax.ParseBest("lis.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestBareBestUpdate(t *testing.T) {
	src := strings.Replace(sample, "if ($sum === $target && $end - $start + 1 > $best) {\n                $best = $end - $start + 1;\n            }", "if ($sum === $target && $end - $start + 1 > $best) $best = $end - $start + 1;", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestNestedGuardSupported(t *testing.T) {
	src := strings.Replace(sample, "if ($sum === $target && $end - $start + 1 > $best) {\n                $best = $end - $start + 1;\n            }", "if ($sum === $target) {if ($end - $start + 1 > $best) {$best = $end - $start + 1;}}", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("nested.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}
