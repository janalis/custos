package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func processingFacts(src string, kind ScanKind) []ScanFact {
	f := syntax.ParseBest("processing.php", []byte(src), syntax.Options{})
	all := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	var out []ScanFact
	for _, fact := range all {
		if fact.Kind == kind {
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingStringProcessing(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';strpos($s,'needle');}}`,
		`<?php function f(array $items){$s='';$needle='needle';foreach($items as$v){$s.='x';str_contains($s,$needle);}}`,
		`<?php function f(array $items,string $needle){$s='';foreach($items as$v){$s.='x';if($needle!==''){stripos($s,$needle);}}}`,
		`<?php function f(array $items,string $piece){$s='';foreach($items as$v){if($piece!==''){$s.=$piece;substr_count($s,'needle');}}}`,
		`<?php function f(array $items){$s='';foreach($items as$piece){if(is_string($piece)&&''!==$piece){$s.=$piece;strpos($s,'needle');}}}`,
		`<?php function f(string $text){$s='';foreach(str_split($text)as$byte){$s.=$byte;strpos($s,'needle');}}`,
		`<?php function f(string $text){$s='';for($i=0;$i<strlen($text);$i++){$s.=$text[$i];strpos($s,'needle');}}`,
		`<?php function search(string $s){return strpos($s,'needle');}function f(array $items){$s='';foreach($items as$v){$s.='x';search($s);}}`,
	} {
		facts := processingFacts(src, GrowingStringRescan)
		if len(facts) != 1 || facts[0].Conditional {
			t.Fatal(src, facts)
		}
	}
}

func TestGrowingProjectionProcessing(t *testing.T) {
	for _, expr := range []string{`count(array_keys($a))`, `count(array_values($a))`, `array_keys($a)[0]`, `array_values($a)[0]`, `array_reverse($a)[0]`} {
		src := `<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;` + expr + `;}}`
		if facts := processingFacts(src, GrowingCollectionProjection); len(facts) != 1 {
			t.Fatal(src, facts)
		}
	}
	src := `<?php function size(array $a){return count(array_keys($a));}function f(array $items){$a=[];foreach($items as$v){$a[]=$v;size($a);}}`
	if facts := processingFacts(src, GrowingCollectionProjection); len(facts) != 1 {
		t.Fatal(facts)
	}
}

func TestGrowingProcessingExclusions(t *testing.T) {
	for _, src := range []string{
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='';strpos($s,'needle');}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.=(string)$v;strpos($s,'needle');}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';strpos($s,'');}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';strpos($s,$v);}}`,
		`<?php function f(array $items){$s='';$needle='needle';foreach($items as$v){$s.='x';$needle='x';strpos($s,$needle);}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;$keys=array_keys($a);count($keys);}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;array_values($a)[1];count(array_reverse($a));array_keys($a,'x')[0];}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;count(array_keys(array:$a));}}`,
		`<?php function f(array $items){$a=[];$erase=function()use(&$a){$a=[];};foreach($items as$v){$erase();$a[]=$v;count(array_keys($a));}}`,
		`<?php function f(array $items){$s='';$erase=function()use(&$s){$s='';};foreach($items as$v){$erase();$s.='x';strpos($s,'needle');}}`,
	} {
		for _, kind := range []ScanKind{GrowingStringRescan, GrowingCollectionProjection} {
			if facts := processingFacts(src, kind); len(facts) != 0 {
				t.Fatal(src, kind, facts)
			}
		}
	}
}

func TestGrowingProcessingBudget(t *testing.T) {
	src := `<?php function f(array $items){$s='';$needle='needle';foreach($items as$v){$s.='x';` + strings.Repeat(`strpos($s,$needle);`, 200) + `}}`
	file := syntax.ParseBest("budget.php", []byte(src), syntax.Options{})
	snapshot := BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	if len(snapshot.Unknown(file)) == 0 {
		t.Fatal("missing bounded-analysis status")
	}
	for _, fact := range snapshot.Facts(file) {
		if fact.Kind == GrowingStringRescan {
			t.Fatal("partial facts after budget exhaustion", fact)
		}
	}
}

func BenchmarkGrowingProcessing(b *testing.B) {
	src := `<?php function f(array $items){$s='';$a=[];foreach($items as$v){$s.='x';$a[]=$v;strpos($s,'needle');count(array_keys($a));}}`
	file := syntax.ParseBest("b.php", []byte(src), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	}
}
