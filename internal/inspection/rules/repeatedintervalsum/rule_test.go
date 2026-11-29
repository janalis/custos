package repeatedintervalsum

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const sample = `<?php
function intervalSums(array $values, array $queries) {
    $result = [];
    foreach ($queries as $query) {
        $sum = 0;
        foreach ($values as $value) {
            if ($value >= $query[0] && $value <= $query[1]) {
                $sum += $value;
            }
        }
        $result[] = $sum;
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
	for _, change := range [][2]string{{"not present", ""}, {"$values", "$__custosIntervalSumPrefix"}, {"[];", "array();"}} {
		src := strings.ReplaceAll(sample, change[0], change[1])
		e := engine(t, phpversion.PHP80)
		got := e.Analyze(syntax.ParseBest("interval.php", []byte(src), syntax.Options{}))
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
		{"function intervalSums", "function &intervalSums"},
		{"array $values, array $queries", "array $values"},
		{"array $values", "array &$values"},
		{"array $queries", "array &$queries"},
		{"array $queries", "array ...$queries"},
		{"array $queries", "array $queries = array()"},
		{"array $values", "$values"},
		{"array $queries", "string $queries"},
		{"$result = [];", "echo 1;"},
		{"$result = [];", "work();"},
		{"$result = [];", "$result += [];"},
		{"$result = [];", "$result =& $other;"},
		{"$result = [];", "$other[0] = [];"},
		{"$result = [];", "$result = [1];"},
		{"$result = [];", "$result = 1;"},
		{"$result", "$values"},
		{"$result", "$_GET"},
		{"foreach ($queries as $query)", "while (true)"},
		{"foreach ($queries as $query)", "foreach ($queries as &$query)"},
		{"foreach ($queries as $query)", "foreach ($queries as $key=>$query)"},
		{"foreach ($queries as $query)", "foreach ($other as $query)"},
		{"foreach ($queries as $query)", "foreach ($queries as [$query])"},
		{"$sum = 0;", "$sum = 0; echo 1;"},
		{"$sum = 0;", "echo 1;"},
		{"$sum = 0;", "$sum = 1;"},
		{"$sum = 0;", "$sum = '0';"},
		{"$sum = 0;", "$other[0] = 0;"},
		{"foreach ($values as $value)", "while (true)"},
		{"foreach ($values as $value)", "foreach ($values as &$value)"},
		{"foreach ($values as $value)", "foreach ($values as $key=>$value)"},
		{"foreach ($values as $value)", "foreach ($other as $value)"},
		{"foreach ($values as $value)", "foreach ($values as [$value])"},
		{"foreach ($values as $value)", "foreach ($values as $query)"},
		{"if ($value >= $query[0] && $value <= $query[1])", "while (true)"},
		{"$value >= $query[0] && $value <= $query[1]", "true"},
		{"$value >= $query[0] && $value <= $query[1]", "$value >= $query[0] || $value <= $query[1]"},
		{"$value >= $query[0]", "$value > $query[0]"},
		{"$value >= $query[0]", "$other >= $query[0]"},
		{"$value >= $query[0]", "$value >= $other[0]"},
		{"$value >= $query[0]", "$value >= $query[1]"},
		{"$value >= $query[0]", "$value >= $query"},
		{"$value <= $query[1]", "$value < $query[1]"},
		{"$value <= $query[1]", "$other <= $query[1]"},
		{"$value <= $query[1]", "$value <= $query[0]"},
		{"$sum += $value;", "return true;"},
		{"$sum += $value;", "work();"},
		{"$sum += $value;", "$sum = $value;"},
		{"$sum += $value;", "$other += $value;"},
		{"$sum += $value;", "$sum += $other;"},
		{"$result[] = $sum;", "echo 1;"},
		{"$result[] = $sum;", "$result[] = $value;"},
		{"$result[] = $sum;", "$result = $sum;"},
		{"$result[] = $sum;", "$result[1] = $sum;"},
		{"$result[] = $sum;", "$other[] = $sum;"},
		{"return $result;", "return $values;"},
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
	src := strings.ReplaceAll(sample, "$values", "$__custosIntervalSum"+strings.Repeat("_", 1<<16))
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
		all.WriteString(strings.ReplaceAll(strings.TrimPrefix(sample, "<?php"), "intervalSums", fmt.Sprintf("intervalSums%d", i)))
	}
	f = syntax.ParseBest("many.php", []byte(all.String()), syntax.Options{})
	if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 128 {
		t.Fatalf("got %d functions", len(got))
	}
}
