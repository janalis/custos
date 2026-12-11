package repeatedvaluefrequencyscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function ranks(array $values,array $queries) { $result=[]; foreach($queries as $query) { $rank=0; foreach($values as $value) { if($value===$query) { $rank++; } } $result[]=$rank; } return $result; }`

func engine(t testing.TB, v phpversion.Version) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: v, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedValueFrequencyScan" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	for _, v := range []phpversion.Version{phpversion.PHP74, phpversion.PHP80} {
		got := engine(t, v).Analyze(syntax.ParseBest("a.php", []byte(example), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) > 0 {
			t.Fatal(got)
		}
	}
	src := strings.Replace(example, "{ if($value===$query) { $rank++; } }", "if($value===$query) $rank++;", 1)
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestRejectedShapes(t *testing.T) {
	changes := [][2]string{
		{"function ranks", "function &ranks"},
		{"array $values", "array &$values"},
		{"array $values", "array ...$values"},
		{"array $values", "array $values=[]"},
		{"array $values", "$values"},
		{"array $values", "iterable $values"},
		{"$result=[];", "echo 1;"},
		{"$result=[];", "sort($values);"},
		{"$result=[];", "$result=1;"},
		{"$result=[];", "$result=[1];"},
		{"$result=[];", "$result[0]=[];"},
		{"$result=[];", "/* retain */ $result=[];"},
		{"foreach($queries as $query)", "foreach($queries as &$query)"},
		{"foreach($queries as $query)", "foreach($queries as $key=>$query)"},
		{"foreach($queries as $query)", "foreach($values as $query)"},
		{"foreach($queries as $query)", "foreach($queries as [$query])"},
		{"foreach($queries as $query)", "foreach($queries as $result)"},
		{"$rank=0;", "echo 1;"},
		{"$rank=0;", "sort($values);"},
		{"$rank=0;", "$rank=1;"},
		{"$rank=0;", "$rank='0';"},
		{"$rank=0;", ""},
		{"foreach($values as $value)", "foreach($values as &$value)"},
		{"foreach($values as $value)", "foreach($values as $key=>$value)"},
		{"foreach($values as $value)", "foreach($queries as $value)"},
		{"foreach($values as $value)", "foreach($values as [$value])"},
		{"if($value===$query)", "if(true)"},
		{"if($value===$query)", "if($value<=$query)"},
		{"if($value===$query)", "if($query<$value)"},
		{"if($value===$query)", "if($value===$values)"},
		{"if($value===$query) { $rank++; }", "echo 1;"},
		{"$rank++;", "return true;"},
		{"$rank++;", "$rank--;"},
		{"$rank++;", "$rank+=1;"},
		{"$rank++;", "$value++;"},
		{"$rank++;", "$rank++;echo 1;"},
		{"$result[]=$rank;", "echo 1;"},
		{"$result[]=$rank;", "sort($values);"},
		{"$result[]=$rank;", "$result[0]=$rank;"},
		{"$result[]=$rank;", "$result=$rank;"},
		{"$result[]=$rank;", "$result[]=$query;"},
		{"return $result;", "echo $result;"},
		{"return $result;", "return $values;"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestMemo(t *testing.T) {
	file := syntax.ParseBest("a.php", []byte(example), syntax.Options{})
	first, second := hasObservableSource(file), hasObservableSource(file)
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
