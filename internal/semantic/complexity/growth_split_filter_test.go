package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func splitFilterFacts(source string) []ScanFact {
	file := syntax.ParseBest("growing-split-filter.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84).Facts(file) {
		if fact.Kind == GrowingStringSplit || fact.Kind == GrowingCollectionFilter {
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingSplitFilterPositive(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s,2);str_split($s);str_split($s,2);}}`,
		`<?php function split(string $s){return explode(',',$s);}function f($items){$s='';foreach($items as$v){$s.='x';split($s);}}`,
		`<?php function chunks($s){return str_split($s,2);}function f($items){$s='';foreach($items as$v){$s.='x';chunks($s);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_filter($a);}}`,
		`<?php function f($items){$a=[1,'0'];foreach($items as$v){if(is_int($v)||is_string($v)){$a[]=$v;array_filter($a);}}}`,
		`<?php function selected(array $a){return array_filter($a);}function f($items){$a=[];foreach($items as$v){$a[]='x';selected($a);}}`,
		`<?php function f($items){$state=['s'=>''];foreach($items as$v){$state['s'].='x';str_split($state['s']);}}`,
		`<?php function f($items){$state=['a'=>[]];foreach($items as$v){$state['a'][]=1;array_filter($state['a']);}}`,
	} {
		if facts := splitFilterFacts(source); len(facts) == 0 {
			t.Fatal(source, facts)
		}
	}
}

func TestGrowingSplitFilterExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode('',$s);}}`,
		`<?php function f($items,$separator){$s='';foreach($items as$v){$s.='x';explode($separator,$s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';explode(',',$s,1);explode(',',$s,0);explode(',',$s,-2);}}`,
		`<?php function f($items,$limit){$s='';foreach($items as$v){$s.='x';explode(',',$s,$limit);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';str_split($s,0);str_split($s,-1);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='';str_split($s);}}`,
		`<?php function f($items){$s='';foreach($items as$v){$s.='x';$s=explode(',',$s);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;$a=array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_filter($a,null);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=new stdClass;array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=$v;array_filter($a);}}`,
		`<?php function f($items){foreach($items as$v){$a=[];$a[]=1;array_filter($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_filter(array:$a);}}`,
		`<?php function split(...$s){return str_split($s);}function f($items){$s='';foreach($items as$v){$s.='x';split($s);}}`,
		`<?php function split(string $s,$required){return str_split($s);}function f($items){$s='';foreach($items as$v){$s.='x';split($s);}}`,
		`<?php function split(string $s){str_split($s);throw new Exception;}function f($items){$s='';foreach($items as$v){$s.='x';split($s);}}`,
	} {
		if facts := splitFilterFacts(source); len(facts) != 0 {
			t.Fatal(source, facts)
		}
	}
}

func TestGrowingSplitFilterCosts(t *testing.T) {
	for _, body := range []string{
		`$text='a,b';foreach($items as$v){strpos($text,'b');}`,
		`$s='';foreach($items as$v){$s.='x';str_split($s);}`,
		`$a=[];foreach($items as$v){$a[]=1;array_filter($a);}`,
	} {
		file := syntax.ParseBest("cost.php", []byte(`<?php function f(array $items){`+body+`}`), syntax.Options{})
		results := Analyze([]*syntax.File{file})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatal(results)
		}
	}
}

func BenchmarkGrowingSplitFilter(b *testing.B) {
	file := syntax.ParseBest("bench.php", []byte(`<?php function f($items){$s='';$a=[];foreach($items as$v){$s.='x';$a[]=1;str_split($s);array_filter($a);}}`), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	}
}

func TestGrowingSplitFilterOpaquePropertyReset(t *testing.T) {
	for _, source := range []string{
		`<?php class C{private $s='';private function reset(){ $this->s='';}function f($items){$this->s='';foreach($items as$v){$this->s.='x';$alias=$this->s;$this->reset();str_split($alias);}}}`,
		`<?php function pieces(string $s){return str_split($s);}class C{private $s='';private function reset(){ $this->s='';}function f($items){$this->s='';foreach($items as$v){$this->s.='x';$this->reset();pieces($this->s);}}}`,
		`<?php class C{private $s='';private function reset(){ $this->s='';}function f($items){$this->s='';foreach($items as$v){$this->s.='x';$this->reset();str_split($this->s);}}}`,
		`<?php class C{private $a=[];private function reset(){ $this->a=[];}function f($items){$this->a=[];foreach($items as$v){$this->a[]=1;$this->reset();array_filter($this->a);}}}`,
	} {
		if facts := splitFilterFacts(source); len(facts) != 0 {
			t.Fatal("property reset retained growth", source, facts)
		}
	}
}

func TestGrowingLocalCopySurvivesOpaquePropertyMutation(t *testing.T) {
	source := `<?php class C{private $s='';private function reset(){$this->s='';}function f($items){$this->s='';$local=$this->s;foreach($items as$v){$local.='x';$this->reset();str_split($local);}}}`
	if facts := splitFilterFacts(source); len(facts) != 1 {
		t.Fatal("local native copy lost independent growth", facts)
	}
}
