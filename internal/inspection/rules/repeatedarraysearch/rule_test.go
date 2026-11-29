package repeatedarraysearch

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const example = `<?php function positions(array $needles,array $haystack) { $result=[]; foreach($needles as $needle) { $result[]=array_search($needle,$haystack,true); } return $result; }`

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
	if New().ID() != "RepeatedArraySearch" || len(New().Kinds()) != 1 {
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
		{"function positions", "function &positions"},
		{"array $needles", "array &$needles"},
		{"array $needles", "array ...$needles"},
		{"array $needles", "array $needles=[]"},
		{"array $needles", "$needles"},
		{"array $needles", "iterable $needles"},
		{"$result=[];", "echo 1;"},
		{"$result=[];", "sort($needles);"},
		{"$result=[];", "$result=1;"},
		{"$result=[];", "$result=[1];"},
		{"$result=[];", "$result[0]=[];"},
		{"$result=[];", "/* retain */ $result=[];"},
		{"foreach($needles as $needle)", "foreach($needles as &$needle)"},
		{"foreach($needles as $needle)", "foreach($needles as $key=>$needle)"},
		{"foreach($needles as $needle)", "foreach($haystack as $needle)"},
		{"foreach($needles as $needle)", "foreach($needles as [$needle])"},
		{"foreach($needles as $needle)", "foreach($needles as $result)"},
		{"array_search($needle,$haystack,true)", "unknown($needle,$haystack,true)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack)"},
		{"array_search($needle,$haystack,true)", "array_search(needle:$needle,haystack:$haystack,strict:true)"},
		{"array_search($needle,$haystack,true)", "array_search(...$needle,$haystack,true)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack,?)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack,1)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$haystack,false)"},
		{"array_search($needle,$haystack,true)", "array_search($needle,$needles,true)"},
		{"array_search($needle,$haystack,true)", "array_search(1,$haystack,true)"},
		{"$result[]=array_search($needle,$haystack,true);", "return 1;"},
		{"$result[]=array_search($needle,$haystack,true);", "$result[1]=array_search($needle,$haystack,true);"},
		{"$result[]=array_search($needle,$haystack,true);", "$result=array_search($needle,$haystack,true);"},
		{"$result[]=array_search($needle,$haystack,true);", "$result[]=array_search($needle,$haystack,true);echo 1;"},
		{"return $result;", "echo $result;"},
		{"return $result;", "return $needles;"},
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
	for _, src := range []string{`<?php function f() {}`, strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1), strings.Replace(example, "<?php ", "<?php namespace Other; function array_search($a,$b,$c){return false;} ", 1)} {
		if got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) > 0 {
			t.Fatal(src)
		}
	}
}

func TestCollisionAndSingleStatement(t *testing.T) {
	fixed := rewritten(t, strings.ReplaceAll(example, "$result", "$__custosArraySearchIndex"))
	if !strings.Contains(fixed, "$__custosArraySearch1Index") {
		t.Fatal("collision")
	}
	src := strings.Replace(example, "{ $result[]=array_search($needle,$haystack,true); }", "$result[]=array_search($needle,$haystack,true);", 1)
	rewritten(t, src)
}

func TestPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	fixed := rewritten(t, example)
	for _, setup := range []string{
		`$needles=array();$haystack=array();`, `$needles=array(1,'1',2,'2',9,1);$haystack=array(1,'1',2,'2',1);`,
		`$needles=array(1,2,3);$haystack=array(''=>1,0=>2,'last'=>3,'again'=>1);`,
		`$needles=array('01',1,'1');$haystack=array('zero'=>'01',9=>1,11=>'1');`,
		`$needles=array(true,null);$haystack=array(true,null);`, `$needles=array(1.5);$haystack=array(1.5);`,
		`$needles=array(array(1));$haystack=array(array(1));`, `$o=new Observed;$needles=array($o);$haystack=array($o);`,
		`$needles=array(1);$haystack=array(1,new Observed);`, `$needles=array();$haystack=array(new Observed);`,
		`$x=1;$needles=array(&$x);$haystack=array(1);`, `$x=1;$needles=array(1);$haystack=array(&$x,1);`,
		`$needles=array(2,1);$haystack=array(1,2,3);next($needles);next($haystack);`,
	} {
		invoke := `class Observed {function __destruct(){echo 'destroy';}} ` + setup + `$out=positions($needles,$haystack);echo serialize(array($out,key($out),current($out)));`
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

func collisionFunction(count int) *syntax.Function {
	var source strings.Builder
	source.WriteString("<?php function f() {")
	for i := 0; i < count; i++ {
		source.WriteString("$__custosArraySearch")
		if i > 0 {
			source.WriteString(strconv.Itoa(i))
		}
		source.WriteString("Index = 1;")
	}
	source.WriteString("}")
	file := syntax.ParseBest("collisions.php", []byte(source.String()), syntax.Options{})
	return file.Stmts[0].(*syntax.Function)
}

func TestFreshPrefixManyOccupiedNames(t *testing.T) {
	const count = 5000
	fn := collisionFunction(count)
	if prefix := freshPrefix(fn); prefix != "$__custosArraySearch5000" {
		t.Fatal(prefix)
	}
}

func TestDeclareCheckIsMemoized(t *testing.T) {
	for _, source := range []string{"<?php function f() {}", "<?php declare(ticks=1); function f() {}"} {
		file := syntax.ParseBest("a.php", []byte(source), syntax.Options{})
		want := strings.Contains(source, "declare")
		first, second := hasDeclare(file), hasDeclare(file)
		if first != want || second != want {
			t.Fatal(source)
		}
	}
}

func BenchmarkFreshPrefixCollisions(b *testing.B) {
	fn := collisionFunction(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		freshPrefix(fn)
	}
}
