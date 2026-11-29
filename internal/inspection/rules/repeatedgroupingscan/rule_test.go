package repeatedgroupingscan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

const example = `<?php function grouped(array $keys,array $rows) { $groups=[]; foreach($keys as $key) { foreach($rows as $row) { if($row['kind']===$key) { $groups[$key][]=$row; } } } return $groups; }`

func engine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAlgorithm(t *testing.T) {
	e := engine(t)
	if New().ID() != "RepeatedGroupingScan" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	f := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	got := e.Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 || !got[0].Fixes[0].Risky {
		t.Fatal(got)
	}
	edit := got[0].Fixes[0].Edits()[0]
	fixed := example[:edit.Span.Start] + edit.NewText + example[edit.Span.End:]
	parsed := syntax.ParseBest("a.php", []byte(fixed), syntax.Options{})
	if len(parsed.Errors) != 0 || len(e.Analyze(parsed)) != 0 {
		t.Fatalf("bad fix: %s %v", fixed, parsed.Errors)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"$groups[$key][]=$row;", "$groups[$key][]=$row; echo 1;"},
		{"if($row['kind']===$key) { $groups[$key][]=$row; }", "echo 1;"},
		{"function grouped", "function &grouped"},
		{"array $keys", "array &$keys"},
		{"array $keys", "array ...$keys"},
		{"array $keys", "array $keys=[]"},
		{"$groups=[];", "echo 1;"},
		{"$groups=[];", "sort($keys);"},
		{"$groups=[];", "$groups=1;"},
		{"$groups=[];", "$groups=[1];"},
		{"$groups=[];", "$groups[0]=[];"},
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
		{"$groups[$key][]=$row;", "return $row;"},
		{"$groups[$key][]=$row;", "sort($row);"},
		{"$groups[$key][]=$row;", "$groups[$key][]=$key;"},
		{"$groups[$key][]=$row;", "$groups[$key][0]=$row;"},
		{"$groups[$key][]=$row;", "$groups[]=$row;"},
		{"$groups[$key][]=$row;", "$groups[$row][]=$row;"},
		{"return $groups;", "echo $groups;"},
		{"return $groups;", "return $rows;"},
		{"$groups=[];", "/* retain */ $groups=[];"},
		{"$key", "$_GET"},
	}
	e := engine(t)
	for _, change := range changes {
		src := strings.ReplaceAll(example, change[0], change[1])
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatalf("invalid test %s: %v", src, f.Errors)
		}
		if got := e.Analyze(f); len(got) != 0 {
			t.Errorf("reported %s", src)
		}
	}
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src)
		}
	}
}

func TestNameCollisionAndSingleStatements(t *testing.T) {
	src := strings.ReplaceAll(example, "$groups", "$__custosGrouping")
	src = strings.Replace(src, "{ if($row['kind']===$key) { $", "if($row['kind']===$key) { $", 1)
	src = strings.Replace(src, "; } } } return", "; } } return", 1)
	e := engine(t)
	got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 {
		t.Fatal(src)
	}
	if !strings.Contains(got[0].Fixes[0].Edits()[0].NewText, "$__custosGrouping_Buckets") {
		t.Fatal("collision")
	}
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	e := engine(t)
	got := e.Analyze(syntax.ParseBest("a.php", []byte(example), syntax.Options{}))
	edit := got[0].Fixes[0].Edits()[0]
	fixed := example[:edit.Span.Start] + edit.NewText + example[edit.Span.End:]
	for _, args := range []string{
		`array(),array()`, `array(1,1,'1',2),array(array('kind'=>1),array('kind'=>'1'),array('kind'=>1),array('kind'=>2))`,
		`array('01',1,'1'),array(array('kind'=>'01'),array('kind'=>1),array('kind'=>'1'))`,
		`array(null),array(array('kind'=>null))`, `array(1),array(array('other'=>2))`, `array(1),array(array('kind'=>1,'extra'=>array(2)))`,
		`array(),array(array('kind'=>new Observed))`, `array(1),array(array('kind'=>1,'extra'=>new Observed))`,
		`array(true),array(array('kind'=>true))`, `array(1),array(array('kind'=>1),array('kind'=>2,'extra'=>new Observed))`,
	} {
		invocation := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); echo serialize(grouped(` + args + `));`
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
}

func BenchmarkAlgorithm(b *testing.B) {
	e := engine(b)
	f := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Analyze(f)
	}
}
