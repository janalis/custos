package repeatedmembershipfilter

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/fixing"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func regionRewrite(t testing.TB, src string) string {
	t.Helper()
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("region.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(src, got)
	}
	out, _ := fixing.Apply([]byte(src), got[0].Fixes[0].Edits())
	parsed := syntax.ParseBest("fixed.php", out, syntax.Options{})
	if len(parsed.Errors) != 0 {
		t.Fatal(string(out), parsed.Errors)
	}
	if again := engine(t, phpversion.PHP80).Analyze(parsed); len(again) > 0 {
		t.Fatal(again)
	}
	return string(out)
}

func TestArrowAndCallableRegions(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items,static function($item)use($hay):bool{return !in_array($item,$hay,true);});}`,
		`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($item,$hay,true));}`,
		`<?php function f(array $items,array $__custosMembership0Items){return array_filter($items,static fn($item):bool=>!in_array($item,$__custosMembership0Items,true));}`,
		`<?php class Finder{function f(array $items,array $hay){$result=[];foreach($items as $key=>$value){if(in_array($value,$hay,true)){$result[]=$value;} $last=$key;}return [$result,$last??null,$value??null];}}`,
		`<?php $f=function(array $items,array $hay){$result=[];foreach($items as $value){if(!in_array($value,$hay,true)){$result[]=$value;}}return $result;};`,
	} {
		regionRewrite(t, src)
	}
}

func TestArrowPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := `<?php function f(array $items,array $hay){echo 'begin';$result=array_filter($items,fn($item)=>in_array($item->getName(),$hay,true));echo 'end';return $result;}`
	fixed := regionRewrite(t, src)
	for _, hay := range []string{`[1,'2']`, `[true,null,[1]]`, `[new Value(9)]`, `$refs`, `[]`} {
		tail := `class Value{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}class Item{function __construct(public $id){}function getName(){echo 'get'.$this->id;return new Value($this->id);}}$v=1;$refs=[&$v];$items=[3=>new Item(1),7=>new Item(2)];echo serialize(f($items,` + hay + `));unset($items,$refs);`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(hay, err, string(before), string(after), fixed)
		}
	}
}

func TestArrowDiagnosticsWithoutFix(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($this->needle($item),$hay,true));}`,
		`<?php function f(array $items,array $hay,$other){return array_filter($items,fn($item)=>in_array($other,$hay,true));}`,
		`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array(change($hay),$hay,true));}`,
	} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}

func BenchmarkArrowCallback(b *testing.B) {
	src := []byte(`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($item,$hay,true));}`)
	e := engine(b, phpversion.PHP80)
	f := syntax.ParseBest("bench.php", src, syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestRegionBoundaries(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items);}`,
		`<?php function f(array $items,array $hay){return array_filter(array:$items,callback:fn($x)=>in_array($x,$hay,true));}`,

		`<?php function f(array $items,array $hay){return array_filter($items,fn($x)=>true);}`,
		`<?php function f(array $items,array $hay){$out=[];foreach($items as $x){if(in_array($x,$hay,true)){$out[]=$x;}$hay=[];}return $out;}`,
	} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items,fn($x)=>in_array(($x=1),$hay,true));}`,

		`<?php function f(array $items,array $hay){return array_filter($items,fn(...$x)=>in_array($x,$hay,true));}`,
	} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
	src := `<?php function f(array $items,array $hay){return array_filter($items,fn($x)=>in_array($x,$hay,true));}`
	if got := engine(t, phpversion.PHP74).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestLegacyMatcherBoundaries(t *testing.T) {
	for _, change := range [][2]string{
		{"array $left", "array &$left"},
		{"array $left", "array ...$left"},
		{"array $left", "array $left=[]"},
		{"array $left", "$left"},
		{"array $left", "iterable $left"},
		{"$result=[];", "echo 1;"},
		{"$result=[];", "sort($left);"},
		{"$result=[];", "$result=1;"},
		{"$result=[];", "$result=[1];"},
		{"return $result;", "echo $result;"},
	} {
		src := strings.ReplaceAll(example, change[0], change[1])
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		engine(t, phpversion.PHP80).Analyze(f)
	}
	f := syntax.ParseBest("a.php", []byte(strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1)), syntax.Options{})
	engine(t, phpversion.PHP80).Analyze(f)
	if !hasDeclare(f) {
		t.Fatal("ticks")
	}
}

func TestComposerCallback(t *testing.T) {
	src, err := os.ReadFile("../../../../.cache/bench/corpora/composer/src/Composer/Autoload/AutoloadGenerator.php")
	if err != nil {
		t.Skip("pinned Composer corpus unavailable")
	}
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("AutoloadGenerator.php", src, syntax.Options{}))
	found := false
	for _, f := range got {
		if strings.Contains(string(src[f.Span.Start:f.Span.End]), "$item[0]->getName(), $filteredDevPackages") {
			found = true
		}
	}
	if !found {
		t.Fatal("Composer package-map filter callback was not detected", got)
	}
}

func TestClosurePHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := `<?php function f(array $items,array $hay){echo 'before';$result=array_filter($items,static function($item)use($hay):bool{return !in_array($item->getName(),$hay,true);});echo 'after';return $result;}`
	fixed := regionRewrite(t, src)
	tail := `class Item{function __construct(public $id){}function getName(){echo 'get'.$this->id;return $this->id;}}echo serialize(f([3=>new Item(1),8=>new Item(2)],[1]));`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after), fixed)
	}
}

func TestFixedLocalListFilter(t *testing.T) {
	src := `<?php function f(array $xs){$out=[];$hay=[1,2];foreach($xs as $x){if(in_array($x,$hay,true)){$out[]=$x;}}return $out;}`
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestCallbackRejectedSignatures(t *testing.T) {
	for _, callback := range []string{
		`fn()=>true`, `fn&($x)=>in_array($x,$hay,true)`, `function&($x)use($hay){return in_array($x,$hay,true);}`,
		`function($x)use($hay){echo 1;return in_array($x,$hay,true);}`,
	} {
		src := `<?php function f(array $xs,array $hay){return array_filter($xs,` + callback + `);}`
		f := syntax.ParseBest("a.php", []byte(src), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(src, f.Errors)
		}
		if got := engine(t, phpversion.PHP80).Analyze(f); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := `<?php function f(array $xs,array $hay,$other){return array_filter($xs,function($x)use($hay,$other){return in_array($x,$hay,true);});}`
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestFixedLocalListCallback(t *testing.T) {
	src := `<?php function f(array $xs){$hay=[1,2];return array_filter($xs,fn($x)=>in_array($x,$hay,true));}`
	if got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestUndefinedImplicitCaptureHasNoFix(t *testing.T) {
	src := `<?php function f(array $xs){/** @var array $hay */return array_filter($xs,fn($x)=>in_array($x,$hay,true));}`
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestDefinedCallbackCaptures(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs,array $source){$hay=array_values($source);return array_filter($xs,fn($x)=>in_array($x,$hay,true));}`,
		`<?php function f(array $xs,array $source){return (function()use($xs,$source){return array_filter($xs,fn($x)=>in_array($x,$source,true));})();}`,
	} {
		regionRewrite(t, src)
	}
	src := `<?php /** @var array $hay */ $result=array_filter([],fn($x)=>in_array($x,$hay,true));`
	got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestCaptureInitializationInvalidated(t *testing.T) {
	for _, before := range []string{`$hay=array_values($xs);unset($hay);`, `eval('unset($hay);');`, `include 'unknown.php';`, `$name='hay';unset($$name);`} {
		src := `<?php function f(array $xs,array $hay){` + before + `/** @var array $hay */return array_filter([],fn($x)=>in_array($x,$hay,true));}`
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestCallbackScopeEffectsHaveNoFix(t *testing.T) {
	for _, needle := range []string{`extract($item)`, `get_defined_vars()`, `compact($item)`, `$item()`, `include $item`} {
		src := `<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array(` + needle + `,$hay,true));}`
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) > 1 || (len(got) == 1 && len(got[0].Fixes) != 0) {
			t.Fatal(src, got)
		}
	}
}

func TestCallbackFactoryFrameIsReleased(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := `<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($item->depth(),$hay,true));}`
	fixed := regionRewrite(t, src)
	tail := `class Item{function depth(){echo "depth".count(debug_backtrace(DEBUG_BACKTRACE_IGNORE_ARGS));return count(debug_backtrace(DEBUG_BACKTRACE_IGNORE_ARGS));}}echo serialize(f([new Item()],[3,4]));`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after), fixed)
	}
}

func TestLineConstantsPreventFilterRewrites(t *testing.T) {
	for _, src := range []string{example + `echo __LINE__;`, `<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array(__LINE__,$hay,true));}`} {
		got := engine(t, phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}
