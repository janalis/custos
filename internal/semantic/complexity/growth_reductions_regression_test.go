package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func reductionRegressionFacts(source string) []ScanFact {
	f := syntax.ParseBest("reduction-review.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		switch fact.Kind {
		case "GrowingCollectionAggregate", "GrowingCollectionJoin", "GrowingCollectionDeduplication":
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingReductionsElementProofInvalidation(t *testing.T) {
	for _, source := range []string{
		`<?php function f(int $key,array $items){$a=[];foreach($items as$key=>$v){$a[]=$key;array_sum($a);}}`,
		`<?php function f(int $v,array $items){$a=[];foreach($items as$item){try{throw new Exception;}catch(Exception $v){}$a[]=$v;array_sum($a);}}`,
		`<?php function total($a,stdClass $required){return array_sum($a);}function f(array $items){$a=[];foreach($items as$v){$a[]=1;total($a,1);}}`,
		`<?php function total($a,$required){return array_sum($a);}function f(array $items){$a=[];foreach($items as$v){$a[]=1;total($a);}}`,
		`<?php function total(...$a){return array_sum($a);}function f(array $items){$a=[];foreach($items as$v){$a[]=1;total($a);}}`,
		`<?php function total($a){array_sum($a);throw new Exception;}function f(array $items){$a=[];foreach($items as$v){$a[]=1;total($a);}}`,
		`<?php function total($a){return array_sum([$a]);}function f(array $items){$a=[];foreach($items as$v){$a[]=1;total($a);}}`,
		`<?php function render($a){return implode(',',[$a]);}function f(array $items){$a=[];foreach($items as$v){$a[]='x';render($a);}}`,
		`<?php function distinct($a){return array_unique([$a]);}function f(array $items){$a=[];foreach($items as$v){$a[]='x';distinct($a);}}`,
		`<?php function total(string $a){return array_sum($a);}function f(array $items){$a=[];foreach($items as$v){$a[]=1;total($a);}}`,
		`<?php function render(string $a){return implode(',',$a);}function f(array $items){$a=[];foreach($items as$v){$a[]='x';render($a);}}`,
		`<?php function distinct(int $a){return array_unique($a);}function f(array $items){$a=[];foreach($items as$v){$a[]='x';distinct($a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){if(is_int($v)){$v=null;$a[]=$v;array_sum($a);}}}`,
		`<?php function f(array $items){$a=['text'];foreach($items as$v){if(is_int($v)){$a[]=$v;array_sum($a);}}}`,
		`<?php function erase(&$v){$v=null;}function f(array $items){$a=[];foreach($items as$v){if(is_int($v)){erase($v);$a[]=$v;array_sum($a);}}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){if(is_string($v)){$v=null;$a[]=$v;implode(',',$a);}}}`,
		`<?php function f(array $items){$a=[1];foreach($items as$v){if(is_string($v)){$a[]=$v;implode(',',$a);}}}`,
		`<?php function erase(&$v){$v=null;}function f(array $items){$a=[];foreach($items as$v){if(is_string($v)){erase($v);$a[]=$v;implode(',',$a);}}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){if(is_string($v)){$v=[];$a[]=$v;array_unique($a);}}}`,
		`<?php function f(array $items){$a=[1];foreach($items as$v){if(is_string($v)){$a[]=$v;array_unique($a);}}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){if(is_string($v)){$a[]=$v;$a=array_values(array_unique($a));}}}`,
		`<?php namespace Review;function is_int($v){return true;}function f(array $items){$a=[];foreach($items as$v){if(is_int($v)){$a[]=$v;array_sum($a);}}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){if(is_int($v)&&is_string($v)){$a[]=$v;array_sum($a);}}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=+'3';implode(',',$a);}}`,
		`<?php function f(array $items){$a=[];foreach($items as$v){$a[]=+'3';array_unique($a);}}`,
		`<?php namespace Review;function is_string($v){return true;}function f(array $items){$a=[];foreach($items as$v){if(is_string($v)){$a[]=$v;implode(',',$a);array_unique($a);}}}`,
	} {
		if facts := reductionRegressionFacts(source); len(facts) != 0 {
			t.Errorf("invalid element proof: %s %+v", source, facts)
		}
	}
}

func TestGrowingReductionsAppearInCallableCost(t *testing.T) {
	for _, body := range []string{
		`$a=[];foreach($items as$v){if(is_int($v)){$a[]=$v;echo array_sum($a);}}`,
		`$a=[];foreach($items as$v){if(is_string($v)){$a[]=$v;echo implode(',',$a);}}`,
		`$a=[];foreach($items as$v){if(is_string($v)){$a[]=$v;echo count(array_unique($a));}}`,
	} {
		f := syntax.ParseBest("cost-review.php", []byte(`<?php function work(array $items){`+body+`}`), syntax.Options{})
		results := Analyze([]*syntax.File{f})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatalf("accumulated region work omitted: %+v", results)
		}
		for _, dimension := range results[0].Dimensions {
			if dimension.Name == "g1" && strings.Contains(dimension.Meaning, "serialization") {
				t.Fatalf("unrelated cost units: %+v", dimension)
			}
		}
	}
}
