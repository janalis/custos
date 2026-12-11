package repeatedgroupedsum

import (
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

func reported(t testing.TB, src string) {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestAlgorithm(t *testing.T) {
	if New().ID() != "RepeatedGroupedSum" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
	for _, v := range []phpversion.Version{phpversion.PHP53, phpversion.PHP74, phpversion.PHP80} {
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
		{"if($row['kind']===$key)", "if('a'===$row['kind'])"},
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

func TestSingleIf(t *testing.T) {
	src := strings.Replace(example, "{ if($row['kind']===$key) { $total+=$row['amount']; } }", "if($row['kind']===$key) $total+=$row['amount'];", 1)
	reported(t, src)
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

func TestTicksMemoAndStrictTypes(t *testing.T) {
	reported(t, strings.Replace(example, "<?php ", "<?php declare(strict_types=1); ", 1))
	file := syntax.ParseBest("a.php", []byte("<?php declare(strict_types=1);"), syntax.Options{})
	first, second := hasTicks(file), hasTicks(file)
	if first || second {
		t.Fatal("strict_types is not ticks")
	}
}
