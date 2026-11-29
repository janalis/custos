package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func sortFacts(src string) []ScanFact {
	f := scanParse("sort.php", src)
	out := []ScanFact{}
	for _, fact := range BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f) {
		if fact.Kind == GrowingCollectionSort {
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowingSortProof(t *testing.T) {
	for _, call := range []string{`sort($s)`, `rsort($s)`, `asort($s)`, `arsort($s)`, `ksort($s)`, `krsort($s)`, `sort($s,0)`, `sort($s,1)`, `sort($s,\SORT_REGULAR)`, `sort($s,\SORT_NUMERIC)`} {
		src := `<?php function f(array $items){$s=[];foreach($items as$item){$s[]=$item;` + call + `;}}`
		if got := sortFacts(src); len(got) != 1 {
			t.Fatal(call, got)
		}
	}
	for _, src := range []string{
		`<?php function f(array $items,array $s){foreach($items as$item){$s[]=$item;sort($s);}}`,
		`<?php function f(array $items){$s=[];foreach($items as$item){$s[]=$item;$copy=$s;sort($copy);}}`,
		`<?php function order(array &$s){sort($s);}function f(array $items){$s=[];foreach($items as$item){$s[]=$item;order($s);}}`,
		`<?php function order(array $s){return sort($s);}function f(array $items){$s=[];foreach($items as$item){$s[]=$item;order($s);}}`,
		`<?php function f(array $items){$s=[];foreach($items as$item){$s['notes'][]=$item;sort($s['notes']);}}`,
	} {
		if got := sortFacts(src); len(got) != 1 {
			t.Fatal(src, got)
		}
	}
}

func TestGrowingSortExclusions(t *testing.T) {
	for _, src := range []string{
		`<?php function f($items,$s){foreach($items as$item){$s[]=$item;sort($s);}}`,
		`<?php function f($items){$s=[];foreach($items as$item){$s['notes'][]=$item;sort($s);}}`,
		`<?php function f($items,array $s){foreach($items as$item){$s['notes'][]=$item;sort($s['notes']);}}`,
		`<?php function f($items){foreach($items as$item){$s=[];$s[]=$item;sort($s);}}`,
		`<?php function f($items){$s=[];foreach($items as$item){$s['fixed']=$item;sort($s);}}`,
		`<?php function f($items){$s=[];foreach($items as$item){$s[]=$item;sort($s,2);}}`,
		`<?php function f($items){$s=[];foreach($items as$item){$s[]=$item;sort(array:$s);}}`,
		`<?php function f($items){$s=[];$expose=function()use(&$s){};foreach($items as$item){$s[]=$item;sort($s);}}`,
	} {
		if got := sortFacts(src); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func BenchmarkGrowingSort(b *testing.B) {
	f := syntax.ParseBest("sort.php", []byte(`<?php function f(array $items){$s=[];foreach($items as$item){$s[]=$item;sort($s);}}`), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

func TestConsumerProofModel(t *testing.T) {
	g, c, e := growthGuardModel(t, `<?php function probe($s){return sort($s);}`)
	loop := &syntax.For{}
	part := growthPart{param: 0, arrayOnly: true, excluded: map[string]bool{}, grown: map[string]syntax.Span{"": {Start: 1, End: 2}}}
	for i := 0; i < 2; i++ {
		g.processConsumer(c, e, []growthPart{part}, loop, true, GrowingCollectionSort, "sort")
	}
	if len(g.facts[c.file.Path]) != 1 {
		t.Fatal(g.facts)
	}
	part.conditional = true
	g.processConsumer(c, e, []growthPart{part}, loop, true, GrowingCollectionSort, "sort")
	part.conditional = false
	part.location = "nested"
	g.processConsumer(c, e, []growthPart{part}, loop, true, GrowingCollectionSort, "sort")
	part.location = ""
	part.grown = map[string]syntax.Span{}
	g.processConsumer(c, e, []growthPart{part}, loop, true, GrowingCollectionSort, "sort")
	part.grown = map[string]syntax.Span{"": {}}
	part.arrayOnly = false
	g.processConsumer(c, e, []growthPart{part}, loop, true, GrowingCollectionSort, "sort")
	if !strings.Contains(g.facts[c.file.Path][0].Unknown[1], "comparison") {
		t.Fatal(g.facts)
	}
}

func TestConsumerLoopRepeatProof(t *testing.T) {
	for _, tt := range []struct {
		statement string
		repeat    bool
	}{
		{`for($i=0;$i<1;$i++){echo 1;}`, false},
		{`for($i=0;$i<0;$i++){echo 1;}`, false},
		{`foreach([] as$v){echo 1;}`, false},
		{`while(false){echo 1;}`, false},
		{`do{echo 1;}while(false);`, false},
		{`while(true){echo 1;}`, true},
		{`do{echo 1;}while(true);`, true},
		{`foreach($items as$v){if(true){return;}}`, false},
		{`foreach($items as$v){if(false){echo 1;}else{return;}}`, false},
		{`foreach($items as$v){throw new Exception();}`, false},
		{`foreach($items as$v){continue;}`, true},
		{`foreach($items as$v){if(false){echo 1;}elseif(false){echo 2;}elseif(true){return;}}`, false},
		{`foreach($items as$v){if($flag){return;}elseif($other){return;}else{return;}}`, false},
	} {
		file := scanParse("repeat.php", `<?php function f(){`+tt.statement+`}`)
		node := file.Stmts[0].(*syntax.Function).Body.Stmts[0]
		if got := consumerRepeats(node); got != tt.repeat {
			t.Fatal(tt.statement, got)
		}
	}
	if consumerRepeats(&syntax.Block{}) || consumerTerminal(nil) {
		t.Fatal("unsupported repeat proof")
	}
}

func TestSortGuardCoverage(t *testing.T) {
	g, c, e := growthGuardModel(t, `<?php function probe(&$s){return sort($s);}`)
	if !g.orderOnlyWrapper(c, 0) {
		t.Fatal("returning native-sort wrapper")
	}
	loop := &syntax.For{Body: &syntax.Block{}}
	part := growthPart{param: 0, arrayOnly: true, excluded: map[string]bool{"/5:other": true}, grown: map[string]syntax.Span{"": {}}}
	g.processConsumer(c, e, []growthPart{part}, loop, true, GrowingCollectionSort, "sort")
	if len(g.facts[c.file.Path]) != 0 {
		t.Fatal("reference parameter was treated as proven")
	}
	_, _, assignment := scanRegressionModel(t, `<?php function probe($s){return $s+=1;}`)
	if growNonempty(assignment.(*syntax.Assign)) {
		t.Fatal("nonappend growth")
	}
	for _, src := range []string{
		`<?php namespace N;function f($items){$s=[];foreach($items as$item){$s[]=$item;sort($s,SORT_REGULAR);}}`,
		`<?php function f($items){$s=[];foreach($items as$item){$s[]=$item;sort($s,SORT_REGULAR);}}`,
	} {
		if got := sortFacts(src); len(got) != 1 {
			t.Fatal(src, got)
		}
	}
	if got := sortFacts(`<?php function f($items,$flags){$s=[];foreach($items as$item){$s[]=$item;sort($s,$flags);}}`); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestConsumerWholeLoopEffects(t *testing.T) {
	for _, tail := range []string{`unset($s[0]);`, `$capture=function()use(&$s){};`, `global $unrelated;`, `unknown($s);`} {
		src := `<?php function f($items){$s=[];foreach($items as$item){$s[]=$item;sort($s);` + tail + `}}`
		if got := sortFacts(src); len(got) != 0 {
			t.Fatal(tail, got)
		}
	}
	g, c, _ := growthGuardModel(t, `<?php function probe($s){return $s;}`)
	g.budget = 0
	loop := &syntax.For{Body: &syntax.Block{}}
	if state := g.consumerLoopState(c, loop, growthState{"$s": {{arrayOnly: true, grown: map[string]syntax.Span{}}}}); len(state) != 0 {
		t.Fatal("partial consumer effect proof")
	}
}

func TestSortVolumeEstimate(t *testing.T) {
	file := scanParse("sort-volume.php", `<?php function f(array $items){$s=[];foreach($items as$item){$s[]=$item;sort($s);}}`)
	got := Analyze([]*syntax.File{file})
	if len(got) != 1 || !strings.Contains(got[0].Time, "g1") {
		t.Fatal(got)
	}
	found := false
	for _, dimension := range got[0].Dimensions {
		found = found || strings.Contains(dimension.Meaning, "m_i*log")
	}
	if !found {
		t.Fatal(got)
	}
}

func TestConsumerContinuePlacement(t *testing.T) {
	if got := sortFacts(`<?php function f($items){$s=[];foreach($items as$item){$s[]=$item;sort($s);continue;}}`); len(got) != 1 {
		t.Fatal(got)
	}
	if got := sortFacts(`<?php function f($items){$s=[];foreach($items as$item){continue;$s[]=$item;sort($s);}}`); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestConsumerReachabilityBudget(t *testing.T) {
	g, _, e := growthGuardModel(t, `<?php function probe($s){return sort($s);}`)
	for _, budget := range []int{0, 2} {
		g.budget = budget
		if g.consumerOperationReachable(e, nil) {
			t.Fatal("reachability exceeded budget", budget)
		}
	}
}

func TestGrowthRecoveredParameter(t *testing.T) {
	g, c, _ := growthGuardModel(t, `<?php function probe($state){return $state;}`)
	c.params[0].Var = nil
	if facts := growthFacts(g.scan); len(facts) != 0 {
		t.Fatal("recovered parameter manufactured growth", facts)
	}
}
