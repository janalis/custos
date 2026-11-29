package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func splitFilterRegressionFacts(source string, php phpversion.Version) []ScanFact {
	f := syntax.ParseBest("split-filter-review.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, php).Facts(f) {
		switch fact.Kind {
		case "GrowingStringSplit", "GrowingCollectionFilter", "LoopInvariantStringSearch":
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingSplitFilterRelevantExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php class C{private $s='';private function reset(){$this->s='';}function f($items){$this->s='';foreach($items as$v){$this->s.='x';$this->reset();str_split($this->s);}}}`,
		`<?php class C{private $a=[];private function reset(){$this->a=[];}function f($items){$this->a=[];foreach($items as$v){$this->a[]=1;$this->reset();array_filter($this->a);}}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode('',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s,-1);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s,0);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s,1);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_split($s,0);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_split($s,-1);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='';explode(',',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';$s=explode(',',$s);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';array_filter($a,null);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';array_filter($a,function($v){return true;});}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';$a=array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=true;array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1.5;array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=new stdClass;array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';array_filter($a);$a=[];}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';opaque($a);array_filter($a);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){$text.='x';strpos($text,'wanted');}}`,
		`<?php function f(string $text,$items){foreach($items as$v){strpos($text,'');}}`,
		`<?php function f(string $text,string $needle,$items){foreach($items as$v){strpos($text,$needle);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){strpos($text,'wanted',0);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){opaque($text);strpos($text,'wanted');}}`,
		`<?php function f(string $text,$items){$alias=&$text;foreach($items as$v){strpos($text,'wanted');}}`,
		`<?php function probe(string $text){return strpos($text,'wanted');}function f(string $text,$items){foreach($items as$v){probe($text);}}`,
	} {
		if facts := splitFilterRegressionFacts(source, phpversion.PHP84); len(facts) != 0 {
			t.Errorf("unsupported processing: %s %+v", source, facts)
		}
	}
}

func TestGrowingSplitFilterVersionAndCosts(t *testing.T) {
	source := `<?php function f(string $text,$items){foreach($items as$v){str_contains($text,'wanted');}}`
	for _, tt := range []struct {
		php  phpversion.Version
		want int
	}{{phpversion.PHP74, 0}, {phpversion.PHP80, 1}} {
		if got := len(splitFilterRegressionFacts(source, tt.php)); got != tt.want {
			t.Fatalf("%s want%d got%d", tt.php, tt.want, got)
		}
	}
	for _, source := range []string{
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';array_filter($a);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){strpos($text,'wanted');}}`,
	} {
		f := syntax.ParseBest("cost-review.php", []byte(source), syntax.Options{})
		results := Analyze([]*syntax.File{f})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatalf("region work omitted: %+v", results)
		}
	}
}

func TestGrowingSplitFilterPropertyResetKeepsLocalCopy(t *testing.T) {
	source := `<?php class C{private $s='';private function reset(){$this->s='';}function f($items){$this->s='';$local=$this->s;foreach($items as$v){$local.='x';$this->reset();str_split($local);}}}`
	facts := splitFilterRegressionFacts(source, phpversion.PHP84)
	if len(facts) != 1 || facts[0].Kind != "GrowingStringSplit" {
		t.Fatalf("local copy lost: %+v", facts)
	}
}
