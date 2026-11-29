package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func consumerRegressionFacts(source string) []ScanFact {
	f := syntax.ParseBest("consumer-review.php", []byte(source), syntax.Options{})
	all := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	facts := []ScanFact{}
	for _, fact := range all {
		switch fact.Kind {
		case "GrowingCollectionSort", "GrowingStringRescan", "GrowingCollectionProjection":
			facts = append(facts, fact)
		}
	}
	return facts
}

func TestGrowingConsumersIndependentExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f(array $items){foreach($items as $v){$a=[];$a[]=$v;sort($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;$a=[];sort($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;sort([$v]);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;unknown($a);sort($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;$b=&$a;sort($b);}}`,
		`<?php function f(array $items){$s='';foreach($items as $v){$s.='x';$s='';echo substr_count($s,'x');}}`,
		`<?php function f(array $items){$s='';foreach($items as $v){$s.='x';echo strlen($s);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;echo count($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;echo serialize($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as $v){$a[]=$v;echo in_array($v,$a,true);}}`,
		`<?php function f(array $items){$s='';foreach($items as $v){$s.='x';strpos($s,'');}}`,
		`<?php function f(array $items){$s='';foreach($items as $v){$s.='x';strpos($s,$v);}}`,
		`<?php function f(array $items){$s='';foreach($items as $v){$s.='';strpos($s,'needle');}}`,
		`<?php function f(array $items){$a=[];$out=[];foreach($items as $v){$a[]=$v;$out[]=array_keys($a);}}`,
		`<?php namespace Review; function sort($a){} function f(array $items){$a=[];foreach($items as$v){$a[]=$v;sort($a);}}`,
		`<?php namespace Review; function strpos($a,$b){} function f(array $items){$a='';foreach($items as$v){$a.='x';strpos($a,'needle');}}`,
		`<?php namespace Review; function array_keys($a){return [];} function f(array $items){$a=[];foreach($items as$v){$a[]=$v;echo count(array_keys($a));}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){if(false){$a[]=$v;}sort($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a['fixed']=$v;sort($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;continue;sort($a);}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';continue;strpos($s,'needle');}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;continue;echo count(array_keys($a));}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;sort($a);break;}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';strpos($s,'needle');return;}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a['nested'][]=$v;sort($a);}}`,
		`<?php function erase(&$piece){$piece=null;}function f(string $piece,array $items){$s='';foreach($items as$v){erase($piece);if($piece!==''){$s.=$piece;strpos($s,'needle');}}}`,
		`<?php function f(string $text,array $items){$s='';foreach(str_split($text)as$byte){$byte='';$s.=$byte;strpos($s,'needle');}}`,
		`<?php function erase(&$piece){$piece='';}function f(string $text){$s='';for($i=0;$i<strlen($text);$i++){erase($text);$s.=$text[$i];strpos($s,'needle');}}`,
		`<?php function f(string $text){$s='';$erase=function()use(&$text){$text='';};for($i=0;$i<strlen($text);$i++){$erase();$s.=$text[$i];strpos($s,'needle');}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;sort($a);$a=[];}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';strpos($s,'needle');$s='';}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=$v;echo count(array_keys($a));$a=[];}}`,
		`<?php function f(array $items){$s='';foreach($items as$v){$s.='x';if($v){$needle='needle';}strpos($s,$needle);}}`,
		`<?php function f(array $items){$s='';$needle='needle';foreach($items as$v){$s.='x';$needle='changed';strpos($s,$needle);}}`,
	} {
		if facts := consumerRegressionFacts(source); len(facts) != 0 {
			t.Errorf("unsupported or other-family work diagnosed: %s %+v", source, facts)
		}
	}
}

func TestGrowingConsumersIndependentPositiveKinds(t *testing.T) {
	for _, tt := range []struct {
		kind ScanKind
		body string
	}{
		{"GrowingCollectionSort", `$a=[];foreach($items as$v){$a[]=$v;sort($a);}`},
		{"GrowingStringRescan", `$s='';foreach($items as$v){$s.='x';strpos($s,'needle');}`},
		{"GrowingCollectionProjection", `$a=[];foreach($items as$v){$a[]=$v;echo count(array_keys($a));}`},
		{"GrowingCollectionSort", `$a=[];foreach($items as$v){$a[]=$v;sort($a);continue;}`},
		{"GrowingStringRescan", `$s='';foreach($items as$v){$s.='x';strpos($s,'needle');continue;}`},
		{"GrowingCollectionProjection", `$a=[];foreach($items as$v){$a[]=$v;echo count(array_keys($a));continue;}`},
	} {
		facts := consumerRegressionFacts(`<?php function original(array $items){` + tt.body + `}`)
		if len(facts) != 1 || facts[0].Kind != tt.kind || !facts[0].Repeated {
			t.Fatalf("%s: %+v", tt.kind, facts)
		}
	}
}

func BenchmarkGrowingConsumersIndependentSnapshot(b *testing.B) {
	for _, tt := range []struct{ name, body string }{
		{"sort", `$a=[];foreach($items as$v){$a[]=$v;sort($a);}`},
		{"string", `$s='';foreach($items as$v){$s.='x';strpos($s,'needle');}`},
		{"projection", `$a=[];foreach($items as$v){$a[]=$v;echo count(array_keys($a));}`},
	} {
		b.Run(tt.name, func(b *testing.B) {
			f := syntax.ParseBest("bench-review.php", []byte(`<?php function original(array $items){`+tt.body+`}`), syntax.Options{})
			b.ReportAllocs()
			for b.Loop() {
				BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
			}
		})
	}
}

func TestGrowingConsumersIndependentHelperComposition(t *testing.T) {
	for _, tt := range []struct {
		kind         ScanKind
		helper, body string
	}{
		{"GrowingCollectionSort", `function inspect(array &$state){sort($state);}`, `$state=[];foreach($items as$v){$state[]=$v;inspect($state);}`},
		{"GrowingStringRescan", `function inspect(string $state){return strpos($state,'needle');}`, `$state='';foreach($items as$v){$state.='x';echo inspect($state);}`},
		{"GrowingCollectionProjection", `function inspect(array $state){return count(array_keys($state));}`, `$state=[];foreach($items as$v){$state[]=$v;echo inspect($state);}`},
	} {
		facts := consumerRegressionFacts(`<?php namespace Review; ` + tt.helper + ` function original(array $items){` + tt.body + `}`)
		if len(facts) != 1 || facts[0].Kind != tt.kind {
			t.Fatalf("%s: %+v", tt.kind, facts)
		}
	}
}

func TestGrowingConsumersBudgetDiscardsPartialProof(t *testing.T) {
	source := `<?php function original(array $items){$s='';$needle='needle';foreach($items as$v){$s.='x';` + strings.Repeat(`strpos($s,$needle);`, 3000) + `}}`
	f := syntax.ParseBest("hostile-consumers.php", []byte(source), syntax.Options{})
	snapshot := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	for _, fact := range snapshot.Facts(f) {
		if fact.Kind == GrowingStringRescan {
			t.Fatalf("published incomplete callableproof: %+v", fact)
		}
	}
	found := false
	for _, reason := range snapshot.Unknown(f) {
		found = found || strings.Contains(reason, "budget")
	}
	if !found {
		t.Fatal("exhausted proof omitted explicit unknown")
	}
}

func TestGrowingConsumersNonemptyProofsRemainUseful(t *testing.T) {
	for _, source := range []string{
		`<?php function f(string $piece,array $items){$s='';foreach($items as$v){if($piece!==''){$s.=$piece;strpos($s,'needle');}}}`,
		`<?php function f(string $text){$s='';foreach(str_split($text)as$byte){$s.=$byte;strpos($s,'needle');}}`,
		`<?php function f(string $text){$s='';for($i=0;$i<strlen($text);$i++){$s.=$text[$i];strpos($s,'needle');}}`,
	} {
		facts := consumerRegressionFacts(source)
		if len(facts) != 1 || facts[0].Kind != GrowingStringRescan {
			t.Fatalf("proven nonempty growth lost: %s %+v", source, facts)
		}
	}
}

func TestGrowingConsumersNativeAvailability(t *testing.T) {
	f := syntax.ParseBest("version-review.php", []byte(`<?php function original(array $items){$s='';foreach($items as$v){$s.='x';str_contains($s,'needle');}}`), syntax.Options{})
	for _, tt := range []struct {
		php  phpversion.Version
		want int
	}{{phpversion.PHP74, 0}, {phpversion.PHP80, 1}} {
		count := 0
		for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, tt.php).Facts(f) {
			if fact.Kind == GrowingStringRescan {
				count++
			}
		}
		if count != tt.want {
			t.Fatalf("%s: want%d got%d", tt.php, tt.want, count)
		}
	}
}
