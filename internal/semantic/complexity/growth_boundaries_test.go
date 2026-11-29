package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestGrowthLiteralFalseAppendDoesNotCreateRetainedState(t *testing.T) {
	source := `<?php function collect($items){$state=[];foreach($items as $item){if(false){$state['notes'][]=$item;}echo serialize($state);}}`
	if facts := growthTestFacts(source); len(facts) != 0 {
		t.Fatalf("unreachable append became growth: %+v", facts)
	}
}

func TestGrowthEquivalentEscapedKeyExclusionKillsRetainedPath(t *testing.T) {
	source := `<?php function digest($state){unset($state["\x6eotes"]);return serialize($state);}function collect($items){$state=[];foreach($items as $item){$state['notes'][]=$item;echo digest($state);}}`
	if facts := growthTestFacts(source); len(facts) != 0 {
		t.Fatalf("equivalent literal unset did not kill growth: %+v", facts)
	}
}

func TestGrowthArrayStringCastDoesNotSerializeRetainedElements(t *testing.T) {
	source := `<?php function collect($items){$state=[];foreach($items as $item){$state['notes'][]=$item;echo serialize((string)$state);}}`
	if facts := growthTestFacts(source); len(facts) != 0 {
		t.Fatalf("array-to-string constant result became retained serialization: %+v", facts)
	}
}

func growthGuardModel(t testing.TB, source string) (*growthModel, *scanCallable, syntax.Expr) {
	t.Helper()
	m, c, e := scanRegressionModel(t, source)
	return &growthModel{scan: m, sinks: map[string][]growthSink{}, returns: map[string][]growthSink{}, appends: map[string][]growthAppend{}, facts: map[string][]ScanFact{}, budget: 8192}, c, e
}

func TestGrowthPathAndValueProjectionGuards(t *testing.T) {
	for _, e := range []syntax.Expr{
		&syntax.ArrayDimFetch{Var: &syntax.Literal{LitKind: syntax.LitInt, Raw: "1"}, Dim: &syntax.Literal{LitKind: syntax.LitString, Raw: "'x'"}},
		&syntax.ArrayDimFetch{Var: &syntax.Variable{Name: "state"}, Dim: &syntax.Literal{LitKind: syntax.LitFloat, Raw: "1.5"}},
		&syntax.ArrayDimFetch{Var: &syntax.Variable{Name: "state"}, Dim: &syntax.Literal{LitKind: syntax.LitString, Raw: "not-quoted"}},
		&syntax.ArrayDimFetch{Var: &syntax.Variable{Name: "state"}, Dim: &syntax.Literal{LitKind: syntax.LitInt, Raw: "99999999999999999999999999"}},
	} {
		if _, _, ok := growPath(e); ok {
			t.Fatalf("invalid literal path accepted: %+v", e)
		}
	}
	part := growthPart{param: 0, path: "", excluded: map[string]bool{}, grown: map[string]syntax.Span{"/5:notes": {Start: 1, End: 2}, "/5:other": {Start: 3, End: 4}}}
	for _, location := range []string{"", "/5:notes", "/7:context"} {
		g, c, e := growthGuardModel(t, `<?php function probe($state){return $state['notes'];}`)
		p := part
		p.location = location
		got := g.value(c, e, growthState{"$state": {p}})
		if location == "/7:context" && len(got) != 0 {
			t.Fatal("unrelated container projected", got)
		}
		for _, v := range got {
			if _, bad := v.grown["/5:other"]; bad && location == "" {
				t.Fatal("unrelated growth survived projection", got)
			}
		}
	}
	for _, expression := range []string{`[&$state]`, `[...$state]`, `[$key=>$state]`, `1`, `$state+1`} {
		g, c, e := growthGuardModel(t, `<?php function probe($state,$key){return `+expression+`;}`)
		if got := g.value(c, e, growthState{"$state": {part}}); len(got) != 0 {
			t.Fatalf("unsupported value retained origin: %s %+v", expression, got)
		}
	}
	g, c, _ := growthGuardModel(t, `<?php function probe($state){return $state;}`)
	if g.value(c, nil, nil) != nil {
		t.Fatal("nil value")
	}
	if g.value(c, &syntax.Array{Items: []*syntax.ArrayItem{nil}}, nil) != nil {
		t.Fatal("recovered nil item")
	}
}

func TestGrowthReturnedOriginsAndDispatchGuards(t *testing.T) {
	g, c, e := growthGuardModel(t, `<?php function wrap($state){return $state;}function probe($state){return wrap();}`)
	g.returns["wrap"] = []growthSink{{param: 0}}
	if got := g.value(c, e, nil); len(got) != 0 {
		t.Fatal("missing argument bound", got)
	}
	g, c, e = growthGuardModel(t, `<?php class Box{public function wrap($state){return $state;}function probe($state){return $this->wrap($state);}}`)
	g.returns["box::wrap"] = []growthSink{{param: 0, path: "/5:notes", location: "/7:context", excluded: []string{"/5:other"}}}
	got := g.value(c, e, growthState{"$state": {{param: 0, excluded: map[string]bool{}, grown: map[string]syntax.Span{"/5:notes": {}}}}})
	if len(got) != 1 || !got[0].conditional || !got[0].excluded["?dispatch"] {
		t.Fatal(got)
	}
	for _, source := range []string{
		`<?php function probe($state){return missing($state);}`,
		`<?php class Box{function probe($state,$name){return $this->$name($state);}}`,
		`<?php class Box{function probe($state){return $this->missing($state);}}`,
		`<?php function probe($state){return parent::missing($state);}`,
		`<?php class Box{function probe($state){return parent::missing($state);}}`,
	} {
		g, c, e := growthGuardModel(t, source)
		if got := g.target(c, e); got != nil {
			t.Fatalf("unknown target accepted: %s %+v", source, got)
		}
	}
	g, c, e = growthGuardModel(t, `<?php class Base{protected function wrap($state){return $state;}}class Box extends Base{function probe($state){return parent::wrap($state);}}`)
	if g.target(c, e) == nil || g.conditional(c, e) {
		t.Fatal("lexical parent dispatch not resolved")
	}
	g, c, e = growthGuardModel(t, `<?php class Box{private function wrap($state){return $state;}function probe($state){return $this->wrap($state);}}`)
	target := g.target(c, e)
	if target == nil {
		t.Fatal("known private target")
	}
	g.scan.calls[target.key] = append(g.scan.calls[target.key], target)
	if g.target(c, e) != nil {
		t.Fatal("ambiguous target accepted")
	}
}

func TestGrowthProcessDeduplicationAndDefensiveWalk(t *testing.T) {
	g, c, e := growthGuardModel(t, `<?php function probe($state){return $state;}`)
	p := growthPart{param: 0, excluded: map[string]bool{"?dispatch": true, "?configured-exclusion": true}, grown: map[string]syntax.Span{"/5:notes": {Start: 1, End: 2}}}
	g.process(c, e, []growthPart{p}, c.body, true, "known")
	g.process(c, e, []growthPart{p}, c.body, true, "known")
	if len(g.facts[c.file.Path]) != 1 {
		t.Fatal("duplicate finding", g.facts)
	}
	if got := g.walk(c, nil, nil, nil, true); got != nil {
		t.Fatal("nil walk changed state")
	}
}

func TestGrowthMutationAndOverwriteBoundaries(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int
	}{
		{`$state['notes'][]=$item;$reader=fn()=>$state;echo serialize($state);`, 1},
		{`$state['notes'][]=$item;$scratch[$key]=1;echo serialize($state);`, 1},
		{`$state['notes'][]=$item;$state[$key]=1;echo serialize($state);`, 0},
		{`$state['notes'][]=$item;$$key=1;echo serialize($state);`, 0},
		{`if(false){}else{$state['notes'][]=$item;}echo serialize($state);`, 1},
		{`$state['notes'][]=$item;$state['notes']=[];echo serialize($state);`, 0},
		{`$state['notes'][]=$item;$state['other']=1;echo serialize($state);`, 1},
		{`$state['notes'][]=$item;unset($$key);echo serialize($state);`, 0},
	} {
		source := `<?php function collect($items,$key){$state=[];foreach($items as $item){` + tt.body + `}}`
		facts := growthTestFacts(source)
		if len(facts) != tt.want {
			t.Fatalf("%s: %+v", tt.body, facts)
		}
	}
}

func TestGrowthPruneSubtreeAndMissingSinkArguments(t *testing.T) {
	g, c, _ := growthGuardModel(t, `<?php function probe(&$state){unset($state['notes']);return $state;}`)
	g.appends[c.key] = []growthAppend{{param: 0, path: "/5:notes"}}
	g.pruneAppends(c)
	if len(g.appends[c.key]) != 0 {
		t.Fatal("unset subtree retained append contract")
	}
	g, c, _ = growthGuardModel(t, `<?php function emit($state){echo serialize($state);}function probe(){return emit();}`)
	g.sinks["emit"] = []growthSink{{param: 0}}
	g.walk(c, c.body, growthState{}, nil, true)
	if len(g.facts[c.file.Path]) != 0 {
		t.Fatal("missing sink argument manufactured origin")
	}
}
