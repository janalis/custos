package repeatedgroupeddistinctcount

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function distinctGroups(array $keys,array $rows) { $result=[]; foreach($keys as $key) { $unique=[]; foreach($rows as $row) { if($row['kind']===$key && !in_array($row['value'],$unique,true)) { $unique[]=$row['value']; } } $result[$key]=count($unique); } return $result; }`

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
	if New().ID() != "RepeatedGroupedDistinctCount" || len(New().Kinds()) != 1 {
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
		{"$row['kind']===$key", "$row['kind']==$key"},
		{"count($unique)", "count(value:$unique)"},
		{"count($unique)", "count(...$unique)"},
		{"count($unique)", "count(?)"},
		{"count($unique)", "count($rows)"},

		{"&& !in_array($row['value'],$unique,true)", ""},
		{"!in_array($row['value'],$unique,true)", "true"},
		{"!in_array($row['value'],$unique,true)", "+in_array($row['value'],$unique,true)"},
		{"in_array($row['value'],$unique,true)", "unknown($row['value'],$unique,true)"},
		{"in_array($row['value'],$unique,true)", "in_array($row['value'],$unique)"},
		{"in_array($row['value'],$unique,true)", "in_array(needle:$row['value'],haystack:$unique,strict:true)"},
		{"in_array($row['value'],$unique,true)", "in_array(...$row['value'],$unique,true)"},
		{"in_array($row['value'],$unique,true)", "in_array($row['value'],$unique,?)"},
		{"in_array($row['value'],$unique,true)", "in_array($row['value'],$unique,1)"},
		{"in_array($row['value'],$unique,true)", "in_array($row['value'],$unique,false)"},
		{"in_array($row['value'],$unique,true)", "in_array($row['value'],$rows,true)"},
		{"in_array($row['value'],$unique,true)", "in_array($row,$unique,true)"},
		{"in_array($row['value'],$unique,true)", "in_array($row[1],$unique,true)"},
		{"$unique[]=$row['value'];", "$unique[]=$row['other'];"},

		{"function distinctGroups", "function &distinctGroups"},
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
		{"$unique=[];", "echo 1;"},
		{"$unique=[];", "sort($keys);"},
		{"$unique=[];", "$unique=1;"},
		{"$unique=[];", "$unique=[1];"},
		{"$unique=[];", ""},
		{"foreach($rows as $row)", "foreach($rows as &$row)"},
		{"foreach($rows as $row)", "foreach($rows as $i=>$row)"},
		{"foreach($rows as $row)", "foreach($keys as $row)"},
		{"foreach($rows as $row)", "foreach($rows as [$row])"},
		{"if($row['kind']===$key && !in_array($row['value'],$unique,true))", "if(true)"},
		{"if($row['kind']===$key && !in_array($row['value'],$unique,true))", "if($row['kind']==$key)"},
		{"if($row['kind']===$key && !in_array($row['value'],$unique,true)) { $unique[]=$row['value']; }", "echo 1;"},
		{"$row['kind']", "$key['kind']"},
		{"$row['kind']", "$row[1]"},
		{"$unique[]=$row['value'];", "return true;"},
		{"$unique[]=$row['value'];", "$unique+=$row['value'];"},
		{"$unique[]=$row['value'];", "$unique[0]=$row['value'];"},
		{"$unique[]=$row['value'];", "$unique[]=$key['value'];"},
		{"$unique[]=$row['value'];", "$unique[]=$row[1];"},
		{"$unique[]=$row['value'];", "$unique[]=$row['value'];echo 1;"},
		{"$result[$key]=count($unique);", "echo 1;"},
		{"$result[$key]=count($unique);", "sort($rows);"},
		{"$result[$key]=count($unique);", "$result[]=count($unique);"},
		{"$result[$key]=count($unique);", "$result=count($unique);"},
		{"$result[$key]=count($unique);", "$result[$row]=count($unique);"},
		{"count($unique)", "unknown($unique)"},
		{"count($unique)", "min($unique,1)"},
		{"count($unique)", "min(value:$unique)"},
		{"count($unique)", "min(...$unique)"},
		{"count($unique)", "min(?)"},
		{"count($unique)", "min($rows)"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function count($a){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionSingleIfAndStrictTypes(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$result", "$__custosGroupedDistinctSets"))
	if !strings.Contains(fixed, "$__custosGroupedDistinct1Sets") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ if($row['kind']===$key && !in_array($row['value'],$unique,true)) { $unique[]=$row['value']; } }", "if($row['kind']===$key && !in_array($row['value'],$unique,true)) $unique[]=$row['value'];", 1)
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
		`$keys=array();$rows=array();`,
		`$keys=array(1,'1',9,1);$rows=array(array('kind'=>1,'value'=>1),array('kind'=>1,'value'=>'1'),array('kind'=>1,'value'=>1),array('kind'=>'1','value'=>1));`,
		`$keys=array(1,'1');$rows=array(array('kind'=>1,'value'=>1),array('kind'=>1,'value'=>'1'),array('kind'=>'1','value'=>1));`,
		`$keys=array('01',1);$rows=array(array('kind'=>'01','value'=>'01'),array('kind'=>'01','value'=>1));`,
		`$keys=array(1);$rows=array(array('kind'=>1,'value'=>PHP_INT_MIN),array('kind'=>1,'value'=>PHP_INT_MAX));`,
		`$keys=array(1);$rows=array();`,
		`$keys=array(1);$rows=array(array('kind'=>1,'value'=>true),array('kind'=>1,'value'=>1));`,
		`$keys=array(null);$rows=array(array('kind'=>null,'value'=>null));`,
		`$keys=array(1);$rows=array(array('kind'=>1,'value'=>1.5));`,
		`$keys=array(1);$rows=array(array('kind'=>1));`,
		`$keys=array(1);$rows=array(array('kind'=>1,'value'=>new Observed));`,
		`$keys=array(1);$rows=array(array('kind'=>1,'value'=>2,'extra'=>new Observed));`,
		`$x=1;$keys=array(&$x);$rows=array(array('kind'=>1,'value'=>2));`,
		`$x=2;$keys=array(1);$rows=array(array('kind'=>1,'value'=>&$x));`,
		`$row=array('kind'=>1,'value'=>2);$keys=array(1);$rows=array(&$row);`,
	} {
		invocation := `class Observed {function __destruct(){echo 'destroy';}}error_reporting(0);` + setup + `$out=distinctGroups($keys,$rows);echo serialize(array($out,key($out),current($out)));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %s %v", setup, before, err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invocation).CombinedOutput()
		if err != nil {
			t.Fatalf("fixed %s: %s %v", setup, after, err)
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", setup, before, after)
		}
	}
	program := strings.TrimPrefix(strings.Replace(example, "function distinctGroups(", "function beforeDistinct(", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function distinctGroups(", "function afterDistinct(", 1), "<?php ") + `mt_srand(182);for($n=0;$n<40;$n++){for($sample=0;$sample<10;$sample++){$keys=array();$rows=array();for($i=0;$i<8;$i++){$v=mt_rand(0,4);$keys[]=mt_rand(0,1)?$v:(string)$v;}for($i=0;$i<$n;$i++){$g=mt_rand(0,3);$v=mt_rand(0,3);$rows[]=array('kind'=>mt_rand(0,1)?$g:(string)$g,'value'=>mt_rand(0,1)?$v:(string)$v);}if(beforeDistinct($keys,$rows)!==afterDistinct($keys,$rows)){exit(1);}}}echo 'ok';`
	out, err := exec.Command(php, "-r", program).CombinedOutput()
	if err != nil || string(out) != "ok" {
		t.Fatalf("random grouped distinct %v %s", err, out)
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosGroupedDistinct")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Sets=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosGroupedDistinct5000" {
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
