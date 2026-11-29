package repeatedgroupedextremum

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function extrema(array $keys,array $rows) { $result=[]; foreach($keys as $key) { $matches=[]; foreach($rows as $row) { if($row['kind']===$key) { $matches[]=$row['amount']; } } $result[$key]=min($matches); } return $result; }`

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
	if New().ID() != "RepeatedGroupedExtremum" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, maximum := range []bool{false, true} {
		src := example
		if maximum {
			src = strings.Replace(src, "min($matches)", "max($matches)", 1)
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
		{"function extrema", "function &extrema"},
		{"array $keys", "array &$keys"},
		{"array $keys", "array ...$keys"},
		{"array $keys", "array $keys=[]"},
		{"array $keys", "$keys"},
		{"array $keys", "iterable $keys"},
		{"$result=[];", "echo 1;"},
		{"$result=[];", "sort($keys);"},
		{"$result=[];", "$result=1;"},
		{"$result=[];", "$result=[1];"},
		{"$result=[];", "$result[0]=[];"},
		{"$result=[];", "/* retain */ $result=[];"},
		{"foreach($keys as $key)", "foreach($keys as &$key)"},
		{"foreach($keys as $key)", "foreach($keys as $i=>$key)"},
		{"foreach($keys as $key)", "foreach($rows as $key)"},
		{"foreach($keys as $key)", "foreach($keys as [$key])"},
		{"foreach($keys as $key)", "foreach($keys as $result)"},
		{"$matches=[];", "echo 1;"},
		{"$matches=[];", "sort($keys);"},
		{"$matches=[];", "$matches=1;"},
		{"$matches=[];", "$matches=[1];"},
		{"$matches=[];", ""},
		{"foreach($rows as $row)", "foreach($rows as &$row)"},
		{"foreach($rows as $row)", "foreach($rows as $i=>$row)"},
		{"foreach($rows as $row)", "foreach($keys as $row)"},
		{"foreach($rows as $row)", "foreach($rows as [$row])"},
		{"if($row['kind']===$key)", "if(true)"},
		{"if($row['kind']===$key)", "if($row['kind']==$key)"},
		{"if($row['kind']===$key) { $matches[]=$row['amount']; }", "echo 1;"},
		{"$row['kind']", "$key['kind']"},
		{"$row['kind']", "$row[1]"},
		{"$matches[]=$row['amount'];", "return true;"},
		{"$matches[]=$row['amount'];", "$matches+=$row['amount'];"},
		{"$matches[]=$row['amount'];", "$matches[0]=$row['amount'];"},
		{"$matches[]=$row['amount'];", "$matches[]=$key['amount'];"},
		{"$matches[]=$row['amount'];", "$matches[]=$row[1];"},
		{"$matches[]=$row['amount'];", "$matches[]=$row['amount'];echo 1;"},
		{"$result[$key]=min($matches);", "echo 1;"},
		{"$result[$key]=min($matches);", "sort($rows);"},
		{"$result[$key]=min($matches);", "$result[]=min($matches);"},
		{"$result[$key]=min($matches);", "$result=min($matches);"},
		{"$result[$key]=min($matches);", "$result[$row]=min($matches);"},
		{"min($matches)", "unknown($matches)"},
		{"min($matches)", "min($matches,1)"},
		{"min($matches)", "min(value:$matches)"},
		{"min($matches)", "min(...$matches)"},
		{"min($matches)", "min(?)"},
		{"min($matches)", "min($rows)"},
		{"return $result;", "echo $result;"},
		{"return $result;", "return $rows;"},
		{"$result", "$_GET"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function min($a){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionSingleIfAndStrictTypes(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$result", "$__custosGroupedExtremumBuckets"))
	if !strings.Contains(fixed, "$__custosGroupedExtremum1Buckets") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ if($row['kind']===$key) { $matches[]=$row['amount']; } }", "if($row['kind']===$key) $matches[]=$row['amount'];", 1)
	rewritten(t, src)
	rewritten(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	for _, maximum := range []bool{false, true} {
		src := example
		if maximum {
			src = strings.Replace(src, "min($matches)", "max($matches)", 1)
		}
		fixed := rewritten(t, src)
		for _, setup := range []string{
			`$keys=array();$rows=array();`, `$keys=array(1,'1',1);$rows=array(array('kind'=>1,'amount'=>-3),array('kind'=>'1','amount'=>2),array('kind'=>1,'amount'=>7));`,
			`$keys=array(1,9);$rows=array(array('kind'=>1,'amount'=>0));`, `$keys=array(1);$rows=array();`,
			`$keys=array(1);$rows=array(array('kind'=>1,'amount'=>PHP_INT_MAX),array('kind'=>1,'amount'=>PHP_INT_MIN));`,
			`$keys=array(null);$rows=array(array('kind'=>null,'amount'=>1));`, `$keys=array(1);$rows=array(array('kind'=>1,'amount'=>'2'));`,
			`$keys=array(1);$rows=array(array('kind'=>1,'amount'=>1.5));`, `$keys=array(1);$rows=array(array('kind'=>1));`,
			`$keys=array(1);$rows=array(array('kind'=>1,'amount'=>2,'extra'=>new Observed));`, `$keys=array();$rows=array(array('kind'=>new Observed));`,
			`$x=1;$keys=array(&$x);$rows=array(array('kind'=>1,'amount'=>2));`, `$x=2;$keys=array(1);$rows=array(array('kind'=>1,'amount'=>&$x));`,
			`$row=array('kind'=>1,'amount'=>2);$keys=array(1);$rows=array(&$row);`,
		} {
			invoke := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); ` + setup + `try{$out=extrema($keys,$rows);echo serialize(array($out,key($out),current($out)));}catch(Throwable $e){echo get_class($e).':'.$e->getMessage();}`
			before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("original %s: %s %v", setup, before, err)
			}
			after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
			if err != nil {
				t.Fatalf("fixed %s: %s %v", setup, after, err)
			}
			if string(before) != string(after) {
				t.Errorf("maximum%v %s: %s != %s", maximum, setup, before, after)
			}
		}
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosGroupedExtremum")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Buckets=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosGroupedExtremum5000" {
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
