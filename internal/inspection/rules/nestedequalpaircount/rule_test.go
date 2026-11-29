package nestedequalpaircount

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function matchingPairs(array $left,array $right) { $total=0; foreach($left as $a) { foreach($right as $b) { if($a===$b) { $total++; } } } return $total; }`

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
	if New().ID() != "NestedEqualPairCount" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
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
		{"function matchingPairs", "function &matchingPairs"},
		{"array $left", "array &$left"},
		{"array $left", "array ...$left"},
		{"array $left", "array $left=[]"},
		{"array $left", "$left"},
		{"array $left", "iterable $left"},
		{"$total=0;", "echo 1;"},
		{"$total=0;", "sort($left);"},
		{"$total=0;", "$total=1;"},
		{"$total=0;", "$total='0';"},
		{"$total=0;", "$total[0]=0;"},
		{"$total=0;", "/* retain */$total=0;"},
		{"foreach($left as $a)", "while(true)"},
		{"foreach($left as $a)", "foreach($left as &$a)"},
		{"foreach($left as $a)", "foreach($left as $key=>$a)"},
		{"foreach($left as $a)", "foreach($right as $a)"},
		{"foreach($left as $a)", "foreach($left as [$a])"},
		{"foreach($right as $b)", "while(true)"},
		{"foreach($right as $b)", "foreach($right as &$b)"},
		{"foreach($right as $b)", "foreach($right as $key=>$b)"},
		{"foreach($right as $b)", "foreach($left as $b)"},
		{"if($a===$b)", "if(true)"},
		{"if($a===$b)", "if($a==$b)"},
		{"if($a===$b)", "if($a===$a)"},
		{"if($a===$b) { $total++; }", "echo 1;"},
		{"$total++;", "return true;"},
		{"$total++;", "$total--;"},
		{"$total++;", "$total+=1;"},
		{"$total++;", "$a++;"},
		{"$total++;", "$total++;echo 1;"},
		{"return $total;", "echo $total;"},
		{"return $total;", "return $left;"},
		{"$total", "$_GET"},
		{"$total", "$a"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionSingleStatementsAndStrictTypes(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$total", "$__custosNestedPairsCounts"))
	if !strings.Contains(fixed, "$__custosNestedPairs1Counts") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ if($a===$b) { $total++; } }", "if($a===$b) $total++;", 1)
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
		`$left=array();$right=array();`, `$left=array(1);$right=array(1);`, `$left=array(1,1,1);$right=array(1,1);`,
		`$left=array(1,'1',1);$right=array('1',1,'1');`, `$left=array(PHP_INT_MIN,PHP_INT_MAX);$right=array(PHP_INT_MAX,PHP_INT_MIN);`,
		`$left=array('a'=>1,9=>1);$right=array('b'=>1,4=>1);`, `$left=array(1,true);$right=array(true,1);`,
		`$left=array(1.5,1.5);$right=array(1.5);`, `$left=array(array(1));$right=array(array(1));`,
		`$o=new Observed;$left=array($o,$o);$right=array($o);`, `$left=array();$right=array(new Observed);`,
		`$x=1;$left=array(&$x,1);$right=array(1);`, `$x=1;$left=array(1);$right=array(&$x,1);`,
		`$left=array(1,1);$right=&$left;`, `$left=array(1,2);$right=array(2,1);next($left);next($right);`,
	} {
		invoke := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); ` + setup + `echo serialize(array(matchingPairs($left,$right),$left,$right,key($left),key($right)));`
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
	invoke := `class Observed{public $id;function __construct($id){$this->id=$id;}function __destruct(){echo 'drop'.$this->id;}}echo matchingPairs(array(new Observed(1),new Observed(2)),array(new Observed(3)));`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invoke).CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatalf("temporary destructors %s %s %v", before, after, err)
	}
	program := strings.TrimPrefix(strings.Replace(example, "function matchingPairs(", "function beforePairs(", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function matchingPairs(", "function afterPairs(", 1), "<?php ") + `mt_srand(270);for($n=0;$n<32;$n++){for($m=0;$m<32;$m++){$a=array();$b=array();for($i=0;$i<$n;$i++){$v=mt_rand(-4,4);$a[]=mt_rand(0,1)?$v:(string)$v;}for($i=0;$i<$m;$i++){$v=mt_rand(-4,4);$b[]=mt_rand(0,1)?$v:(string)$v;}if(beforePairs($a,$b)!==afterPairs($a,$b)){exit(1);}}}echo 'ok';`
	out, err := exec.Command(php, "-r", program).CombinedOutput()
	if err != nil || string(out) != "ok" {
		t.Fatalf("random Cartesian pairs %v %s", err, out)
	}
	lowered := strings.Replace(fixed, `\PHP_INT_MAX`, "3", 1)
	lowered = strings.ReplaceAll(lowered, "unset(", "echo 'fallback';unset(")
	out, err = exec.Command(php, "-r", strings.TrimPrefix(lowered, "<?php ")+`echo matchingPairs(array(1,1),array(1,1));`).CombinedOutput()
	if err != nil || string(out) != "fallback4" {
		t.Fatalf("overflow fallback %v %s", err, out)
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosNestedPairs")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Counts=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosNestedPairs5000" {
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
