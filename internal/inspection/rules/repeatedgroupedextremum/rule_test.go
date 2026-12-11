package repeatedgroupedextremum

import (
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

func reported(t testing.TB, src string, v phpversion.Version) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedGroupedExtremum" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	New().(interface{ Semantic() }).Semantic()
	for _, src := range []string{example, strings.Replace(example, "min($matches)", "max($matches)", 1)} {
		reported(t, src, phpversion.PHP80)
		reported(t, src, phpversion.PHP74)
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
		{"if($row['kind']===$key)", "if('a'===$row['kind'])"},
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

func TestSingleIfAndStrictTypes(t *testing.T) {
	reported(t, strings.Replace(example, "{ if($row['kind']===$key) { $matches[]=$row['amount']; } }", "if($row['kind']===$key) $matches[]=$row['amount'];", 1), phpversion.PHP80)
	reported(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1), phpversion.PHP80)
}

func TestTicksMemo(t *testing.T) {
	file := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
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
