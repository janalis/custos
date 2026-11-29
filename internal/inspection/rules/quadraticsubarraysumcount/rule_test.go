package quadraticsubarraysumcount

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
function countSums(array $values, int $target) {
    $size = count($values);
    $answer = 0;
    for ($i = 0; $i < $size; $i++) {
        $sum = 0;
        for ($j = $i; $j < $size; $j++) {
            $sum += $values[$j];
            if ($sum === $target) {
                $answer++;
            }
        }
    }
    return $answer;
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
	for _, source := range []string{sample, strings.NewReplacer("count(", "\\count(", "array_fill(", "\\array_fill(").Replace(sample), strings.Replace(sample, "function countSums", "class Example{function countSums", 1) + "}", strings.Replace(sample, "function countSums", "$run=function", 1) + ";"} {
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
		{"function countSums", "function &countSums"},
		{"function countSums", "class Example{function &countSums"},
		{"function countSums", "$run=function &"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"array $values", "string $values"},
		{"int $target", "int &$target"},
		{"int $target", "int ...$target"},
		{"int $target", "int $target=0"},
		{"int $target", "$target"},
		{"int $target", "string $target"},
		{"$size = count($values);", "echo 1;"},
		{"$size = count($values);", "$size += count($values);"},
		{"$size = count($values);", "$size[0] = count($values);"},
		{"count($values)", "sizeof($values)"},
		{"count($values)", "count(value:$values)"},
		{"count($values)", "count(...$values)"},
		{"count($values)", "count($values,1)"},
		{"$answer = 0;", "echo 1;"},
		{"$answer = 0;", "$answer = 1;"},
		{"for ($i = 0; $i < $size; $i++)", "while(false)"},
		{"$i = 0; $i < $size; $i++", "$i = 0, $x=1; $i < $size; $i++"},
		{"$i = 0; $i < $size; $i++", "$i += 0; $i < $size; $i++"},
		{"$i = 0; $i < $size; $i++", "$i = 1; $i < $size; $i++"},
		{"$i = 0; $i < $size; $i++", "$i = 0; $i <= $size; $i++"},
		{"$i = 0; $i < $size; $i++", "$i = 0; $i < $size; $i--"},
		{"$sum = 0;", "echo 1;"},
		{"$sum = 0;", "$sum = 1;"},
		{"$sum = 0;", "$sum = 0;echo 1;"},
		{"for ($j = $i; $j < $size; $j++)", "while(false)"},
		{"$j = $i; $j < $size; $j++", "$j = 0; $j < $size; $j++"},
		{"$sum += $values[$j];", "echo 1;echo 2;"},
		{"$sum += $values[$j];", "return 1;"},
		{"$sum += $values[$j];", "echo 1;"},
		{"$sum += $values[$j];", "$sum -= $values[$j];"},
		{"if ($sum === $target)", "while(false)"},
		{"$sum === $target", "$sum == $target"},
		{"$answer++;", "return 1;"},
		{"$answer++;", "$answer = 1;"},
		{"$answer++;", "$answer--;"},
		{"$answer++;", "$answer++;echo 1;"},
		{"return $answer;", "echo $answer;"},
		{"return $answer;", "return $size;"},
		{"$answer", "$size"},
		{"$target", "$sum"},
		{"$values", "$_GET"},
		{"$answer = 0;", "/* keep */$answer = 0;"},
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
	for _, capture := range []string{"&$answer", "&$external", "$answer", "$i", "$sum"} {
		src := strings.Replace(sample, "function countSums(array $values, int $target)", "$run=function(array $values, int $target)use("+capture+")", 1) + ";"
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
	name := fmt.Sprintf("$__custosSumCount%d_0Ok", offset)
	src := strings.ReplaceAll(sample, "$answer", name)
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("name.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, fmt.Sprintf("$__custosSumCount%d_1Ok", offset)) {
		t.Fatal(got)
	}
}

func BenchmarkSumCount(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	file := syntax.ParseBest("lis.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(file)
	}
}

func TestBareIncrement(t *testing.T) {
	src := strings.Replace(sample, "if ($sum === $target) {\n                $answer++;\n            }", "if ($sum === $target) $answer++;", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bare.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}
