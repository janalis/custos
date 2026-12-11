package repeatedgroupingscan

import (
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
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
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
		{"if($row['kind']===$key)", "if('a'===$row['kind'])"},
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

func TestSingleStatements(t *testing.T) {
	src := strings.Replace(example, "{ if($row['kind']===$key) { $", "if($row['kind']===$key) { $", 1)
	src = strings.Replace(src, "; } } } return", "; } } return", 1)
	if got := engine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(src)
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
