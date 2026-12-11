package repeatedstringprepend

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function joined(array $fragments) {
    $result = '';
    foreach ($fragments as $fragment) {
        $result = $fragment . $result;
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
	for _, change := range [][2]string{{"not present", ""}, {"$result", "$__custos"}, {"$fragments", "$__custosKey"}, {"{\n    $result", "{ $result"}, {"'';", "\"\";"}} {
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
		{"function joined", "function &joined"},
		{"array $fragments", "array &$fragments"},
		{"array $fragments", "array ...$fragments"},
		{"array $fragments", "array $fragments = array()"},
		{"array $fragments", "$fragments"},
		{"array $fragments", "object $fragments"},
		{"array $fragments", "array $fragments, $other"},
		{"$result = '';", "echo 1;"},
		{"$result = '';", "work();"},
		{"$result = '';", "$result .= '';"},
		{"$result = '';", "$result =& $other;"},
		{"$result = '';", "$other[0] = '';"},
		{"$result = '';", "$result = 'nonempty';"},
		{"$result = '';", "$result = 1;"},
		{"$result", "$fragments"},
		{"$result", "$_GET"},
		{"foreach ($fragments as $fragment)", "while (true)"},
		{"foreach ($fragments as $fragment)", "foreach ($fragments as &$fragment)"},
		{"foreach ($fragments as $fragment)", "foreach ($fragments as $key=>$fragment)"},
		{"foreach ($fragments as $fragment)", "foreach ($other as $fragment)"},

		{"$fragment .", "$fragments ."},
		{"foreach ($fragments as $fragment)", "foreach ($fragments as $result)"},
		{"foreach ($fragments as $fragment)", "foreach ($fragments as $_POST)"},
		{"foreach ($fragments as $fragment)", "foreach ($fragments as [$fragment])"},
		{"$result = $fragment . $result;", "return $fragment;"},
		{"$result = $fragment . $result;", "$result += $fragment . $result;"},
		{"$result = $fragment . $result;", "$result =& $fragment;"},
		{"$result = $fragment . $result;", "$other = $fragment . $result;"},
		{"$result = $fragment . $result;", "$result = $fragment . $result;echo 1;"},
		{"$result = $fragment . $result;", "$result = $fragment;"},
		{"$result = $fragment . $result;", "$result = $fragment + $result;"},
		{"$result = $fragment . $result;", "$result = $result . $fragment;"},
		{"$result = $fragment . $result;", "$result = $fragment . $other;"},
		{"return $result;", "return $fragments;"},
		{"return $result;", "echo $result;"},
		{"$result = '';", "/* preserve */ $result = '';"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if src == sample {
			t.Fatal("boundary mutation did not change sample")
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding: %s %+v", src, got)
		}
	}
	src := strings.Replace(sample, "<?php", "<?php declare(ticks=1);", 1)
	if got := e.Analyze(syntax.ParseBest("scope.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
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

// TestLongPrefixVariable guards against scanning the full function once for
// every underscore in a variable whose name begins with the generated prefix.
func TestLongPrefixVariable(t *testing.T) {
	name := "$__custosStringPrepend" + strings.Repeat("_", 1<<16)
	src := strings.ReplaceAll(sample, "$fragments", name)
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal("long variable did not parse")
	}
	got := engine(t, phpversion.PHP80).Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal("missing bounded rewrite")
	}
	if len(got[0].Fixes[0].Edits()) != 1 {
		t.Fatal("missing edit")
	}
}

func BenchmarkLongPrefixVariable(b *testing.B) {
	src := strings.ReplaceAll(sample, "$fragments", "$__custosStringPrepend"+strings.Repeat("_", 1<<16))
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	e := engine(b, phpversion.PHP80)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
