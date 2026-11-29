package repeatedvaluefrequencyscan

import (
	"os/exec"
	"strconv"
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
	if New().ID() != "RepeatedValueFrequencyScan" || len(New().Kinds()) != 1 {
		t.Fatal("contract")
	}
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

func TestCollisionSingleIfAndStrictTypes(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$result", "$__custosFrequencyCounts"))
	if !strings.Contains(fixed, "$__custosFrequency1Counts") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ if($value===$query) { $rank++; } }", "if($value===$query) $rank++;", 1)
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
		`$values=array();$queries=array();`, `$values=array(1);$queries=array(0,1,2);`, `$values=array(1,2,3);$queries=array(2);`,
		`$values=array(2,1,2,4);$queries=array(2,2,3,4,0,9);`, `$values=array(PHP_INT_MAX,PHP_INT_MIN,0);$queries=array(PHP_INT_MIN,0,PHP_INT_MAX);`,
		`$values=array('1',2);$queries=array(1,2);`, `$values=array(1,true);$queries=array(1,2);`, `$values=array(1.5,2);$queries=array(1,2);`,
		`$values=array(1,2);$queries=array('1',2);`, `$values=array(1,2);$queries=array(1,new Observed);`,
		`$x=1;$values=array(&$x,2);$queries=array(1,2);`, `$x=1;$values=array(1,2);$queries=array(&$x,2);`,
		`$values=array('a'=>2,7=>1);$queries=array('z'=>2,8=>1,9=>3);next($values);next($queries);`,
	} {
		invoke := `class Observed {function __destruct(){echo 'destroy';}} error_reporting(0); ` + setup + `$out=ranks($values,$queries);echo serialize(array($out,key($out),current($out),$values,$queries));`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(example, "<?php ")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("original %s: %s %v", setup, before, err)
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+invoke).CombinedOutput()
		if err != nil {
			t.Fatalf("fixed %s: %s %v", setup, after, err)
		}
		if string(before) != string(after) {
			t.Errorf("%s: %s != %s", setup, before, after)
		}
	}
	program := strings.TrimPrefix(strings.Replace(example, "function ranks(", "function beforeRank(", 1), "<?php ") + strings.TrimPrefix(strings.Replace(fixed, "function ranks(", "function afterRank(", 1), "<?php ") + `mt_srand(174);for($n=0;$n<30;$n++){for($q=0;$q<40;$q++){$values=array();$queries=array();for($i=0;$i<$n;$i++){$values[]=mt_rand(-8,8);}for($i=0;$i<$q;$i++){$queries[]=mt_rand(-9,9);}if(beforeRank($values,$queries)!==afterRank($values,$queries)){exit(1);}}}echo 'ok';`
	out, err := exec.Command(php, "-r", program).CombinedOutput()
	if err != nil || string(out) != "ok" {
		t.Fatalf("random ranks %v %s", err, out)
	}
}

func TestMemoAndManyNames(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php function f(){")
	for i := 0; i < 5000; i++ {
		src.WriteString("$__custosFrequency")
		if i > 0 {
			src.WriteString(strconv.Itoa(i))
		}
		src.WriteString("Counts=1;")
	}
	src.WriteString("}")
	file := syntax.ParseBest("a.php", []byte(src.String()), syntax.Options{})
	if got := freshPrefix(file.Stmts[0].(*syntax.Function)); got != "$__custosFrequency5000" {
		t.Fatal(got)
	}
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
