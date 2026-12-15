package repeatedmembershipfilter

import (
	"os"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestArrowAndCallableRegions(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items,static function($item)use($hay):bool{return !in_array($item,$hay,true);});}`,
		`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($item,$hay,true));}`,
		`<?php function f(array $items,array $__custosMembership0Items){return array_filter($items,static fn($item):bool=>!in_array($item,$__custosMembership0Items,true));}`,
		`<?php class Finder{function f(array $items,array $hay){$result=[];foreach($items as $key=>$value){if(in_array($value,$hay,true)){$result[]=$value;} $last=$key;}return [$result,$last??null,$value??null];}}`,
		`<?php $f=function(array $items,array $hay){$result=[];foreach($items as $value){if(!in_array($value,$hay,true)){$result[]=$value;}}return $result;};`,
	} {
		reported(t, phpversion.PHP80, src)
	}
}

func TestArrowDiagnosticsWithoutFix(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($this->needle($item),$hay,true));}`,
		`<?php function f(array $items,array $hay,$other){return array_filter($items,fn($item)=>in_array($other,$hay,true));}`,
		`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array(change($hay),$hay,true));}`,
	} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}

func BenchmarkArrowCallback(b *testing.B) {
	src := []byte(`<?php function f(array $items,array $hay){return array_filter($items,fn($item)=>in_array($item,$hay,true));}`)
	e := ruletest.Engine(b, New(), phpversion.PHP80)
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
		`<?php function f(array $items,array $hay){return array_filter($items,fn($x)=>in_array($x,$hay));}`,
		`<?php function f(array $items,array $hay,bool $on){$out=[];if($on){foreach($items as $x){if(in_array($x,$hay,true)){$out[]=$x;}}}return $out;}`,
		`<?php function f(array $items,array $hay){$out=[];foreach($items as $x){if(in_array($x,$hay,true)){$out[]=$x;}$hay=[];}return $out;}`,
	} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	for _, src := range []string{
		`<?php function f(array $items,array $hay){return array_filter($items,fn($x)=>in_array(($x=1),$hay,true));}`,

		`<?php function f(array $items,array $hay){return array_filter($items,fn(...$x)=>in_array($x,$hay,true));}`,
	} {
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
	src := `<?php function f(array $items,array $hay){return array_filter($items,fn($x)=>in_array($x,$hay,true));}`
	if got := ruletest.Engine(t, New(), phpversion.PHP74).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 1 || len(got[0].Fixes) != 0 {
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
		ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f)
	}
	f := syntax.ParseBest("a.php", []byte(strings.Replace(example, "<?php ", "<?php declare(ticks=1); ", 1)), syntax.Options{})
	ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f)
	if !astquery.DeclaresTicks(f) {
		t.Fatal("ticks")
	}
}

func TestComposerCallback(t *testing.T) {
	src, err := os.ReadFile("../../../../.cache/bench/corpora/composer/src/Composer/Autoload/AutoloadGenerator.php")
	if err != nil {
		t.Skip("pinned Composer corpus unavailable")
	}
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("AutoloadGenerator.php", src, syntax.Options{}))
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

func TestFixedLocalListFilter(t *testing.T) {
	src := `<?php function f(array $xs){$out=[];$hay=[1,2];foreach($xs as $x){if(in_array($x,$hay,true)){$out[]=$x;}}return $out;}`
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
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
		if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
	src := `<?php function f(array $xs,array $hay,$other){return array_filter($xs,function($x)use($hay,$other){return in_array($x,$hay,true);});}`
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestFixedLocalListCallback(t *testing.T) {
	src := `<?php function f(array $xs){$hay=[1,2];return array_filter($xs,fn($x)=>in_array($x,$hay,true));}`
	if got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestUndefinedImplicitCaptureHasNoFix(t *testing.T) {
	src := `<?php function f(array $xs){/** @var array $hay */return array_filter($xs,fn($x)=>in_array($x,$hay,true));}`
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestDefinedCallbackCaptures(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs,array $source){$hay=array_values($source);return array_filter($xs,fn($x)=>in_array($x,$hay,true));}`,
		`<?php function f(array $xs,array $source){return (function()use($xs,$source){return array_filter($xs,fn($x)=>in_array($x,$source,true));})();}`,
	} {
		reported(t, phpversion.PHP80, src)
	}
	src := `<?php /** @var array $hay */ $result=array_filter([],fn($x)=>in_array($x,$hay,true));`
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestCaptureInitializationInvalidated(t *testing.T) {
	for _, before := range []string{`$hay=array_values($xs);unset($hay);`, `eval('unset($hay);');`, `include 'unknown.php';`, `$name='hay';unset($$name);`} {
		src := `<?php function f(array $xs,array $hay){` + before + `/** @var array $hay */return array_filter([],fn($x)=>in_array($x,$hay,true));}`
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatal(src, got)
		}
	}
}
