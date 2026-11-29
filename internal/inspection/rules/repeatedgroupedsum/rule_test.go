package repeatedgroupedsum

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function summed(array $keys,array $rows) { $totals=[]; foreach($keys as $key) { $total=0; foreach($rows as $row) { if($row['kind']===$key) { $total+=$row['amount']; } } $totals[$key]=$total; } return $totals; }`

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
	if New().ID() != "RepeatedGroupedSum" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	fixed := rewritten(t, example)
	parsed := syntax.ParseBest("a.php", []byte(fixed), syntax.Options{})
	if len(parsed.Errors) != 0 || len(engine(t, phpversion.PHP80).Analyze(parsed)) != 0 {
		t.Fatalf("bad fix %s %v", fixed, parsed.Errors)
	}
	for _, v := range []phpversion.Version{phpversion.PHP53, phpversion.PHP74} {
		got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(example), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(got)
		}
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"$total+=$row['amount'];", "$total+=$key['amount'];"},
		{"$total+=$row['amount'];", "$total+=$row[1];"},
		{"$total+=$row['amount'];", "$total=$row['amount'];"},
		{"$total+=$row['amount'];", "$total-=$row['amount'];"},

		{"function summed", "function &summed"},
		{"array $keys", "array &$keys"},
		{"array $keys", "array ...$keys"},
		{"array $keys", "array $keys=[]"},
		{"$totals=[];", "echo 1;"},
		{"$totals=[];", "sort($keys);"},
		{"$totals=[];", "$totals=1;"},
		{"$totals=[];", "$totals=[1];"},
		{"$totals=[];", "$totals[0]=[];"},
		{"foreach($keys as $key)", "foreach($keys as &$key)"},
		{"foreach($keys as $key)", "foreach($keys as $i=>$key)"},
		{"foreach($keys as $key)", "foreach($rows as $key)"},
		{"foreach($rows as $row)", "foreach($rows as &$row)"},
		{"foreach($rows as $row)", "foreach($rows as $i=>$row)"},
		{"foreach($rows as $row)", "foreach($keys as $row)"},
		{"foreach($keys as $key)", "foreach($keys as $rows)"},
		{"foreach($rows as $row)", "foreach($rows as [$row])"},
		{"if($row['kind']===$key)", "if(true)"},
		{"if($row['kind']===$key)", "if($row['kind']==$key)"},
		{"$row['kind']", "$key['kind']"},
		{"$row['kind']", "$row[1]"},
		{"$total=0;", "$total=1;"},
		{"$total=0;", "echo 1;"},
		{"$total=0;", "sort($keys);"},
		{"$total=0;", ""},
		{"$total=0;", "$total='0';"},
		{"$total+=$row['amount'];", "return true;"},
		{"$total+=$row['amount'];", "$total--;"},
		{"$total+=$row['amount'];", "$total+=1;"},
		{"$total+=$row['amount'];", "$key++;"},
		{"$total+=$row['amount'];", "$total+=$row['amount']; echo 1;"},
		{"$totals[$key]=$total;", "echo 1;"},
		{"$totals[$key]=$total;", "sort($rows);"},
		{"$totals[$key]=$total;", "$totals[$key]=$row;"},
		{"$totals[$key]=$total;", "$totals[$row]=$total;"},
		{"$totals[$key]=$total;", "$totals=$total;"},
		{"if($row['kind']===$key) { $total+=$row['amount']; }", "echo 1;"},
		{"return $totals;", "echo $totals;"},
		{"return $totals;", "return $rows;"},
		{"$totals=[];", "/* retain */ $totals=[];"},
		{"$key", "$_GET"},
	}
	e := engine(t, phpversion.PHP80)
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
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src)
		}
	}
}

func TestNameCollision(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$totals", "$__custosGroupedSumBuckets"))
	if !strings.Contains(fixed, "$__custosGroupedSum1Buckets") {
		t.Fatal("collision")
	}
}

func TestSingleIf(t *testing.T) {
	src := strings.Replace(example, "{ if($row['kind']===$key) { $total+=$row['amount']; } }", "if($row['kind']===$key) $total+=$row['amount'];", 1)
	rewritten(t, src)
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, args := range []string{
		`array(),array()`, `array(1,1,'1',2,9),array(array('kind'=>1,'amount'=>3),array('kind'=>'1','amount'=>2),array('kind'=>1,'amount'=>3),array('kind'=>2,'amount'=>4))`,
		`array('01',1,'1',1),array(array('kind'=>'01','amount'=>7),array('kind'=>1,'amount'=>3),array('kind'=>'1','amount'=>2))`,
		`array(null),array(array('kind'=>null))`, `array(1),array(array('other'=>2))`, `array(1),array(array('kind'=>1,'amount'=>3,'extra'=>array(2)))`,
		`array(),array(array('kind'=>new Observed))`, `array(1),array(array('kind'=>1,'amount'=>3,'extra'=>new Observed))`,
		`array(true),array(array('kind'=>true))`, `array(1),array(array('kind'=>1,'amount'=>3),array('kind'=>2,'amount'=>4,'extra'=>new Observed))`,
	} {
		invocation := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); echo serialize(summed(` + args + `));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %s %v", args, before, err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("fixed %s: %s %v", args, after, err)
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", args, before, after)
		}
	}
	for _, setup := range []string{`$x=3;$keys=array(1);$rows=array(array('kind'=>1,'amount'=>&$x));`, `$x=1;$keys=array(&$x);$rows=array(array('kind'=>1,'amount'=>3));`, `$x=1;$keys=array(1);$rows=array(array('kind'=>&$x,'amount'=>3));`, `$row=array('kind'=>1,'amount'=>3);$keys=array(1);$rows=array(&$row);`} {
		invocation := "error_reporting(0);" + setup + `echo serialize(summed($keys,$rows));echo serialize(array($keys,$rows));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err)
		}
		if string(before) != string(after) {
			t.Errorf("references: %s != %s", before, after)
		}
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

func TestAmountFallbacks(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, amount := range []string{"0", "7", "-1", "1.5", "'2'", "true", "null", "PHP_INT_MAX"} {
		invocation := `error_reporting(0);echo serialize(summed(array(1,'1',1,8),array(array('kind'=>1,'amount'=>` + amount + `),array('kind'=>1,'amount'=>1),array('kind'=>'1','amount'=>3))));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatal(err)
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", amount, before, after)
		}
	}
}

func TestTicksMemoAndStrictTypes(t *testing.T) {
	rewritten(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
	file := syntax.ParseBest("a.php", []byte("<?php declare(strict_types=1);"), syntax.Options{})
	first, second := hasTicks(file), hasTicks(file)
	if first || second {
		t.Fatal("strict_types is not ticks")
	}
}

func TestBoundedFreshCandidates(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosGroupedSum")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Buckets=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if freshPrefix(file.Stmts[0].(*syntax.Function)) != "$__custosGroupedSum5000" {
		t.Fatal("collision")
	}
}
