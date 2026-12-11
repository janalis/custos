package repeatedarrayrotation

import (
	"strings"
	"testing"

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
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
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
	if n := inspect(&analysis.Context{PHP: phpversion.PHP80}, &syntax.File{}); n != nil {
		t.Fatal("file accepted")
	}
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("empty.php", []byte("<?php function emptyBody(){}"), syntax.Options{})); len(got) != 0 {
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
