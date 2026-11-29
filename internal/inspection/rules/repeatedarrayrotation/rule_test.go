package repeatedarrayrotation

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
function rotateList(array $values, int $steps) {
    for ($i = 0; $i < $steps; $i++) {
        $first = array_shift($values);
        $values[] = $first;
    }
    return $values;
}
`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAlgorithm(t *testing.T) {
	New().(interface{ Semantic() }).Semantic()
	for _, src := range []string{sample, strings.Replace(sample, "array_shift(", "\\array_shift(", 1), strings.Replace(sample, "function rotateList", "class Lists{function rotateList", 1) + "}", strings.Replace(sample, "function rotateList", "$run=function", 1) + ";"} {
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("rotation.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
			t.Fatal(src, got)
		}
		out := fixing.FixSource(e, "rotation.php", []byte(src), fixing.Options{AllowRisky: true})
		if out.Applied != 1 {
			t.Fatal(out)
		}
		f := syntax.ParseBest("fixed.php", out.Source, syntax.Options{})
		if len(f.Errors) != 0 || len(e.Analyze(f)) != 0 {
			t.Fatal(f.Errors)
		}
		if safe := fixing.FixSource(e, "rotation.php", []byte(src), fixing.Options{}); safe.Applied != 0 {
			t.Fatal("risky selected")
		}
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{`$first = array_shift($values);`, `$first[0] = array_shift($values);`},
		{"function rotateList", "function &rotateList"},
		{"function rotateList", "class Lists{function &rotateList"},
		{"function rotateList", "$run=function &"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"int $steps", "int &$steps"},
		{"int $steps", "int ...$steps"},
		{"int $steps", "int $steps=0"},
		{"int $steps", "$steps"},
		{"for ($i = 0; $i < $steps; $i++)", "while(false)"},
		{"$i = 0; $i < $steps; $i++", "$i = 0,$x=1; $i < $steps; $i++"},
		{"$i = 0; $i < $steps; $i++", "$i += 0; $i < $steps; $i++"},
		{"$i = 0; $i < $steps; $i++", "$i = 1; $i < $steps; $i++"},
		{"$i = 0; $i < $steps; $i++", "$i = 0; $i <= $steps; $i++"},
		{"$i = 0; $i < $steps; $i++", "$i = 0; $i < $steps; $i--"},
		{"$first = array_shift($values);", "echo 1;"},
		{"$first = array_shift($values);", "$first += array_shift($values);"},
		{"array_shift($values)", "array_pop($values)"},
		{"array_shift($values)", "array_shift(array:$values)"},
		{"array_shift($values)", "array_shift(...$values)"},
		{"array_shift($values)", "array_shift($steps)"},
		{"$values[] = $first;", "echo 1;"},
		{"$values[] = $first;", "$values[0] = $first;"},
		{"$values[] = $first;", "$values[] = $first;echo 1;"},
		{"return $values;", "echo $values;"},
		{"return $values;", "return $steps;"},
		{"$first", "$steps"},
		{"$values", "$_GET"},
		{"$first = array_shift($values);", "/*keep*/$first = array_shift($values);"},
	}
	for _, c := range changes {
		src := strings.ReplaceAll(sample, c[0], c[1])
		if strings.Contains(c[1], "class Lists") {
			src += "}"
		}
		if strings.Contains(c[1], "$run=") {
			src += ";"
		}
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, prefix := range []string{`declare(ticks=1);`, `namespace Shadow;function array_shift(&$v){return null;}`} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("line.php", []byte(sample+`function observed(){return __LINE__;}`), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	for _, capture := range []string{"&$external", "&$first", "$first", "$values", "$steps", "$i"} {
		src := strings.Replace(sample, "function rotateList(array $values, int $steps)", "$run=function(array $values, int $steps)use("+capture+")", 1) + ";"
		if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("capture.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(capture, got)
		}
	}
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
	if n, f := inspect(&analysis.Context{PHP: phpversion.PHP80}, &syntax.File{}); n != nil || len(f) != 0 {
		t.Fatal("file accepted")
	}
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("empty.php", []byte("<?php function emptyBody(){}"), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestFreshName(t *testing.T) {
	f := syntax.ParseBest("name.php", []byte(sample), syntax.Options{})
	at := f.Stmts[0].(*syntax.Function).Body.Span().Start
	src := strings.ReplaceAll(sample, "$first", fmt.Sprintf("$__custosRotation%d_0Ok", at))
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("name.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, fmt.Sprintf("$__custosRotation%d_1Ok", at)) {
		t.Fatal(got)
	}
}

func BenchmarkRotation(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("rotation.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestBareLoop(t *testing.T) {
	src := `<?php function f(array $values,int $steps){for($i=0;$i<$steps;$i++)array_shift($values);return $values;}`
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("bare.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}
