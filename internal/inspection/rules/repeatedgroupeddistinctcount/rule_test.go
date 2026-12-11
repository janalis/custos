package repeatedgroupeddistinctcount

import (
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

func detected(t testing.TB, v phpversion.Version, src string) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedGroupedDistinctCount" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, v := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		detected(t, v, example)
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
		{"$row['kind']===$key &&", "$row['kind']===$unique &&"},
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

func TestSingleIfAndStrictTypes(t *testing.T) {
	src := strings.Replace(example, "{ if($row['kind']===$key && !in_array($row['value'],$unique,true)) { $unique[]=$row['value']; } }", "if($row['kind']===$key && !in_array($row['value'],$unique,true)) $unique[]=$row['value'];", 1)
	detected(t, phpversion.PHP80, src)
	detected(t, phpversion.PHP80, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
}

func TestTicksMemo(t *testing.T) {
	file := syntax.ParseBest("a.php", []byte("<?php function f(){}"), syntax.Options{})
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
