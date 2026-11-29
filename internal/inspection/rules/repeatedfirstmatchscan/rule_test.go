package repeatedfirstmatchscan

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function firstRows(array $keys, array $rows) {
    $result = [];
    foreach ($keys as $key) {
        foreach ($rows as $row) {
            if ($row['group'] === $key) {
                $result[$key] = $row;
                break;
            }
        }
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
	for _, change := range [][2]string{{"not present", ""}, {"$keys", "$__custosFirstMatchFirst"}, {"[];", "array();"}, {"'group'", "\"group\""}, {"'group'", "'@PREFIX@'"}, {"'group'", "'0'"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("first.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 1 {
			t.Fatalf("%s: %+v", src, got)
		}
		fx := got[0].Fixes[0]
		if !fx.Risky {
			t.Fatal("missing risky classification")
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
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("old.php", []byte(sample), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestBoundaries(t *testing.T) {
	changes := [][2]string{
		{"function firstRows", "function &firstRows"},
		{"array $keys, array $rows", "array $keys"},
		{"array $keys", "array &$keys"},
		{"array $rows", "array &$rows"},
		{"array $rows", "array ...$rows"},
		{"array $rows", "array $rows = array()"},
		{"array $keys", "$keys"},
		{"array $rows", "string $rows"},
		{"$result = [];", "echo 1;"},
		{"$result = [];", "work();"},
		{"$result = [];", "$result += [];"},
		{"$result = [];", "$result =& $other;"},
		{"$result = [];", "$other[0] = [];"},
		{"$result = [];", "$result = [1];"},
		{"$result = [];", "$result = 1;"},
		{"$result", "$keys"},
		{"$result", "$_GET"},
		{"foreach ($keys as $key)", "while (true)"},
		{"foreach ($keys as $key)", "foreach ($keys as &$key)"},
		{"foreach ($keys as $key)", "foreach ($keys as $index=>$key)"},
		{"foreach ($keys as $key)", "foreach ($other as $key)"},
		{"foreach ($keys as $key)", "foreach ($keys as [$key])"},
		{"foreach ($rows as $row)", "while (true)"},
		{"foreach ($rows as $row)", "foreach ($rows as &$row)"},
		{"foreach ($rows as $row)", "foreach ($rows as $index=>$row)"},
		{"foreach ($rows as $row)", "foreach ($other as $row)"},
		{"foreach ($rows as $row)", "foreach ($rows as [$row])"},
		{"foreach ($rows as $row)", "foreach ($rows as $key)"},
		{"if ($row['group'] === $key)", "while (true)"},
		{"$row['group'] === $key", "true"},
		{"$row['group'] === $key", "$row['group'] == $key"},
		{"$row['group'] === $key", "$row['group'] === $other"},
		{"$row['group'] === $key", "$row === $key"},
		{"$row['group'] === $key", "$other['group'] === $key"},
		{"'group'", "$field"},
		{"'group'", "0"},
		{"$result[$key] = $row;", "$result[$key] = $row;echo 1;"},
		{"$result[$key] = $row;", "echo 1;"},
		{"$result[$key] = $row;", "$result[$key] = $other;"},
		{"$result[$key] = $row;", "$result[$key] =& $row;"},
		{"$result[$key] = $row;", "$result = $row;"},
		{"$result[$key] = $row;", "$other[$key] = $row;"},
		{"$result[$key] = $row;", "$result[] = $row;"},
		{"$result[$key] = $row;", "$result[$other] = $row;"},
		{"break;", "continue;"},
		{"break;", "break 2;"},
		{"return $result;", "return $rows;"},
		{"return $result;", "echo $result;"},
		{"$result = [];", "/* preserve */ $result = [];"},
	}
	e := engine(t, phpversion.PHP80)
	for _, change := range changes {
		src := strings.ReplaceAll(sample, change[0], change[1])
		if src == sample {
			t.Fatal("no-op mutation")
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

func TestHostileNamesAndDirectiveCache(t *testing.T) {
	src := strings.ReplaceAll(sample, "$keys", "$__custosFirstMatch"+strings.Repeat("_", 1<<16))
	f := syntax.ParseBest("hostile.php", []byte(src), syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal("invalid hostile sample")
	}
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal("missing bounded fix")
	}
	if cached := f.Memo(ticksKey{}, func() any { t.Fatal("directive scan not cached"); return true }); cached != false {
		t.Fatal(cached)
	}
	var all strings.Builder
	all.WriteString("<?php declare(strict_types=1);\n")
	for i := 0; i < 128; i++ {
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "firstRows", fmt.Sprintf("firstRows%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
