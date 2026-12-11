package repeatedcountingscan

import (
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

func detected(t testing.TB, v phpversion.Version, src string) {
	t.Helper()
	got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedCountingScan" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	for _, v := range []phpversion.Version{phpversion.PHP53, phpversion.PHP74, phpversion.PHP80} {
		detected(t, v, example)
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
		{"if($row['kind']===$key)", "if($row['kind']===$count)"},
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

func TestSingleIf(t *testing.T) {
	src := strings.Replace(example, "{ if($row['kind']===$key) { $count++; } }", "if($row['kind']===$key) $count++;", 1)
	detected(t, phpversion.PHP80, src)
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
