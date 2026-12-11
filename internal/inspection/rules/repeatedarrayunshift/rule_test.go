package repeatedarrayunshift

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function reversed(array $items) {
    $result = [];
    foreach ($items as $value) {
        array_unshift($result, $value);
    }
    return $result;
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
	for _, change := range [][2]string{{"not present", ""}, {"$result", "$__custos"}, {"{\n    $result", "{ $result"}, {"[];", "array();"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("prepend.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if !fx.Risky {
			t.Fatal("missing risky classification")
		}
		ed := fx.Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		if strings.Contains(out, "%!") {
			t.Fatal(out)
		}
		f := syntax.ParseBest("fixed.php", []byte(out), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(f.Errors)
		}
		if len(e.Analyze(f)) != 0 {
			t.Fatal("remaining opportunity")
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{"function reversed", "function &reversed"},
		{"array $items", "array &$items"},
		{"array $items", "array ...$items"},
		{"array $items", "array $items = array()"},
		{"array $items", "$items"},
		{"array $items", "object $items"},
		{"array $items", "array $items, $other"},
		{"$result = [];", "echo 1;"},
		{"$result = [];", "work();"},
		{"$result = [];", "$result += [];"},
		{"$result = [];", "$result =& $other;"},
		{"$result = [];", "$other[0] = [];"},
		{"$result = [];", "$result = [1];"},
		{"$result = [];", "$result = 1;"},
		{"$result", "$items"},
		{"$result", "$_GET"},
		{"foreach ($items as $value)", "while (true)"},
		{"foreach ($items as $value)", "foreach ($items as &$value)"},
		{"foreach ($items as $value)", "foreach ($items as $key=>$value)"},
		{"foreach ($items as $value)", "foreach ($other as $value)"},
		{"$value", "$items"},
		{"$value", "$result"},
		{"$value", "$_POST"},
		{"foreach ($items as $value)", "foreach ($items as [$value])"},
		{"array_unshift($result, $value);", "return $value;"},
		{"array_unshift($result, $value);", "$result=$value;"},
		{"array_unshift($result, $value);", "array_unshift($result, $value);echo 1;"},
		{"array_unshift($result, $value)", "custom_unshift($result, $value)"},
		{"array_unshift($result, $value)", "array_unshift($result, $value,1)"},
		{"array_unshift($result, $value)", "array_unshift($result)"},
		{"array_unshift($result, $value)", "array_unshift(wrong:$result, value:$value)"},
		{"array_unshift($result, $value)", "array_unshift(&$result,$value)"},
		{"array_unshift($result, $value)", "array_unshift(...$result,$value)"},
		{"array_unshift($result, $value)", "array_unshift($other,$value)"},
		{"array_unshift($result, $value)", "array_unshift(?,$value)"},
		{"array_unshift($result, $value)", "array_unshift($result,wrong:$value)"},
		{"array_unshift($result, $value)", "array_unshift($result,&$value)"},
		{"array_unshift($result, $value)", "array_unshift($result,...$value)"},
		{"array_unshift($result, $value)", "array_unshift($result,$other)"},
		{"array_unshift($result, $value)", "array_unshift($result,?)"},
		{"return $result;", "return $items;"},
		{"return $result;", "echo $result;"},
		{"$result = [];", "/* preserve */ $result = [];"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding: %s %+v", src, got)
		}
	}
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function array_unshift(&$value,$item){return 1;}"} {
		src := strings.Replace(sample, "<?php", "<?php "+prefix, 1)
		if got := e.Analyze(syntax.ParseBest("scope.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(got)
		}
	}
}

func TestStatementBodies(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;;}"} {
		f := syntax.ParseBest("single.php", []byte(src), syntax.Options{})
		single(f.Stmts[0])
	}
}

func BenchmarkAlgorithm(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", []byte(sample), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
