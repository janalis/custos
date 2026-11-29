package sortusedformultisetcomparison

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function sameValues(array $left,array $right) { sort($left); sort($right); return $left===$right; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func rewritten(t testing.TB, src string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	return src[:edit.Span.Start] + edit.NewText + src[edit.Span.End:]
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "SortUsedForMultisetComparison" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, descending := range []bool{false, true} {
		src := example
		if descending {
			src = strings.ReplaceAll(src, "sort(", "rsort(")
		}
		fixed := rewritten(t, src)
		parsed := syntax.ParseBest("a.php", []byte(fixed), syntax.Options{})
		if len(parsed.Errors) > 0 || len(engine(t, phpversion.PHP80).Analyze(parsed)) > 0 {
			t.Fatalf("bad fix %s %v", fixed, parsed.Errors)
		}
		got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"sort($left);", "sort(1);"},
		{"function sameValues", "function &sameValues"},
		{"array $left", "array &$left"},
		{"array $left", "array ...$left"},
		{"array $left", "array $left=[]"},
		{"array $left", "$left"},
		{"array $left", "iterable $left"},
		{"sort($left);", "echo 1;"},
		{"sort($left);", "unknown($left);"},
		{"sort($left);", "sort($right);"},
		{"sort($left);", "sort($left,SORT_NUMERIC);"},
		{"sort($left);", "sort(array:$left);"},
		{"sort($left);", "sort(...$left);"},
		{"sort($left);", "sort(?);"},
		{"sort($right);", "sort($left);"},
		{"sort($right);", "rsort($right);"},
		{"sort($right);", "unknown($right);"},
		{"return $left===$right;", "echo 1;"},
		{"return $left===$right;", "return true;"},
		{"return $left===$right;", "return $left==$right;"},
		{"return $left===$right;", "return $left===$left;"},
		{"$left", "$_GET"},
		{"$right", "$left"},
		{"sort($left);", "/* retain */sort($left);"},
	}
	e := engine(t, phpversion.PHP86)
	for _, change := range changes {
		src := strings.ReplaceAll(example, change[0], change[1])
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("bad test %s %v", src, f.Errors)
		}
		if got := e.Analyze(f); len(got) > 0 {
			t.Errorf("reported %s", src)
		}
	}
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function sort($a){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionOperandOrderAndStrictTypes(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$left", "$__custosMultisetCounts"))
	if !strings.Contains(fixed, "$__custosMultiset1Counts") {
		t.Fatal("collision")
	}
	rewritten(t, strings.Replace(example, "$left===$right", "$right===$left", 1))
	rewritten(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, descending := range []bool{false, true} {
		src := example
		if descending {
			src = strings.ReplaceAll(src, "sort(", "rsort(")
		}
		fixed := rewritten(t, src)
		for _, setup := range []string{
			`$left=array();$right=array();`, `$left=array(1,2,2);$right=array(2,1,2);`, `$left=array(1,1,2);$right=array(1,2,2);`,
			`$left=array(1);$right=array(1,2);`, `$left=array(PHP_INT_MIN,PHP_INT_MAX,0);$right=array(0,PHP_INT_MAX,PHP_INT_MIN);`,
			`$left=array('a'=>1,8=>2);$right=array(2,1);`, `$left=array(1,2);$right=array(1,3);`,
			`$left=array(1,'2');$right=array('2',1);`, `$left=array(1,true);$right=array(1,true);`,
			`$left=array(1,2);$right=array(1,new Observed);`, `$left=array();$right=array(1,new Observed);`,
			`$left=array(1,new Observed);$right=array();`, `$x=1;$left=array(&$x,2);$right=array(2,1);`,
			`$x=1;$left=array(1,2);$right=array(2,&$x);`, `$left=array(1,2);$right=array(2,1);next($left);next($right);`,
		} {
			invoke := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); ` + setup + `$out=sameValues($left,$right);echo serialize(array($out,$left,$right,key($left),key($right)));`
			before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("original %s: %s %v", setup, before, err)
			}
			after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("fixed %s: %s %v", setup, after, err)
			}
			if string(before) != string(after) {
				t.Errorf("descending%v %s: %s != %s", descending, setup, before, after)
			}
		}
		program := strings.TrimPrefix(strings.Replace(src, "function sameValues(", "function beforeMulti(", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function sameValues(", "function afterMulti(", 1), "<?php ") + `mt_srand(182);for($n=0;$n<40;$n++){for($m=0;$m<40;$m++){$a=array();$b=array();for($i=0;$i<$n;$i++){$a[]=mt_rand(-3,3);}for($i=0;$i<$m;$i++){$b[]=mt_rand(-3,3);}if(beforeMulti($a,$b)!==afterMulti($a,$b)){exit(1);}}}echo 'ok';`
		out, err := exec.Command(php, "-r", program).CombinedOutput()
		if err != nil || string(out) != "ok" {
			t.Fatalf("random multisets %v %s", err, out)
		}
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosMultiset")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Counts=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosMultiset5000" {
		t.Fatal(got)
	}
	first, second := hasTicks(file), hasTicks(file)
	if first || second {
		t.Fatal("ticks")
	}
}

func BenchmarkAlgorithm(b *testing.B) {
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
