package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func searchTransformRegressionFacts(source string) []ScanFact {
	f := syntax.ParseBest("search-transform-review.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		switch fact.Kind {
		case "GrowingCollectionSearch", "GrowingStringTransform", "LoopInvariantStringSplit":
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingSearchTransformProofExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f(string $text){foreach(str_split($text)as$byte){echo $byte;}}`,
		`<?php function f(string $text,$items){for($parts=explode(',',$text);count($items)>0;array_pop($items)){echo $parts[0];}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array('wanted',$a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array('wanted',$a,false);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array([],$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array(true,$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array(null,$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array(1.5,$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=new stdClass;in_array('wanted',$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';$a=[];in_array('wanted',$a,true);}}`,
		`<?php function probe($a,$needle){if(is_int($needle)||is_string($needle)){return in_array($needle,$a,true);}}function f($items){$a=[];foreach($items as$v){$a[]='x';probe($a,[]);}}`,
		`<?php function probe($a,$needle){if(is_int($needle)||is_string($needle)){return in_array($needle,$a,true);}}function f($items){$a=[];foreach($items as$v){$a[]='x';probe($a,true);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='';strrev($s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';$s=strrev($s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';strrev((string)[]);}}`,
		`<?php function probe($s,$required){return strrev($s);}function f($items){$s='';foreach($items as$v){$s.='x';probe($s);}}`,
		`<?php function probe($s,stdClass $required){return strrev($s);}function f($items){$s='';foreach($items as$v){$s.='x';probe($s,1);}}`,
		`<?php function probe(...$s){return strrev($s);}function f($items){$s='';foreach($items as$v){$s.='x';probe($s);}}`,
		`<?php function probe($s){strrev($s);throw new Exception;}function f($items){$s='';foreach($items as$v){$s.='x';probe($s);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){$text.='x';explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){$text[0]='x';explode(',',$text);}}`,
		`<?php function f(string $text,$items){$alias=&$text;foreach($items as$v){explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){opaque($text);explode(',',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){explode('',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_split($text,0);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_split($text,-1);}}`,
		`<?php function splitText(string $text){return explode(',',$text);}function f(string $text,$items){foreach($items as$v){splitText($text);}}`,
	} {
		if facts := searchTransformRegressionFacts(source); len(facts) != 0 {
			t.Errorf("unproven work: %s %+v", source, facts)
		}
	}
}

func TestGrowingSearchTransformCostIntegration(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';in_array('wanted',$a,true);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';strrev($s);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){explode(',',$text);}}`,
	} {
		f := syntax.ParseBest("cost-review.php", []byte(source), syntax.Options{})
		results := Analyze([]*syntax.File{f})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatalf("region work omitted: %+v", results)
		}
	}
}
