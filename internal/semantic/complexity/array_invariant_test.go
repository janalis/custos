package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func invariantArrayFacts(source string) []ScanFact {
	file := syntax.ParseBest("array-invariant.php", []byte(source), syntax.Options{})
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84).Facts(file) {
		if fact.Kind == LoopInvariantCollectionJoin || fact.Kind == LoopInvariantCollectionFilter {
			out = append(out, fact)
		}
	}
	return out
}

func TestArrayInvariantPositive(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$a=['x'];foreach($items as$v){if($v){}elseif(true){implode(',',$a);}}}`,
		`<?php function f($items){$a=['x'];foreach($items as$v){implode(',',$a);implode($a);}}`,
		`<?php function f($items){$a=['a','b'];foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=['a','b'];foreach($items as$v){implode($a);}}`,
		`<?php function f($items){$a=[0,'x',2];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=['x'];$b=$a;foreach($items as$v){implode(',',$b);}}`,
		`<?php function f($items){$x='a';$y=$x;$a=[$y];foreach($items as$v){implode(',',$a);}}`,
		`<?php function f(string $text,int $n,$items){$a=[$text];$b=[$text,$n];foreach($items as$v){implode(',',$a);array_filter($b);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){implode(',',$a);array_filter($a);}}`,
		`<?php function f($items){$a=['x'];$b=$a;foreach($items as$v){$a[]='new';implode(',',$b);}}`,
		`<?php function f($items){$a=['k'=>'x',2=>'y'];foreach($items as$v){implode(',',$a);}}`,
		`<?php class C{function f($items){$a=['x'];foreach($items as$v){implode(',',$a);}}}`,
		`<?php $f=function($items){$a=['x'];foreach($items as$v){implode(',',$a);}};`,
	} {
		if facts := invariantArrayFacts(source); len(facts) == 0 {
			t.Fatal(source, facts)
		}
	}
}

func TestArrayInvariantExclusions(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items,$key){$a=[$key=>'x'];foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items,$part){$a=[&$part];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=['x'];foreach($items as$v){array_filter([...$a]);}}`,
		`<?php function f($items){$a=['x'];foreach($items as$v){if($v){}elseif(false){array_filter($a);}}}`,
		`<?php function f(array $a,$items){foreach($items as$v){implode(',',$a);}}`,
		`<?php function f(array $a,$items){foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=[1,'a'];foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=[new stdClass];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=[false];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=[null];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=[1.5];foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){implode(',',$a);$a[0]='b';}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){array_filter($a);unset($a[0]);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){$a[]='b';implode(',',$a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=new stdClass;}foreach($items as$v){array_filter($a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){$b=$a;implode(',',$b);}}`,
		`<?php function f($items){$a=['a'];$b=&$a;foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];$f=function()use(&$a){$a=[];};foreach($items as$v){implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as&$a){implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){unknown($a);implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){unknown();implode(',',$a);}}`,
		`<?php function f($items,$sep){$a=['a'];foreach($items as$v){implode($sep,$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){array_filter($a,null);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){array_filter(array:$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){implode(...[',',$a]);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){if(false){implode(',',$a);}}}`,
		`<?php function f($items){$a=['a'];if(false){foreach($items as$v){implode(',',$a);}}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){continue;implode(',',$a);}}`,
		`<?php function f($items,$name){$a=['a'];foreach($items as ${$name}){implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){sort($a);implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){return;implode(',',$a);}}`,
		`<?php function f($items){$a=['a'];foreach($items as$v){implode(',',$a);break;}}`,
		`<?php function f($items){$a=['a'];implode(',',$a);}`,
		`<?php function f($items){$a=['a'];foreach(['one'] as$v){implode(',',$a);}}`,
		`<?php function render($a){return implode(',',$a);}function f($items){$a=['a'];foreach($items as$v){render($a);}}`,
	} {
		if facts := invariantArrayFacts(source); len(facts) != 0 {
			t.Fatal(source, facts)
		}
	}
}

func TestArrayInvariantCosts(t *testing.T) {
	for _, body := range []string{
		`$a=['a'];foreach($items as$v){implode(',',$a);}`,
		`$a=[0,'a'];foreach($items as$v){array_filter($a);}`,
		`$s='a';foreach($items as$v){str_replace('a','b',$s);}`,
	} {
		file := syntax.ParseBest("cost.php", []byte(`<?php function f(array $items){`+body+`}`), syntax.Options{})
		results := Analyze([]*syntax.File{file})
		if len(results) != 1 || !strings.Contains(results[0].Time, "g1") {
			t.Fatal(results)
		}
	}
}

func BenchmarkInvariantArray(b *testing.B) {
	file := syntax.ParseBest("bench.php", []byte(`<?php function f($items){$a=['a','b'];$v=[0,'x',2];foreach($items as$x){implode(',',$a);array_filter($v);}}`), syntax.Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{file}, nil, phpversion.PHP84)
	}
}

func TestInvariantArrayDomainBudget(t *testing.T) {
	for _, budget := range []int{0, 1} {
		m, c, e := scanRegressionModel(t, `<?php function probe(){return ['x'];}`)
		summary := m.stringLoopSummary(c)
		summary.remaining = budget
		if domain := m.arrayNativeDomain(summary, e, e, map[string]bool{}); domain != 0 || summary.complete {
			t.Fatal("partial native domain escaped exhausted budget", budget, domain)
		}
	}
}

func TestInvariantArrayBranchBudgets(t *testing.T) {
	_, c, _ := scanRegressionModel(t, `<?php function probe($v){if($v){}elseif($v){}else{return implode(',',['x']);}}`)
	var call *syntax.FuncCall
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if x, ok := n.(*syntax.FuncCall); ok {
			call = x
		}
		return true
	})
	for budget := 0; budget < 100; budget++ {
		flow := growthModel{budget: budget}
		reachable := flow.consumerOperationReachable(call, c.node)
		if flow.budget < 0 && reachable {
			t.Fatal("exhausted branch proof returned reachable", budget)
		}
		if budget == 99 && !reachable {
			t.Fatal("reachable alternative rejected with sufficient budget")
		}
	}
}

func TestInvariantScalarParameterAvailability(t *testing.T) {
	file := syntax.ParseBest("version.php", []byte(`<?php function f(string $part,int $n,$items){$a=[$part,$n];foreach($items as$v){array_filter($a);}}`), syntax.Options{})
	for _, tt := range []struct {
		php  phpversion.Version
		want int
	}{{phpversion.PHP53, 0}, {phpversion.PHP70, 1}} {
		count := 0
		for _, fact := range BuildScanSnapshot([]*syntax.File{file}, nil, tt.php).Facts(file) {
			if fact.Kind == LoopInvariantCollectionFilter {
				count++
			}
		}
		if count != tt.want {
			t.Fatal(tt, count)
		}
	}
}
