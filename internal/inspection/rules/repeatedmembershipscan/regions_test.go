package repeatedmembershipscan

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/fixing"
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

func regionRewrite(t testing.TB, src string) string {
	t.Helper()
	e := regionEngine(t)
	got := e.Analyze(syntax.ParseBest("region.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 1 {
		t.Fatal(src, got)
	}
	out, _ := fixing.Apply([]byte(src), got[0].Fixes[0].Edits())
	f := syntax.ParseBest("fixed.php", out, syntax.Options{})
	if len(f.Errors) != 0 {
		t.Fatal(string(out), f.Errors)
	}
	return string(out)
}

func TestCallableRegions(t *testing.T) {
	for _, src := range []string{
		`<?php class Finder {function f(array $xs,array $hay){$out=[];foreach($xs as $key=>$x){if(in_array($x,$hay,true)){$out[]=$key;} $last=$x;} return [$out,$last??null];}}`,
		`<?php $f=function(array $xs,array $hay){$out=[];foreach($xs as $x){if(!in_array($x,$hay,true)){$out[$x]=$x;}}return [$out,$x??null];};`,
		`<?php function f(array $xs,array $hay){$__custosMembership0State=7;$out=[];foreach($xs as $x){if(in_array($x,$hay,true)){$out[$x]=$x;}}return $out;}`,
	} {
		regionRewrite(t, src)
	}
}

func TestRegionPHPBehavior(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := `<?php function f(array $xs,array $hay){echo 'begin';$out=[];foreach($xs as $key=>$x){if(in_array($x,$hay,true)){$out[]=$key;}echo $key;}echo 'end';return [$out,$x??null];}`
	fixed := regionRewrite(t, src)
	for _, args := range []string{`[],[]`, `[1,2,'2'],[2]`, `[true,null,[1]],[true,null,[1]]`, `[new Cell(1)],[new Cell(2)]`, `[1,2],$refs`, `["a\0b"],["a\0b"]`} {
		tail := `class Cell{function __construct(public $id){}function __destruct(){echo 'drop'.$this->id;}}$v=2;$refs=[&$v];echo serialize(f(` + args + `));unset($refs);`
		before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(before))
		}
		after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
		if err != nil || string(before) != string(after) {
			t.Fatal(args, err, string(before), string(after), fixed)
		}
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
		regionRewrite(t, strings.Replace(base, change[0], change[1], 1))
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

func TestMultipleSitesFixPipeline(t *testing.T) {
	src := `<?php function f(array $xs,array $left,array $right){$out=[];foreach($xs as $x){$out[]=in_array($x,$left,true);$out[]=in_array($x,$right,true);}return $out;}`
	e := regionEngine(t)
	findings := e.Analyze(syntax.ParseBest("multi.php", []byte(src), syntax.Options{}))
	if len(findings) != 2 {
		t.Fatal(findings)
	}
	var edits []diagnostic.TextEdit
	for _, finding := range findings {
		if len(finding.Fixes) != 1 {
			t.Fatal(finding)
		}
		group, ok := fixing.Edits(finding.Fixes[0])
		if !ok {
			t.Fatal("invalid edit group")
		}
		edits = append(edits, group...)
	}
	// Applying the first grouped fix is sufficient to replace both sites.
	out, _ := fixing.Apply([]byte(src), edits[:len(edits)/2])
	if f := syntax.ParseBest("multi.php", out, syntax.Options{}); len(f.Errors) != 0 || len(e.Analyze(f)) != 0 {
		t.Fatal(string(out), f.Errors)
	}
	actual := fixing.FixSource(e, "multi.php", []byte(src), fixing.Options{AllowRisky: true, SinglePass: true})
	if actual.Applied != 4 || string(actual.Source) != string(out) {
		t.Fatal(actual, string(out))
	}
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	tail := `echo serialize(f([1,2,'2'],[1,'2'],[2]));`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(string(actual.Source), "<?php ")+tail).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after))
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

func TestRepeatedSameHaystackSites(t *testing.T) {
	src := `<?php function f(array $xs,array $hay){$out=[];foreach($xs as $x){$out[]=in_array($x,$hay,true);$out[]=!in_array($x,$hay,true);}return $out;}`
	e := regionEngine(t)
	result := fixing.FixSource(e, "same.php", []byte(src), fixing.Options{AllowRisky: true, SinglePass: true})
	if result.Applied != 4 {
		t.Fatal(result)
	}
	if f := syntax.ParseBest("same.php", result.Source, syntax.Options{}); len(f.Errors) != 0 || len(e.Analyze(f)) != 0 {
		t.Fatal(string(result.Source), f.Errors)
	}
}

func TestGroupedFixRespectsSuppressionAndDisabledFamily(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs,array $left,array $right){foreach($xs as $x){echo in_array($x,$left,true);
// @custos-ignore RepeatedMembershipScan
 echo in_array($x,$right,true);}}`,
		`<?php function f(array $xs,array $left,array $right){$out=[];foreach($xs as $x){echo in_array($x,$left,true);if(in_array($x,$right,true)){$out[]=$x;}}return $out;}`,
	} {
		e := regionEngine(t)
		got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) != 1 {
			t.Fatal(got)
		}
		result := fixing.FixSource(e, "a.php", []byte(src), fixing.Options{AllowRisky: true, SinglePass: true})
		if !strings.Contains(string(result.Source), "in_array($x,$right,true)") {
			t.Fatalf("unreported site was rewritten: %s", result.Source)
		}
	}
}

func TestGroupedBaselineOrdinals(t *testing.T) {
	src := `<?php function f(array $xs,array $left,array $right){foreach($xs as $x){echo in_array($x,$left,true);echo in_array($x,$right,true);}}`
	e := regionEngine(t).WithRecorded(func(string, []byte) func(diagnostic.Finding, []diagnostic.Finding) bool {
		return func(_ diagnostic.Finding, earlier []diagnostic.Finding) bool { return len(earlier) == 1 }
	})
	got := e.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 2 {
		t.Fatal(got)
	}
	edits, ok := fixing.Edits(got[0].Fixes[0])
	if !ok {
		t.Fatal("edits")
	}
	out, _ := fixing.Apply([]byte(src), edits)
	if !strings.Contains(string(out), "in_array($x,$right,true)") || strings.Contains(string(out), "echo in_array($x,$left,true)") {
		t.Fatalf("baseline ordinal was ignored: %s", out)
	}
	all := regionEngine(t).WithRecorded(func(string, []byte) func(diagnostic.Finding, []diagnostic.Finding) bool {
		return func(diagnostic.Finding, []diagnostic.Finding) bool { return true }
	})
	hidden := all.Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	edits, ok = fixing.Edits(hidden[0].Fixes[0])
	if !ok || len(edits) != 0 {
		t.Fatal(edits, ok)
	}
}

func TestReenteredLoopCachesReset(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("php unavailable")
	}
	src := `<?php function f(array $batches,array $hay){$out=[];foreach($batches as $batch){$hay=array_values($batch);foreach([1,2] as $x){$out[]=in_array($x,$hay,true);if($x===1){continue 2;}}}return $out;}`
	fixed := regionRewrite(t, src)
	tail := `echo serialize(f([[1],[2],[1,2]],[]));`
	before, err := exec.Command(php, "-r", strings.TrimPrefix(src, "<?php ")+tail).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(before))
	}
	after, err := exec.Command(php, "-r", strings.TrimPrefix(fixed, "<?php ")+tail).CombinedOutput()
	if err != nil || string(before) != string(after) {
		t.Fatal(err, string(before), string(after), fixed)
	}
}

func TestConcurrentGroupedEditRequests(t *testing.T) {
	src := `<?php function f(array $xs,array $left,array $right){foreach($xs as $x){echo in_array($x,$left,true);}foreach($xs as $x){echo in_array($x,$right,true);}}`
	got := regionEngine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
	if len(got) != 2 {
		t.Fatal(got)
	}
	start := make(chan struct{})
	var wait sync.WaitGroup
	for _, finding := range got {
		wait.Go(func() {
			<-start
			for range 20 {
				if _, ok := fixing.Edits(finding.Fixes[0]); !ok {
					t.Error("edits")
				}
			}
		})
	}
	close(start)
	wait.Wait()
}

func TestLineConstantsPreventMembershipRewrites(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $xs,array $hay){foreach($xs as $x){if(in_array($x,$hay,true)){return true;}}return false;}echo __LINE__;`,
		`<?php function f(array $xs,array $hay){foreach($xs as $x){echo in_array(__LINE__,$hay,true);}}`,
	} {
		got := regionEngine(t).Analyze(syntax.ParseBest("a.php", []byte(src), syntax.Options{}))
		if len(got) > 1 || (len(got) == 1 && len(got[0].Fixes) != 0) {
			t.Fatal(src, got)
		}
	}
}
