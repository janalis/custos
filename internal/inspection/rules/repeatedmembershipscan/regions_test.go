package repeatedmembershipscan

import (
	"os"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func regionEngine(t testing.TB) *analysis.Engine {
	t.Helper()
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func regionDetected(t testing.TB, src string) {
	t.Helper()
	got := regionEngine(t).Analyze(syntax.ParseBest("region.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(src, got)
	}
}

func TestCallableRegions(t *testing.T) {
	for _, src := range []string{
		`<?php class Finder {function f(array $xs,array $hay){$out=[];foreach($xs as $key=>$x){if(in_array($x,$hay,true)){$out[]=$key;} $last=$x;} return [$out,$last??null];}}`,
		`<?php $f=function(array $xs,array $hay){$out=[];foreach($xs as $x){if(!in_array($x,$hay,true)){$out[$x]=$x;}}return [$out,$x??null];};`,
		`<?php function f(array $xs,array $hay){$__custosMembership0State=7;$out=[];foreach($xs as $x){if(in_array($x,$hay,true)){$out[$x]=$x;}}return $out;}`,
	} {
		regionDetected(t, src)
	}
}

func TestComposerMembership(t *testing.T) {
	src, err := os.ReadFile("../../../../.cache/bench/corpora/composer/src/Composer/Autoload/AutoloadGenerator.php")
	if err != nil {
		t.Skip("pinned Composer corpus unavailable")
	}
	got := regionEngine(t).Analyze(syntax.ParseBest("AutoloadGenerator.php", src, syntax.Options{}))
	found := false
	for _, f := range got {
		if strings.Contains(string(src[f.Span.Start:f.Span.End]), "$package->getName(), $devPackageNames") {
			found = true
		}
	}
	if !found {
		t.Fatal("Composer platform-check method membership was not detected", got)
	}
}

func BenchmarkCallableRegion(b *testing.B) {
	src := []byte(`<?php class F {function f(array $xs,array $hay){$out=[];foreach($xs as $x){if(in_array($x,$hay,true)){$out[$x]=$x;}}return $out;}}`)
	e := regionEngine(b)
	f := syntax.ParseBest("bench.php", src, syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		e.Analyze(f)
	}
}

func TestGeneralPredicateShapes(t *testing.T) {
	base := `<?php function f(array $xs,array $hay){foreach($xs as $x){if(in_array($x,$hay,true)){return true;}}return false;}`
	for _, change := range [][2]string{
		{"if(in_array($x,$hay,true)){return true;}", "echo in_array($x,$hay,true);"},
		{"if(in_array($x,$hay,true))", "if(!in_array($x,$hay,true))"},
		{"return true;", "echo 1;"},
		{"return true;", "return;"},
		{"$x,$hay", "1,$hay"},
		{"return true;}", "return true;}else{return false;}"},
	} {
		regionDetected(t, strings.Replace(base, change[0], change[1], 1))
	}
	for _, src := range []string{
		`<?php function f(array $xs,array $hay){foreach($xs as $x){echo in_array($x,$hay,true);$hay=[];}}`,
		`<?php function f(array $xs,array $hay){$alias=&$hay;foreach($xs as $x){$alias=[];echo in_array($x,$hay,true);}}`,
	} {
		if got := regionEngine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestFilterOwnsAppendPredicate(t *testing.T) {
	src := `<?php function f(array $xs,array $hay){$out=[];foreach($xs as $x){if(!in_array($x,$hay,true)){$out[]=$x;}}return $out;}`
	if got := regionEngine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestMultipleSites(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs,array $left,array $right){$out=[];foreach($xs as $x){$out[]=in_array($x,$left,true);$out[]=in_array($x,$right,true);}return $out;}`,
		`<?php function f(array $xs,array $hay){$out=[];foreach($xs as $x){$out[]=in_array($x,$hay,true);$out[]=!in_array($x,$hay,true);}return $out;}`,
		`<?php function f(array $xs,array $left,array $right){foreach($xs as $x){echo in_array($x,$left,true);}foreach($xs as $x){echo in_array($x,$right,true);}}`,
	} {
		got := regionEngine(t).Analyze(syntax.ParseBest("multi.php", []byte(src), syntax.Options{}))
		if len(got) != 2 {
			t.Fatal(src, got)
		}
	}
}

func TestFixedLocalListsDoNotEstablishGrowth(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs){$hay=[1,2];foreach($xs as $x){if(in_array($x,$hay,true)){continue;}}}`,
		`<?php class F{function f(array $xs){$hay=[self::A,self::B];foreach($xs as $x){if(in_array($x,$hay,true)){continue;}}}}`,
	} {
		if got := regionEngine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{})); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestSuppressedAndFilterSites(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs,array $left,array $right){foreach($xs as $x){echo in_array($x,$left,true);
// @custos-ignore RepeatedMembershipScan
 echo in_array($x,$right,true);}}`,
		`<?php function f(array $xs,array $left,array $right){$out=[];foreach($xs as $x){echo in_array($x,$left,true);if(in_array($x,$right,true)){$out[]=$x;}}return $out;}`,
	} {
		got := regionEngine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 {
			t.Fatal(got)
		}
	}
}

func TestReenteredLoop(t *testing.T) {
	regionDetected(t, `<?php function f(array $batches,array $hay){$out=[];foreach($batches as $batch){$hay=array_values($batch);foreach([1,2] as $x){$out[]=in_array($x,$hay,true);if($x===1){continue 2;}}}return $out;}`)
}
