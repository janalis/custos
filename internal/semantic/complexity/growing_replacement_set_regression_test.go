package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func replacementSetRegressionFacts(source string) []ScanFact {
	f := syntax.ParseBest("replacement-set-review.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		switch fact.Kind {
		case "GrowingStringReplacement", "GrowingCollectionSetOperation", "LoopInvariantStringDigest":
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingReplacementSetRelevantExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace('','y',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace(['x'],'y',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';$s=str_replace('x','y',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='';str_replace('x','y',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace('x','y',$s,$count);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_diff($a,$a);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=1;$b[]='x';array_diff($a,$b);}}`,
		`<?php function f($items){$a=[];$b=[new stdClass];foreach($items as$v){$a[]=1;array_diff($a,$b);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=new stdClass;array_diff($a,$b);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=1;$a=array_diff($a,$b);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=1;$b=array_intersect($a,$b);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=1;array_diff($a,$b,[]);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=new stdClass;}foreach($items as$v){$a[]=1;array_diff($a,$b);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){$text.='x';md5($text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){md5($text,true);}}`,
		`<?php function f(string $text,$items){$alias=&$text;foreach($items as$v){sha1($text);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){opaque($text);md5($text);}}`,
		`<?php function digest(string $text){return md5($text);}function f(string $text,$items){foreach($items as$v){digest($text);}}`,
	} {
		if facts := replacementSetRegressionFacts(source); len(facts) != 0 {
			t.Errorf("unsupported processing: %s %+v", source, facts)
		}
	}
}

func TestGrowingReplacementSetCostsAndEmptyDigest(t *testing.T) {
	if facts := replacementSetRegressionFacts(`<?php function f($items){foreach($items as$v){md5('');}}`); len(facts) != 1 || facts[0].Kind != "LoopInvariantStringDigest" {
		t.Fatalf("empty native input lost: %+v", facts)
	}
	for _, source := range []string{
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace('x','y',$s);}}`,
		`<?php function f($items){$a=[];$b=['skip'];foreach($items as$v){$a[]=1;array_diff($a,$b);}}`,
		`<?php function f(string $text,$items){foreach($items as$v){md5($text);}}`,
	} {
		f := syntax.ParseBest("cost-review.php", []byte(source), syntax.Options{})
		results := Analyze([]*syntax.File{f})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatalf("region work omitted: %+v", results)
		}
	}
}
