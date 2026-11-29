package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func invariantJoinFilterFacts(source string) []ScanFact {
	f := syntax.ParseBest("invariant-review.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		switch fact.Kind {
		case "LoopInvariantCollectionJoin", "LoopInvariantCollectionFilter", "LoopInvariantStringReplacement":
			out = append(out, fact)
		}
	}
	return out
}

func TestInvariantJoinFilterRelevantExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$part='x';foreach($items as$v){implode(',',[$part]);$part='changed';}}`,
		`<?php function f($items){$value=1;foreach($items as$v){array_filter([$value]);$value=0;}}`,
		`<?php function f($items){$a=[1];foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=['x'];$sep=',';foreach($items as$v){implode($sep,$a);}}`,
		`<?php function f($items){$a=['x'];foreach($items as$v){$a[]='y';implode(',',$a);}}`,
		`<?php function f($items){$a=['x'];$alias=&$a;foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=['x'];foreach($items as$v){opaque($a);implode(',',$a);}}`,
		`<?php function probe(array $a){return implode(',',$a);}function f($items){$a=['x'];foreach($items as$v){probe($a);}}`,
		`<?php function f($items){$a=[true];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=[1.5];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=[1,'x'];foreach($items as$v){array_filter($a,null);}}`,
		`<?php function f($items){$a=[1,'x'];foreach($items as$v){array_filter($a,function($v){return true;});}}`,
		`<?php function f($items){$a=[1,'x'];foreach($items as$v){$a[]=1;array_filter($a);}}`,
		`<?php function f($items){$a=[1,'x'];$alias=&$a;foreach($items as$v){array_filter($a);}}`,
		`<?php function f(array $a,$items){foreach($items as$v){array_filter($a);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){$text.='x';str_replace('x','y',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_replace('','y',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_replace(['x'],'y',$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_replace('x',['y'],$text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_replace('x','y',$text,$count);}}`,
		`<?php function f(string $text,$items){$alias=&$text;foreach($items as$v){str_replace('x','y',$text);}}`,
		`<?php function probe(string $text){return str_replace('x','y',$text);}function f(string $text,$items){foreach($items as$v){probe($text);}}`,
	} {
		if facts := invariantJoinFilterFacts(source); len(facts) != 0 {
			t.Errorf("unproven invariant processing: %s %+v", source, facts)
		}
	}
}

func TestInvariantJoinFilterCostIntegration(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$a=['x'];foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=[1,'x'];foreach($items as$v){array_filter($a);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){str_replace('x','y',$text);}}`,
	} {
		f := syntax.ParseBest("cost-review.php", []byte(source), syntax.Options{})
		results := Analyze([]*syntax.File{f})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatalf("region work omitted: %+v", results)
		}
	}
}

func TestInvariantJoinFilterReadOnlyCountConsumer(t *testing.T) {
	source := `<?php function f(array $items){$a=[1,'x'];foreach($items as$v){echo count(array_filter($a));}}`
	facts := invariantJoinFilterFacts(source)
	if len(facts) != 1 || facts[0].Kind != "LoopInvariantCollectionFilter" {
		t.Fatalf("native count consumer hid repeated filtering: %+v", facts)
	}
}
