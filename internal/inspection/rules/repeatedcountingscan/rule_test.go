package repeatedcountingscan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function counted(array $keys,array $rows) { $counts=[]; foreach($keys as $key) { $count=0; foreach($rows as $row) { if($row['kind']===$key) { $count++; } } $counts[$key]=$count; } return $counts; }`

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
	if New().ID() != "RepeatedCountingScan" || len(New().Kinds()) != 1 {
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
		{"function counted", "function &counted"},
		{"array $keys", "array &$keys"},
		{"array $keys", "array ...$keys"},
		{"array $keys", "array $keys=[]"},
		{"$counts=[];", "echo 1;"},
		{"$counts=[];", "sort($keys);"},
		{"$counts=[];", "$counts=1;"},
		{"$counts=[];", "$counts=[1];"},
		{"$counts=[];", "$counts[0]=[];"},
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
		{"$count=0;", "$count=1;"},
		{"$count=0;", "echo 1;"},
		{"$count=0;", "sort($keys);"},
		{"$count=0;", ""},
		{"$count=0;", "$count='0';"},
		{"$count++;", "return true;"},
		{"$count++;", "$count--;"},
		{"$count++;", "$count+=1;"},
		{"$count++;", "$key++;"},
		{"$count++;", "$count++; echo 1;"},
		{"$counts[$key]=$count;", "echo 1;"},
		{"$counts[$key]=$count;", "sort($rows);"},
		{"$counts[$key]=$count;", "$counts[$key]=$row;"},
		{"$counts[$key]=$count;", "$counts[$row]=$count;"},
		{"$counts[$key]=$count;", "$counts=$count;"},
		{"if($row['kind']===$key) { $count++; }", "echo 1;"},
		{"return $counts;", "echo $counts;"},
		{"return $counts;", "return $rows;"},
		{"$counts=[];", "/* retain */ $counts=[];"},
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
	fixed := rewritten(t, strings.ReplaceAll(example, "$counts", "$__custosCounting"))
	if !strings.Contains(fixed, "$__custosCounting_Buckets") {
		t.Fatal("collision")
	}
}

func TestSingleIf(t *testing.T) {
	src := strings.Replace(example, "{ if($row['kind']===$key) { $count++; } }", "if($row['kind']===$key) $count++;", 1)
	rewritten(t, src)
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, args := range []string{
		`array(),array()`, `array(1,1,'1',2,9),array(array('kind'=>1),array('kind'=>'1'),array('kind'=>1),array('kind'=>2))`,
		`array('01',1,'1',1),array(array('kind'=>'01'),array('kind'=>1),array('kind'=>'1'))`,
		`array(null),array(array('kind'=>null))`, `array(1),array(array('other'=>2))`, `array(1),array(array('kind'=>1,'extra'=>array(2)))`,
		`array(),array(array('kind'=>new Observed))`, `array(1),array(array('kind'=>1,'extra'=>new Observed))`,
		`array(true),array(array('kind'=>true))`, `array(1),array(array('kind'=>1),array('kind'=>2,'extra'=>new Observed))`,
	} {
		invocation := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); echo serialize(counted(` + args + `));`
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
	for _, setup := range []string{`$x=1;$keys=array(&$x);$rows=array(array('kind'=>1));`, `$x=1;$keys=array(1);$rows=array(array('kind'=>&$x));`, `$row=array('kind'=>1);$keys=array(1);$rows=array(&$row);`} {
		invocation := setup + `echo serialize(counted($keys,$rows));echo serialize(array($keys,$rows));`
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
