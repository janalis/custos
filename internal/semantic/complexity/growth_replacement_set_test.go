package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestRetainedElementDomainsAcrossEarlierLoops(t *testing.T) {
	source := `<?php function f($items){$a=[];foreach($items as$v){$a[]=new stdClass;}foreach($items as$v){$a[]=1;array_filter($a);}}`
	if facts := splitFilterFacts(source); len(facts) != 0 {
		t.Fatal("earlier nonnative retained entries were forgotten", facts)
	}
}

func replacementSetFacts(source string) []ScanFact {
	file := syntax.ParseBest("replacement-set.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84).Facts(file) {
		if fact.Kind == GrowingStringReplacement || fact.Kind == GrowingCollectionSetOperation {
			out = append(out, fact)
		}
	}
	return out
}

func TestReplacementSetPositive(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace('x','y',$s);}}`,
		`<?php function render(string $s){return str_replace('x','',$s);}function f($items){$s='';foreach($items as$v){$s.='x';render($s);}}`,
		`<?php function f($items){$a=[];$fixed=['skip'];foreach($items as$v){$a[]=1;array_diff($a,$fixed);array_intersect($a,$fixed);}}`,
		`<?php function diff(array $a,array $b){return array_diff($a,$b);}function f($items){$a=[];$fixed=['skip'];foreach($items as$v){$a[]=1;diff($a,$fixed);}}`,
		`<?php function diff($a,$b){return array_diff($a,$b);}function outer($b,$a){return diff($a,$b);}function f($items){$a=[];$fixed=['skip'];foreach($items as$v){$a[]=1;outer($fixed,$a);}}`,
		`<?php function f($items){$a=[];$fixed=[1,'skip'];foreach($items as$v){if(is_int($v)||is_string($v)){$a[]=$v;array_diff($a,$fixed);}}}`,
		`<?php function diff($a){$fixed=[1];return array_diff($a,$fixed);}function f($items){$a=[];foreach($items as$v){$a[]=1;diff($a);}}`,
		`<?php function f($items){$fixed=[];foreach($items as$v){if(is_int($v)||is_string($v)){$fixed[]=$v;}}$a=[];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}}`,
	} {
		if facts := replacementSetFacts(source); len(facts) == 0 {
			t.Fatal(source, facts)
		}
	}
}

func TestReplacementSetExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items,$name){$a=[];$fixed=[1];foreach($items as ${$name}){$a[]=1;array_diff($a,$fixed);}}`,
		`<?php function diff($a,$b=[1]){return array_diff($a,$b);}function f($items){$a=[];foreach($items as$v){$a[]=1;diff($a);}}`,
		`<?php function diff($a,...$b){return array_diff($a,$b);}function f($items){$a=[];$b=[1];foreach($items as$v){$a[]=1;diff($a,$b);}}`,
		`<?php function diff($a,string $b){return array_diff($a,$b);}function f($items){$a=[];$b=[1];foreach($items as$v){$a[]=1;diff($a,$b);}}`,
		`<?php function f($items){$a=[];$fixed=[];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}}`,
		`<?php function diff($a,$b){return array_diff($a,$b);}function f($items){$a=[];$fixed=[];foreach($items as$v){$a[]=1;diff($a,$fixed);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace('','y',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace(['x'],'y',$s);}}`,
		`<?php function f($items,$r){$s='';foreach($items as$v){$s.='x';str_replace('x',$r,$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_replace('x','y',$s,$count);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';$s=str_replace('x','y',$s);}}`,
		`<?php function f($items,&$s){$s='';foreach($items as$v){$s.='x';str_replace('x','y',$s);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_diff($a,$a);}}`,
		`<?php function f($items){$a=[];$fixed=[new stdClass];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}}`,
		`<?php function f($items){$a=[];$fixed=[1];foreach($items as$v){$a[]=new stdClass;array_diff($a,$fixed);}}`,
		`<?php function f($items){$a=[];$fixed=[];foreach($items as$v){$a[]=1;array_diff($a,$fixed);$fixed[]=2;}}`,
		`<?php function f($items){$a=[];$fixed=[1];foreach($items as$v){$a[]=1;array_diff($a,$fixed);$fixed[0]=2;}}`,
		`<?php function f($items){$a=[];$fixed=[1];$alias=$fixed;foreach($items as$v){$a[]=1;array_diff($a,$alias);}}`,
		`<?php function f($items){$a=[];$fixed=[1];foreach($items as$v){$a[]=1;$fixed=array_diff($a,$fixed);}}`,
		`<?php function f($items){$a=[];$fixed=[1];foreach($items as$v){$a[]=1;$a=array_diff($a,$fixed);}}`,
		`<?php function f($items){$a=[];$fixed=[1];foreach($items as$v){$a[]=1;array_diff($a,$fixed,[]);}}`,
		`<?php function diff($a,$b){return array_diff($a,$b);}function f($items){$a=[];foreach($items as$v){$a[]=1;diff($a,$a);}}`,
		`<?php function diff($a,$b){return array_diff($a,$b);}function f($items){$a=[];$b=[new stdClass];foreach($items as$v){$a[]=1;diff($a,$b);}}`,
		`<?php function diff($a,$b){return array_diff($a,$b);}function f($items){$a=[];$b=[1];foreach($items as$v){$a[]=1;diff($a,$b);$b=[];}}`,
		`<?php function f($items,array &$fixed){$a=[];$fixed=[1];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}}`,
		`<?php function f($items,array &$a){$a=[];$fixed=[1];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}}`,
		`<?php function f($items){$fixed=[];foreach($items as$v){$fixed[]=new stdClass;}$a=[];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}}`,
	} {
		if facts := replacementSetFacts(source); len(facts) != 0 {
			t.Fatal(source, facts)
		}
	}
}

func TestReplacementSetCosts(t *testing.T) {
	for _, body := range []string{
		`$s='';foreach($items as$v){$s.='x';str_replace('x','y',$s);}`,
		`$a=[];$fixed=[1];foreach($items as$v){$a[]=1;array_diff($a,$fixed);}`,
		`$s='';foreach($items as$v){md5($s);}`,
	} {
		file := syntax.ParseBest("cost.php", []byte(`<?php function f(array $items){`+body+`}`), syntax.Options{})
		results := Analyze([]*syntax.File{file})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatal(results)
		}
	}
}

func BenchmarkGrowingReplacementSet(b *testing.B) {
	file := syntax.ParseBest("bench.php", []byte(`<?php function f($items){$s='';$a=[];$fixed=[1];foreach($items as$v){$s.='x';$a[]=1;str_replace('x','y',$s);array_diff($a,$fixed);}}`), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	}
}
