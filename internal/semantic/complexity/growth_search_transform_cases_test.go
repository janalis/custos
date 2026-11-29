package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestGrowingSearchTransformPositive(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$state=['values'=>[]];foreach($items as$v){$state['values'][]=1;in_array('x',$state['values'],true);}}`,
		`<?php function f($items){$state=['s'=>''];foreach($items as$v){$state['s'].='x';strrev($state['s']);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;in_array('x',$a,true);}}`,
		`<?php function f($items){$a=[1,'x'];foreach($items as$v){$a[]=2;array_search('x',$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){if(is_int($v)||is_string($v)){$a[]=$v;in_array($v,$a,true);}}}`,
		`<?php function search($a,$needle){return in_array($needle,$a,true);}function f($items){$a=[];foreach($items as$v){$a[]='x';search($a,1);}}`,
		`<?php function transform(string $s){return strrev($s);}function f($items){$s='';foreach($items as$v){$s.='x';transform($s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_rot13($s);bin2hex($s);base64_encode($s);}}`,
	} {
		f := syntax.ParseBest("new.php", []byte(source), syntax.Options{})
		all := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
		found := false
		for _, f := range all {
			found = found || f.Kind == "GrowingCollectionSearch" || f.Kind == "GrowingStringTransform"
		}
		if !found {
			t.Fatal("missing consumer", source, all)
		}
	}
}

func TestGrowingSearchTransformExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function add(array &$a,int $v){$a[]=$v;}function f($items){$a=[];foreach($items as$v){add($a,[]);in_array(1,$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;in_array('x',$a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;in_array('x',$a,false);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=new stdClass;in_array('x',$a,true);}}`,
		`<?php function f($items){$a=[false];foreach($items as$v){$a[]=1;array_search(1,$a,true);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_search([],$a,true);}}`,
		`<?php function search($a,$needle){if(is_int($needle)){return in_array($needle,$a,true);}}function f($items){$a=[];foreach($items as$v){$a[]=1;search($a,[]);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){if(is_int($v)||something($v)){$a[]=$v;in_array(1,$a,true);}}}`,
		`<?php function f($items){$a=[];foreach($items as$v){if(is_int($v)||is_string($v)){$v=[];$a[]=$v;in_array(1,$a,true);}}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='';strrev($s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';$s=strrev($s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';strrev(string:$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';strrev(...[$s]);}}`,
		`<?php function transform(string $s,$required){return strrev($s);}function f($items){$s='';foreach($items as$v){$s.='x';transform($s);}}`,
		`<?php function transform(...$s){return strrev($s);}function f($items){$s='';foreach($items as$v){$s.='x';transform($s);}}`,
		`<?php function transform(string $s){strrev($s);throw new Exception;}function f($items){$s='';foreach($items as$v){$s.='x';transform($s);}}`,
	} {
		file := syntax.ParseBest("exclude.php", []byte(source), syntax.Options{})
		for _, fact := range BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84).Facts(file) {
			if fact.Kind == GrowingCollectionSearch || fact.Kind == GrowingStringTransform {
				t.Fatal("unsupported consumer", source, fact)
			}
		}
	}
}

func TestSearchTransformProofBoundaries(t *testing.T) {
	for _, typ := range []string{"int", "string", "mixed", "array", "?int"} {
		g, c, e := reductionModel(t, `<?php function probe(`+typ+` $needle){return $needle;}`)
		options, ok := g.collectionNeedle(c, e, nil, nil, e)
		expected := typ == "int" || typ == "string" || typ == "mixed"
		if ok != expected || expected && len(options.needles) != 1 {
			t.Fatal(typ, options, ok)
		}
	}
	g, c, e := reductionModel(t, `<?php function probe($v){return $v;}`)
	g.budget = 0
	if g.collectionElementScalar(c, e, e) || g.budget >= 0 {
		t.Fatal("unknown scalar proof exceeded budget silently")
	}
	if g.collectionElementScalar(c, e, e) {
		t.Fatal("cached unknown became proven")
	}
	g, c, e = reductionModel(t, `<?php function probe($a){return $a['key'];}`)
	if got := g.collectionValue(c, e, nil); len(got) != 0 {
		t.Fatal("untracked path got provenance")
	}
	g, c, e = reductionModel(t, `<?php function identity($a){return $a;}function probe($a){return identity($a);}`)
	if got := g.collectionValue(c, e, nil); len(got) != 0 {
		t.Fatal("unsummarized helper got provenance")
	}
	call := e.(*syntax.FuncCall)
	target := g.target(c, call)
	if _, ok := g.collectionForwardOptions(c, target, call, nil, nil, growthSink{kind: GrowingCollectionSearch, needles: []int{2}}, scanArgs(call.Args)); ok {
		t.Fatal("missing needle role accepted")
	}
}

func TestSearchTransformCosts(t *testing.T) {
	for _, body := range []string{
		`$a=[];foreach($items as$v){$a[]=1;in_array('x',$a,true);}`,
		`$s='';foreach($items as$v){$s.='x';strrev($s);}`,
	} {
		f := syntax.ParseBest("cost.php", []byte(`<?php function f(array $items){`+body+`}`), syntax.Options{})
		results := Analyze([]*syntax.File{f})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatal(results)
		}
	}
}

func BenchmarkGrowingSearchTransform(b *testing.B) {
	file := syntax.ParseBest("bench.php", []byte(`<?php function f($items){$s='';$a=[];foreach($items as$v){$s.='x';$a[]=1;in_array('x',$a,true);strrev($s);}}`), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	}
}
