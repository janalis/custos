package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func growthTestFacts(src string) []ScanFact {
	f := syntax.ParseBest("growth.php", []byte(src), syntax.Options{})
	all := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Facts(f)
	out := []ScanFact{}
	for _, fact := range all {
		if fact.Kind == GrowingStateSerialization {
			out = append(out, fact)
		}
	}
	return out
}

func TestGrowthSerialization(t *testing.T) {
	for _, src := range []string{
		`<?php function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;echo serialize($s);}}`,
		`<?php function f($items){$s=[];foreach($items as $v){echo serialize($s);$s['errors'][]=$v;}}`,
		`<?php function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;$alias=$s;echo json_encode(['context'=>$alias]);}}`,
		`<?php function keyFor($s){return sha1(serialize($s));}function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;echo keyFor($s);}}`,
		`<?php function add(&$s,$v){$s['errors'][]=$v;}function f($items){$s=[];foreach($items as $v){add($s,$v);echo serialize($s);}}`,
	} {
		if facts := growthTestFacts(src); len(facts) == 0 {
			t.Fatal(src)
		}
	}
}

func TestGrowthExclusions(t *testing.T) {
	for _, src := range []string{
		`<?php function f($items){foreach($items as $v){$s=[];$s['errors'][]=$v;echo serialize($s);}}`,
		`<?php function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;$alias=$s;unset($alias['errors']);echo serialize($alias);}}`,
		`<?php function keyFor($s){unset($s['errors']);return serialize($s);}function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;echo keyFor($s);}}`,
		`<?php function f($items){$s=[];foreach($items as $v){$s['error']=$v;echo serialize($s);}}`,
		`<?php function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;unknown($s);echo serialize($s);}}`,
		`<?php function f($items){$s=[];foreach($items as $v){$alias=&$s;$s['errors'][]=$v;echo serialize($s);}}`,
	} {
		if facts := growthTestFacts(src); len(facts) != 0 {
			t.Fatal(src, facts)
		}
	}
}

func BenchmarkGrowingSerializationFacts(b *testing.B) {
	f := syntax.ParseBest("growth.php", []byte(`<?php function f($items){$s=[];foreach($items as $v){$s['errors'][]=$v;echo serialize($s);}}`), syntax.Options{})
	b.ReportAllocs()
	for b.Loop() {
		BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	}
}

func TestGrowthManySites(t *testing.T) {
	if got := growthTestFacts(`<?php function f($items){$s=[];foreach($items as $v){$s[]=$v;` + strings.Repeat(`echo serialize($s);`, 30) + `}}`); len(got) != 30 {
		t.Fatal(len(got))
	}
}

func TestGrowthConditionalAndNestedExclusions(t *testing.T) {
	src := `<?php class C{protected function keyFor($s){foreach($s['excluded']as$key){unset($s[$key]);}return serialize($s);}function f($items){$s=[];foreach($items as$v){$s['errors'][]=$v;echo $this->keyFor($s);}}}`
	got := growthTestFacts(src)
	if len(got) != 1 || !got[0].Conditional || len(got[0].Unknown) < 2 {
		t.Fatal(got)
	}
	for _, src := range []string{
		`<?php function f($items){$s=[];foreach($items as$v){$s['errors'][]=$v;$container=['context'=>$s];unset($container['context']);echo serialize($container);}}`,
		`<?php function add(&$s,$v){$s=[];$s[]=$v;}function f($items){$s=[];foreach($items as$v){add($s,$v);echo serialize($s);}}`,
		`<?php function keyFor($s){foreach($s['excluded']as$key){unset($s[$key]);}unset($s['errors']);return serialize($s);}function f($items){$s=[];foreach($items as$v){$s['errors'][]=$v;echo keyFor($s);}}`,
	} {
		if got := growthTestFacts(src); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestGrowthLocalProofHelpers(t *testing.T) {
	for _, tt := range []struct {
		expr, root   string
		truth, known bool
	}{
		{`$state[$key]['leaf']`, "$state", false, false},
		{`$other->dynamic`, "", false, false},
		{`false`, "", false, true},
		{`true`, "", true, true},
		{`0`, "", false, true},
		{`1`, "", true, true},
		{`2`, "", false, false},
	} {
		_, _, expr := scanRegressionModel(t, `<?php function probe($state,$key){return `+tt.expr+`;}`)
		if root := growBase(expr); root != tt.root {
			t.Fatal(tt.expr, root)
		}
		truth, known := growBool(expr)
		if truth != tt.truth || known != tt.known {
			t.Fatal(tt.expr, truth, known)
		}
	}
	for _, tt := range []struct {
		body string
		safe bool
	}{
		{`$state['x']=1;`, true}, {`$state=[];`, false}, {`$alias=&$state;`, false}, {`$f=function()use(&$state){};`, false}, {`$f=function()use($state){};`, true}, {`unset($state);`, false}, {`unset($state['x']);`, true}, {`unknown($state);`, false}, {`global $outside;`, false}, {strings.Repeat(`echo 1;`, 1100), false},
	} {
		m, c, _ := scanRegressionModel(t, `<?php function probe(&$state){`+tt.body+`return $state;}`)
		g := growthModel{scan: m}
		if safe := g.safeReferenceMutation(c, 0); safe != tt.safe {
			t.Fatal(tt.body, safe)
		}
	}
	m, c, _ := scanRegressionModel(t, `<?php function probe(&$state){return $state;}`)
	g := growthModel{scan: m}
	if g.safeReferenceMutation(c, 10) {
		t.Fatal("out of bounds parameter")
	}
	old := c.params[0].Var
	c.params[0].Var = nil
	if g.safeReferenceMutation(c, 0) {
		t.Fatal("nil parameter")
	}
	c.params[0].Var = old
	c.body = nil
	if g.safeReferenceMutation(c, 0) {
		t.Fatal("no body")
	}
}

func TestGrowthLoopEntryUnknownState(t *testing.T) {
	src := `<?php function unknownRef(&$state){unknown($state);}function collect($items,$state){unknownRef($state);foreach($items as$item){$state['notes'][]=$item;echo serialize($state);}}`
	got := growthTestFacts(src)
	if len(got) != 1 || !got[0].Conditional || !strings.Contains(strings.Join(got[0].Unknown, ";"), "reference-capable") {
		t.Fatal(got)
	}
	src = `<?php function collect($items){$s='';foreach($items as$item){$s.='x';echo md5($s);}}`
	if got := growthTestFacts(src); len(got) != 1 {
		t.Fatal(got)
	}
	for _, src := range []string{
		`<?php function f($items){$s=[];foreach($items as$item){if(true){$s['notes'][]=$item;}else{$s=[];}echo serialize($s);}}`,
		`<?php function f($items){$s=[];foreach($items as$item){if(1){$s['notes'][]=$item;}echo serialize($s);}}`,
	} {
		if got := growthTestFacts(src); len(got) != 1 {
			t.Fatal(src, got)
		}
	}
}

func TestGrowthVolumeEstimate(t *testing.T) {
	f := scanParse("volume.php", `<?php function collect(array $items){$s=[];foreach($items as$item){$s[]=$item;echo serialize($s);}}`)
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 || !strings.Contains(got[0].Time, "g1") || !strings.Contains(strings.Join(got[0].Unknown, ";"), "serialization volume") {
		t.Fatal(got)
	}
}

func TestGrowthStringOnlyProcessing(t *testing.T) {
	for _, sink := range []string{`md5($s)`, `sha1($s)`, `hash('sha256',$s)`, `serialize('prefix'.$s)`} {
		src := `<?php function f($items){$s=[];foreach($items as$item){$s[]=$item;echo ` + sink + `;}}`
		if got := growthTestFacts(src); len(got) != 0 {
			t.Fatal("array conversion does not traverse elements", sink, got)
		}
	}
	for _, sink := range []string{`md5($s)`, `sha1($s)`, `hash('sha256',$s)`, `serialize('prefix'.$s)`} {
		src := `<?php function f($items,string $s){foreach($items as$item){$s.='x';echo ` + sink + `;}}`
		if got := growthTestFacts(src); len(got) != 1 {
			t.Fatal("string growth", sink, got)
		}
	}
	src := `<?php function keyFor(string $s){return md5($s);}function f($items){$s=[];foreach($items as$item){$s[]=$item;echo keyFor($s);}}`
	if got := growthTestFacts(src); len(got) != 0 {
		t.Fatal("invalid string wrapper argument", got)
	}
}

func TestGrowthReturnedStatePaths(t *testing.T) {
	for _, src := range []string{
		`<?php function copyState($s){return $s;}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=copyState($s);echo serialize($copy);}}`,
		`<?php function wrap($s){return ['context'=>$s];}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=wrap($s);echo serialize($copy['context']);}}`,
		`<?php function copyState($s){unset($s['other']);return $s;}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=copyState($s);echo serialize($copy);}}`,
		`<?php class P{protected function copyState($s){return $s;}}class C extends P{private function copy($s){return parent::copyState($s);}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=$this->copy($s);echo serialize($copy);}}}`,
		`<?php class C{protected function copyState($s){return $s;}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=$this->copyState($s);echo serialize($copy);}}}`,
		`<?php function keyFor(string $s){return sha1($s);}function f($items,string $s){foreach($items as$v){$s.='x';echo keyFor($s);}}`,
	} {
		if got := growthTestFacts(src); len(got) == 0 {
			t.Fatal(src)
		}
	}
	for _, src := range []string{
		`<?php function copyState($s){unset($s['notes']);return $s;}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=copyState($s);echo serialize($copy);}}`,
		`<?php function wrap($s){return ['context'=>$s];}function f($items){$s=[];foreach($items as$v){$s['notes'][]=$v;$copy=wrap($s);unset($copy['context']);echo serialize($copy);}}`,
	} {
		if got := growthTestFacts(src); len(got) != 0 {
			t.Fatal(src, got)
		}
	}
}

func TestGrowthNestedWrapperExclusionMapping(t *testing.T) {
	for _, body := range []string{`return serialize($copy);`, `return $copy;`} {
		invocation := `echo keyFor($s);`
		if body == `return $copy;` {
			invocation = `echo serialize(keyFor($s));`
		}
		src := `<?php function keyFor($s){$copy=$s['context'];unset($copy['errors']);` + body + `}function f($items){$s=[];foreach($items as$item){$s['context']['errors'][]=$item;` + invocation + `}}`
		if got := growthTestFacts(src); len(got) != 0 {
			t.Fatal("nested removed path was prefixed twice", got)
		}
	}
}

func TestGrowthSharedWorkBudget(t *testing.T) {
	m, c, e := scanRegressionModel(t, `<?php function probe($state){return $state;}`)
	g := growthModel{scan: m, appends: map[string][]growthAppend{c.key: {{param: 0}}}}
	if parts := g.value(c, e, growthState{"$state": {{param: 0}}}); len(parts) != 0 {
		t.Fatal("value proof exceeded budget")
	}
	g.budget = 0
	g.pruneAppends(c)
	if len(g.appends[c.key]) != 0 {
		t.Fatal("partial append summary retained")
	}
	f := scanParse("loop-budget.php", `<?php function probe($items){foreach($items as$item){$state[]=$item;echo serialize($state);}}`)
	loop := f.Stmts[0].(*syntax.Function).Body.Stmts[0]
	g.budget = 1
	if state := g.mutations(c, loop, growthState{"$state": {{param: -1, excluded: map[string]bool{}, grown: map[string]syntax.Span{}}}}); len(state) != 0 {
		t.Fatal("partial mutation proof")
	}
	source := `<?php function huge($items){$state=[];foreach($items as$item){$state[]=$item;echo serialize($state);` + strings.Repeat(`echo 1;`, 5000) + `}}`
	f = scanParse("growth-budget.php", source)
	snapshot := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84)
	for _, fact := range snapshot.Facts(f) {
		if fact.Kind == GrowingStateSerialization {
			t.Fatal("partial proven fact published", fact)
		}
	}
	if !strings.Contains(strings.Join(snapshot.Unknown(f), ";"), "growing-state analysis budget") {
		t.Fatal(snapshot.Unknown(f))
	}
}

func TestNonSourceScanFactsDoNotInventSizeDimensions(t *testing.T) {
	f := scanParse("regex-volume.php", `<?php function f($text){return preg_match('/[a-z]+[a-z][A-Z]/',$text);}`)
	got := Analyze([]*syntax.File{f})
	if len(got) != 1 || len(got[0].Dimensions) != 1 {
		t.Fatal(got)
	}
}
