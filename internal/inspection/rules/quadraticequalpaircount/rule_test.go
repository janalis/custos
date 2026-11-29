package quadraticequalpaircount

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function pairs(array $values) { $total=0; $n=count($values); for($i=0;$i<$n;$i++) { for($j=$i+1;$j<$n;$j++) { if($values[$i]===$values[$j]) { $total++; } } } return $total; }`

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
	if New().ID() != "QuadraticEqualPairCount" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	fixed := rewritten(t, example)
	parsed := syntax.ParseBest("a.php", []byte(fixed), syntax.Options{})
	if len(parsed.Errors) > 0 || len(engine(t, phpversion.PHP80).Analyze(parsed)) > 0 {
		t.Fatalf("bad fix %s %v", fixed, parsed.Errors)
	}
	got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("a.php", []byte(example), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) > 0 {
		t.Fatal(got)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function pairs", "function &pairs"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"array $values", "iterable $values"},
		{"$total=0;", "echo 1;"},
		{"$total=0;", "sort($values);"},
		{"$total=0;", "$total=1;"},
		{"$total=0;", "$total='0';"},
		{"$total=0;", "$total[0]=0;"},
		{"$total=0;", "/* retain */ $total=0;"},
		{"$n=count($values);", "echo 1;"},
		{"count($values)", "unknown($values)"},
		{"count($values)", "count($values,1)"},
		{"count($values)", "count(value:$values)"},
		{"count($values)", "count(...$values)"},
		{"count($values)", "count(?)"},
		{"count($values)", "count($total)"},
		{"for($i=0;$i<$n;$i++)", "while(true)"},
		{"for($i=0;$i<$n;$i++)", "for(;;)"},
		{"for($i=0;$i<$n;$i++)", "for($i;$i<$n;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=1;$i<$n;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<=$n;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<$total;$i++)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<$n;$i+=1)"},
		{"for($i=0;$i<$n;$i++)", "for($i=0;$i<$n;$i--)"},
		{"for($j=$i+1;$j<$n;$j++)", "while(true)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=0;$j<$n;$j++)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=$i-1;$j<$n;$j++)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=$i+2;$j<$n;$j++)"},
		{"for($j=$i+1;$j<$n;$j++)", "for($j=$i+1;$j<$n;$j--)"},
		{"if($values[$i]===$values[$j])", "if(true)"},
		{"if($values[$i]===$values[$j])", "if($values[$i]==$values[$j])"},
		{"if($values[$i]===$values[$j])", "if($values[$i]===$values[$i])"},
		{"if($values[$i]===$values[$j]) { $total++; }", "echo 1;"},
		{"$total++;", "return true;"},
		{"$total++;", "$total--;"},
		{"$total++;", "$total+=1;"},
		{"$total++;", "$i++;"},
		{"$total++;", "$total++;echo 1;"},
		{"return $total;", "echo $total;"},
		{"return $total;", "return $n;"},
		{"$total", "$_GET"},
		{"$total", "$i"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function count($a){return 0;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionSingleStatementsAndStrictTypes(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$total", "$__custosEqualPairsCounts"))
	if !strings.Contains(fixed, "$__custosEqualPairs1Counts") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ if($values[$i]===$values[$j]) { $total++; } }", "if($values[$i]===$values[$j]) $total++;", 1)
	rewritten(t, src)
	rewritten(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, setup := range []string{
		`$values=array();`, `$values=array(1);`, `$values=array(1,1,1,1);`, `$values=array(1,'1',1,'1',2);`,
		`$values=array(PHP_INT_MIN,PHP_INT_MAX,PHP_INT_MIN);`, `$values=array(3=>1,9=>1);`,
		`$values=array(true,true,1);`, `$values=array(1.5,1.5);`, `$values=array(array(1),array(1));`,
		`$o=new Observed;$values=array($o,$o);`, `$values=array(1,1,new Observed);`,
		`$x=1;$values=array(&$x,1);`, `$values=array(1,1,2);next($values);`,
	} {
		invoke := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); ` + setup + `echo serialize(array(pairs($values),$values,key($values)));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %s %v", setup, before, err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("fixed %s: %s %v", setup, after, err)
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", setup, before, after)
		}
	}
	program := strings.TrimPrefix(strings.Replace(example, "function pairs(", "function beforePairs(", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function pairs(", "function afterPairs(", 1), "<?php ") + `mt_srand(201);for($n=0;$n<80;$n++){for($sample=0;$sample<10;$sample++){$a=array();for($i=0;$i<$n;$i++){$v=mt_rand(-4,4);$a[]=mt_rand(0,1)?$v:(string)$v;}if(beforePairs($a)!==afterPairs($a)){exit(1);}}}echo 'ok';`
	out, err := exec.Command(php, "-r", program).CombinedOutput()
	if err != nil || string(out) != "ok" {
		t.Fatalf("random pairs %v %s", err, out)
	}
	// Simulate a smaller integer ceiling to exercise the generated overflow
	// fallback without allocating billions of list entries on a 64-bit host.
	lowered := strings.Replace(fixed, `\PHP_INT_MAX`, "3", 1)
	lowered = strings.ReplaceAll(lowered, "unset(", "echo 'fallback';unset(")
	out, err = exec.Command(php, "-r", strings.TrimPrefix(lowered, "<?php ")+`echo pairs(array(1,1,1,1));`).CombinedOutput()
	if err != nil || string(out) != "fallback6" {
		t.Fatalf("overflow fallback %v %s", err, out)
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosEqualPairs")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Counts=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosEqualPairs5000" {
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
