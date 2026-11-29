package bytereversebyprepending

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
function backwards(string $bytes) {
    $result = '';
    for ($i = 0; $i < strlen($bytes); $i++) {
        $result = $bytes[$i] . $result;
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
	for _, change := range [][2]string{{"not present", ""}, {"'';", "\"\";"}, {"$i++", "++$i"}, {"strlen($bytes)", "\\strlen($bytes)"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("reverse.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if fx.Risky {
			t.Fatal("pure byte reversal marked risky")
		}
		ed := fx.Edits()[0]
		out := src[:ed.Span.Start] + ed.NewText + src[ed.Span.End:]
		f := syntax.ParseBest("fixed.php", []byte(out), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(f.Errors)
		}
		if len(e.Analyze(f)) != 0 {
			t.Fatal("remaining opportunity")
		}
		applied := fixing.FixSource(e, "reverse.php", []byte(src), fixing.Options{Parse: syntax.Options{}})
		if applied.Applied != 1 || string(applied.Source) != out {
			t.Fatal("safe pipeline did not apply exact edit")
		}
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{"function backwards", "function &backwards"},
		{"string $bytes", "string &$bytes"},
		{"string $bytes", "string ...$bytes"},
		{"string $bytes", "string $bytes = ''"},
		{"string $bytes", "$bytes"},
		{"string $bytes", "array $bytes"},
		{"string $bytes", "string $bytes, $other"},
		{"$result = '';", "echo 1;"},
		{"$result = '';", "work();"},
		{"$result = '';", "$result .= '';"},
		{"$result = '';", "$result =& $other;"},
		{"$result = '';", "$other[0] = '';"},
		{"$result = '';", "$result = 'nonempty';"},
		{"$result = '';", "$result = 1;"},
		{"$result", "$bytes"},
		{"$result", "$_GET"},
		{"for ($i = 0; $i < strlen($bytes); $i++)", "while (true)"},
		{"$i = 0;", "$i = 0, $j = 0;"},
		{"$i = 0;", "$i;"},
		{"$i = 0;", "$i += 0;"},
		{"$i = 0;", "$i =& $other;"},
		{"$i = 0;", "$i = 1;"},
		{"$i = 0;", "$i = '0';"},
		{"$i", "$bytes"},
		{"$i", "$result"},
		{"$i", "$_GET"},
		{"$i = 0;", "$other[0] = 0;"},
		{"$i < strlen($bytes)", "true"},
		{"$i < strlen($bytes)", "$i <= strlen($bytes)"},
		{"$i < strlen($bytes)", "$other < strlen($bytes)"},
		{"strlen($bytes)", "100"},
		{"strlen($bytes)", "custom_length($bytes)"},
		{"strlen($bytes)", "strlen($bytes,1)"},
		{"strlen($bytes)", "strlen(string:$bytes)"},
		{"strlen($bytes)", "strlen(wrong:$bytes)"},
		{"strlen($bytes)", "strlen(...$bytes)"},
		{"strlen($bytes)", "strlen(&$bytes)"},
		{"strlen($bytes)", "strlen($other)"},
		{"strlen($bytes)", "strlen(...)"},
		{"strlen($bytes)", "strlen(?)"},
		{"strlen($bytes)", "strlen($bytes, ...)"},
		{"$i++", "$i += 1"},
		{"$i++", "$i--"},
		{"$i++", "$other++"},
		{"$result = $bytes[$i] . $result;", "return $bytes;"},
		{"$result = $bytes[$i] . $result;", "$result += $bytes[$i] . $result;"},
		{"$result = $bytes[$i] . $result;", "$result =& $bytes;"},
		{"$result = $bytes[$i] . $result;", "$other = $bytes[$i] . $result;"},
		{"$result = $bytes[$i] . $result;", "$result = $bytes[$i] . $result;echo 1;"},
		{"$result = $bytes[$i] . $result;", "$result = $bytes[$i];"},
		{"$result = $bytes[$i] . $result;", "$result = $bytes[$i] + $result;"},
		{"$result = $bytes[$i] . $result;", "$result = $bytes[$i] . $other;"},
		{"$bytes[$i] . $result", "$bytes . $result"},
		{"$bytes[$i] . $result", "$other[$i] . $result"},
		{"$bytes[$i] . $result", "$bytes[$other] . $result"},
		{"return $result;", "return $bytes;"},
		{"return $result;", "echo $result;"},
		{"$result = '';", "/* preserve */ $result = '';"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if src == sample {
			t.Fatal("no-op boundary mutation")
		}
		f := syntax.ParseBest("boundary.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("unexpected finding: %s %+v", src, got)
		}
	}
	for _, prefix := range []string{"declare(ticks=1);", "namespace Demo; function strlen($text){return 1;}"} {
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

// TestManyFunctionsSharesDirectiveScan guards repeated file-wide work when a
// file contains many independently recognizable byte-reversal functions.
func TestManyFunctionsSharesDirectiveScan(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php declare(strict_types=1);\n")
	for i := 0; i < 128; i++ {
		src.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "backwards", fmt.Sprintf("backwards%d", i)))
	}
	f := syntax.ParseBest("many.php", []byte(src.String()), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal(f.Errors)
	}
	e := engine(t, phpversion.PHP80)
	if got := e.Analyze(f); len(got) != 128 {
		t.Fatalf("got %d findings", len(got))
	}
	if value := f.Memo(ticksKey{}, func() any { t.Fatal("directive result was not cached"); return true }); value != false {
		t.Fatal("strict_types treated as ticks")
	}
}

func BenchmarkManyFunctions(b *testing.B) {
	var src strings.Builder
	src.WriteString("<?php declare(strict_types=1);\n")
	for i := 0; i < 128; i++ {
		src.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "backwards", fmt.Sprintf("backwards%d", i)))
	}
	f := syntax.ParseBest("many.php", []byte(src.String()), syntax.Options{})
	e := engine(b, phpversion.PHP80)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
