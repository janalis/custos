package complexity

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func scanParse(path, source string) *syntax.File {
	return syntax.ParseBest(path, []byte(source), syntax.Options{})
}

func TestScanComposition(t *testing.T) {
	helper := scanParse("helper.php", `<?php namespace App;function part($s,$p){$alias=(string)$s;$tail=substr($alias,$p);preg_match('/x/',$tail);return $tail;}function unicode($s){return grapheme_strlen($s);}function cursor($s,$p,&$next){$r=substr($s,$p);preg_match('/x/',$r);$next=$p;$next+=strlen($r);return $r;}`)
	caller := scanParse("caller.php", `<?php namespace App;function run($s,$p){for($p=0;$p<10;$p++){part($s,$p);unicode(substr($s,0,$p));}while($p<20){cursor($s,$p,$next);$p=$next;}}`)
	snapshot := BuildScanSnapshot([]*syntax.File{helper, caller}, nil, phpversion.PHP84)
	facts := snapshot.Facts(caller)
	counts := map[ScanKind]int{}
	for _, fact := range facts {
		counts[fact.Kind]++
	}
	if counts[RepeatedCursorHelperScan] != 2 || counts[RepeatedUnicodePrefixScan] != 1 {
		t.Fatal(facts)
	}
	for _, fact := range snapshot.Facts(helper) {
		if fact.Kind == UnboundedSuffixProcessing && fact.RegexScan {
			return
		}
	}
	t.Fatal("lost regex/copy distinction")
}

func TestConstructedUnicodeSummary(t *testing.T) {
	helper := scanParse("helper.php", `<?php namespace App;class U{private $s;function __construct($s){$this->s=$s;}function length(){return grapheme_strlen($this->s);}}function unicode($s){return (new U($s))->length();}`)
	caller := scanParse("caller.php", `<?php namespace App;function run($s){for($p=0;$p<10;$p++){unicode(substr($s,0,$p));}}`)
	facts := BuildScanSnapshot([]*syntax.File{helper, caller}, nil, phpversion.PHP84).Facts(caller)
	if len(facts) != 1 || facts[0].Kind != RepeatedUnicodePrefixScan {
		t.Fatal(facts)
	}
}

func TestScanPartialCosts(t *testing.T) {
	f := scanParse("partial.php", `<?php function f($s,$p){$x=substr($s,$p);unknown($x);}`)
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 || !strings.Contains(got[0].Time, "n1") || !strings.Contains(got[0].Time, "unknown") {
		t.Fatal(got)
	}
	f = scanParse("loop.php", `<?php function f($s,$p){while($p<10){grapheme_strlen(substr($s,0,$p));$p++;}}`)
	got = Analyze([]*syntax.File{f})
	if len(got) != 1 || !strings.Contains(got[0].Time, "q1") {
		t.Fatal(got)
	}
}

func BenchmarkScanSnapshot(b *testing.B) {
	f := scanParse("scan.php", `<?php function run($s,$p){while($p<100){$tail=substr((string)$s,$p);preg_match('/x/',$tail);grapheme_strlen(substr($s,0,$p));$p++;}}`)
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

// BenchmarkScanSnapshotNamespacedCalls: the passes over growing state ask
// each call whether it is one of many builtins; the name resolves once.
func BenchmarkScanSnapshotNamespacedCalls(b *testing.B) {
	var src strings.Builder
	src.WriteString("<?php namespace App; use function App\\Util\\helper;\n")
	for i := range 50 {
		fmt.Fprintf(&src, "function f%d($items){$s='';$a=[];foreach($items as$v){$s.='x';$a[]=$v;in_array($v,$a,true);strrev($s);sort($a);implode(',',$a);count($a);helper($a);}}\n", i)
	}
	f := scanParse("calls.php", src.String())
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

func TestScanBudgetsAndUnknown(t *testing.T) {
	var absent *ScanSnapshot
	if absent.Unknown(nil) != nil {
		t.Fatal("nil snapshot")
	}
	f := scanParse("large.php", "<?php function huge($s,$p){"+strings.Repeat("echo 1;", 9000)+"substr($s,$p);}")
	snapshot := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	if len(snapshot.Unknown(f)) == 0 {
		t.Fatal("missing declaration/analysis budget")
	}
	reasons := snapshot.Unknown(f)
	reasons[0] = "changed"
	if snapshot.Unknown(f)[0] == "changed" {
		t.Fatal("mutable unknown reasons")
	}
	if snapshot.Unknown(nil) != nil || snapshot.Unknown(scanParse("large.php", "<?php")) != nil || snapshot.Unknown(scanParse("other.php", "<?php")) != nil {
		t.Fatal("stale budget publication")
	}
	small := scanParse("small.php", "<?php function small($s,$p){substr($s,$p);}")
	snap := BuildScanSnapshot([]*syntax.File{small}, nil, phpversion.PHP84)
	if len(snap.Unknown(small)) != 0 {
		t.Fatal(snap.Unknown(small))
	}
}

func TestScanPartialPropertyCost(t *testing.T) {
	f := scanParse("property.php", `<?php class C{function f($p){$x=substr($this->s,$p);preg_match('/x/',$x);}}function unrelated(){unknown();}`)
	got := Analyze([]*syntax.File{f})
	if len(got) != 2 || !strings.Contains(got[0].Time, "s1") || !strings.Contains(strings.Join(got[0].Unknown, ";"), "regex engine cost") {
		t.Fatal(got)
	}
}

func TestAnalyzeScanBudgetUnknown(t *testing.T) {
	f := scanParse("budget.php", "<?php function huge($s,$p){"+strings.Repeat("echo 1;", 9000)+"substr($s,$p);}")
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 || !strings.Contains(strings.Join(got[0].Unknown, ";"), "string-processing") {
		t.Fatal(got)
	}
}

func TestConstructedPropertyOverloadGuard(t *testing.T) {
	for _, members := range []string{`function __get($name){return 'fixed';}`, `function __set($name,$value){}`, `public string $text{get{return 'fixed';}set{}}`} {
		src := `<?php class ParentBox{` + members + `}class Box extends ParentBox{function __construct($text){$this->text=$text;}function length(){return mb_strlen($this->text);}}function probe($text){return(new Box($text))->length();}`
		m, c, e := scanRegressionModel(t, src)
		if p := m.constructed(c, e, "$this->text", scanState{"$text": {source: "$text"}}); p.source != "" {
			t.Fatal("overloaded constructor property", p)
		}
	}
}

// Ending the summary passes once one adds nothing gives the facts of the full
// passes, for helper chains each pass resolves one level of (the callers sort
// before their callees): a short one that settles, then exits early, and one
// that needs every pass.
func TestScanEarlyExitMatchesFullPasses(t *testing.T) {
	inputs := [][]*syntax.File{
		{scanParse("short.php", `<?php namespace App;function run($s){for($p=0;$p<10;$p++){w1(substr($s,0,$p));}}function w1($s){return grapheme_strlen($s);}`)},
		{scanParse("chain.php", `<?php namespace App;function run($s){for($p=0;$p<10;$p++){w1(substr($s,0,$p));}}function w1($s){return w2($s);}function w2($s){return w3($s);}function w3($s){return grapheme_strlen($s);}`)},
		{
			scanParse("helper.php", `<?php namespace App;function part($s,$p){$alias=(string)$s;$tail=substr($alias,$p);preg_match('/x/',$tail);return $tail;}function cursor($s,$p,&$next){$r=substr($s,$p);preg_match('/x/',$r);$next=$p;$next+=strlen($r);return $r;}`),
			scanParse("caller.php", `<?php namespace App;function run($s,$p){for($p=0;$p<10;$p++){part($s,$p);}while($p<20){cursor($s,$p,$next);$p=$next;}}`),
		},
		{scanParse("flat.php", `<?php function f($s,$p){$x=substr($s,$p);echo $x;}`)},
	}
	defer func(on bool) { scanEarlyExit = on }(scanEarlyExit)
	for i, files := range inputs {
		scanEarlyExit = false
		full := BuildScanSnapshot(files, nil, phpversion.PHP84)
		scanEarlyExit = true
		early := BuildScanSnapshot(files, nil, phpversion.PHP84)
		if full.DiagnosticDigest() != early.DiagnosticDigest() {
			t.Fatalf("input %d: early exit changed the facts", i)
		}
		for _, f := range files {
			if fmt.Sprint(full.Facts(f), full.Unknown(f)) != fmt.Sprint(early.Facts(f), early.Unknown(f)) {
				t.Fatalf("input %d %s: %v / %v", i, f.Path, full.Facts(f), early.Facts(f))
			}
		}
	}
	for _, files := range inputs[:2] {
		if facts := BuildScanSnapshot(files, nil, phpversion.PHP84).Facts(files[0]); len(facts) != 1 || facts[0].Kind != RepeatedUnicodePrefixScan {
			t.Fatal("helper chain not resolved", files[0].Path, facts)
		}
	}
}
