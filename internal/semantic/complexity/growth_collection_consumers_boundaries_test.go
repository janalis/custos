package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/index"
)

func reductionModel(t testing.TB, source string) (*growthModel, *scanCallable, syntax.Expr) {
	t.Helper()
	g, c, e := growthGuardModel(t, source)
	if e == nil {
		syntax.Inspect(c.body, func(n syntax.Node) bool {
			if ret, ok := n.(*syntax.Return); ok {
				e = ret.Expr
			}
			return true
		})
	}
	return g, c, e
}

func TestReductionLiteralAndPredicateProofs(t *testing.T) {
	for _, tt := range []struct {
		expr string
		kind uint8
	}{{`1`, elementInt}, {`-1`, elementInt}, {`+1`, elementInt}, {`'x'`, elementString}, {`+'3'`, 0}, {`1.5`, 0}, {`$v`, 0}} {
		g, _, e := reductionModel(t, `<?php function probe($v){return `+tt.expr+`;}`)
		if got := g.collectionLiteralKind(e); got != tt.kind {
			t.Fatal(tt.expr, got)
		}
	}
	g, c, _ := reductionModel(t, `<?php function probe($v){return $v;}`)
	for _, literal := range []*syntax.Literal{{LitKind: syntax.LitString, Raw: "unquoted"}, {LitKind: syntax.LitInt, Raw: "999999999999999999999999999"}} {
		if g.collectionLiteralKind(literal) != 0 {
			t.Fatal(literal)
		}
	}
	for _, tt := range []struct {
		guard string
		kind  uint8
	}{{`true`, 0}, {`is_int($v)`, elementInt}, {`is_string($v)`, elementString}, {`is_int($other)`, 0}, {`unknown($v)`, 0}, {`is_int($v)&&is_int($v)`, elementInt}, {`is_int($v)&&true`, elementInt}, {`true&&is_string($v)`, elementString}, {`(is_int($v)&&is_string($v))&&true`, elementImpossible}} {
		g, c, e := reductionModel(t, `<?php function probe($v,$other){return `+tt.guard+`;}`)
		if got := g.collectionGuard(c, e, "$v"); got != tt.kind {
			t.Fatal(tt.guard, got)
		}
	}
	for _, item := range []*syntax.ArrayItem{nil, {ByRef: true}, {Unpack: true}} {
		if proof := g.collectionLiteralElements(c, &syntax.Array{Items: []*syntax.ArrayItem{item}}); proof.kind != 0 {
			t.Fatal(proof)
		}
	}
}

func TestReductionBindingsAndInvalidation(t *testing.T) {
	for _, tt := range []struct {
		source string
		kind   uint8
	}{
		{`<?php function probe(int $v){return $v;}`, elementInt},
		{`<?php function probe(string $v){return $v;}`, elementString},
		{`<?php function probe(){ $v=1;return $v;}`, elementInt},
		{`<?php function probe(){ $v=1;$v=2;return $v;}`, 0},
		{`<?php function probe(){extract([]);$v=1;return $v;}`, 0},
		{`<?php function probe(){global $v;return $v;}`, 0},
		{`<?php function probe(int $v){if(is_int($v)){return $v;}}`, elementInt},
		{`<?php function probe(int $v){if(is_string($v)){return $v;}}`, 0},
	} {
		g, c, e := reductionModel(t, tt.source)
		variable, ok := e.(*syntax.Variable)
		if !ok {
			t.Fatal(tt.source)
		}
		if got := g.collectionBindingKind(c, variable, e); got != tt.kind {
			t.Fatal(tt.source, got)
		}
	}
	g, c, e := reductionModel(t, `<?php function probe($v){`+strings.Repeat(`echo 1;`, 9000)+`return $v;}`)
	if g.collectionBindingKind(c, e.(*syntax.Variable), e) != 0 || !g.collectionBody(c).unknown {
		t.Fatal("incomplete binding inventory")
	}
}

func TestReductionModesAndSeparatorProofs(t *testing.T) {
	for _, tt := range []struct {
		source string
		want   bool
	}{
		{`<?php function probe(){return SORT_STRING;}`, true},
		{`<?php namespace N;function probe(){return SORT_STRING;}`, true},
		{`<?php namespace N;const SORT_STRING=0;function probe(){return SORT_STRING;}`, false},
		{`<?php function probe(){return SORT_NUMERIC;}`, false},
		{`<?php function probe(){return UNKNOWN_MODE;}`, false},
		{`<?php function probe(){return 2;}`, false},
	} {
		g, c, e := reductionModel(t, tt.source)
		if got := g.collectionStringFlag(c, e); got != tt.want {
			t.Fatal(tt.source, got)
		}
	}
	g, c, e := reductionModel(t, `<?php function probe(){return SORT_STRING;}`)
	if g.collectionStringFlag(c, &syntax.ConstFetch{}) {
		t.Fatal("missing constant name")
	}
	g.scan.ix.Add(&index.FileSymbols{Path: "builtin.php", Constants: []*index.Constant{{FQN: "SORT_STRING", Builtin: true}}})
	if !g.collectionStringFlag(c, e) {
		t.Fatal("indexed native string mode")
	}
	if got := collectionMergeSeparators([]int{1}, []int{1, 2, 2}); len(got) != 2 {
		t.Fatal(got)
	}
	for _, expr := range []string{`1`, `$_GET`, `$$v`, `$missing`} {
		g, c, e := reductionModel(t, `<?php function probe($v){return `+expr+`;}`)
		if _, ok := g.collectionSeparator(c, e, nil, nil, e); ok {
			t.Fatal(expr)
		}
	}
	g, c, e = reductionModel(t, `<?php function probe(string $separator){return $separator;}`)
	state := growthState{"$separator": {{param: 0, stringOnly: true, excluded: map[string]bool{}, grown: map[string]syntax.Span{}}}}
	options, ok := g.collectionSeparator(c, e, state, nil, e)
	if !ok || len(options.separators) != 1 || options.separators[0] != 0 {
		t.Fatal(options, ok)
	}
	for _, part := range []growthPart{{param: -1}, {stringOnly: true, arrayOnly: true}, {stringOnly: true, conditional: true}, {stringOnly: true, location: "nested"}, {stringOnly: true, consumerContainer: true}} {
		if _, ok := g.collectionSeparator(c, e, growthState{"$separator": {part}}, nil, e); ok {
			t.Fatal("invalid native separator", part)
		}
	}
	for _, source := range []string{`<?php function probe(){ $separator='x';return $separator;}`} {
		g, c, e := reductionModel(t, source)
		_, ok := g.collectionSeparator(c, e, growthState{"$separator": {{param: -1, stringOnly: true}}}, nil, e)
		if !ok {
			t.Fatal(source)
		}
	}
	g, c, e = reductionModel(t, `<?php function probe(string $separator){return $separator;}`)
	g.budget = 0
	if _, ok := g.collectionSeparator(c, e, state, nil, e); ok {
		t.Fatal("separator proof exhausted budget")
	}
	g, c, e = reductionModel(t, `<?php function probe(string $separator){$capture=function()use(&$separator){};return $separator;}`)
	if _, ok := g.collectionSeparator(c, e, state, &syntax.For{}, e); ok {
		t.Fatal("reference-exposed separator")
	}
	g, c, e = reductionModel(t, `<?php function probe(string $separator){return $separator;}`)
	if _, ok := g.collectionForwardOptions(c, c, e, state, nil, growthSink{separators: []int{1}}, []syntax.Expr{e}); ok {
		t.Fatal("missing separator argument")
	}
	if _, ok := g.collectionForwardOptions(c, c, e, state, nil, growthSink{separators: []int{0}}, []syntax.Expr{&syntax.Literal{LitKind: syntax.LitInt, Raw: "1"}}); ok {
		t.Fatal("invalid separator argument")
	}
	if options, ok := g.collectionForwardOptions(c, c, e, state, nil, growthSink{separators: []int{0}}, []syntax.Expr{e}); !ok || len(options.separators) != 1 {
		t.Fatal(options, ok)
	}
}

func TestReductionNativeFormsAndForwarding(t *testing.T) {
	for _, source := range []string{
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';implode($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_product($a);min($a);max($a);}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]='x';array_unique($a,\SORT_STRING);}}`,
		`<?php function render(array $a,string $separator){return implode($separator,$a);}function f($items){$a=[];foreach($items as$v){$a[]='x';render($a,',');}}`,
		`<?php function f($items){$a=[];foreach($items as$v){$a[]=1;array_sum($a);serialize([$a]);}}`,
	} {
		if facts := reductionRegressionFacts(source); len(facts) == 0 {
			t.Fatal(source)
		}
	}
	g, c, e := reductionModel(t, `<?php function probe($separator,$values){return implode($separator,$values);}`)
	state := growthState{"$separator": {{arrayOnly: true}}, "$values": {{arrayOnly: true, elements: map[string]growthElements{"": {kind: elementString}}}}}
	if g.collectionReadOnly(c, e, state) {
		t.Fatal("array separator is not a native string")
	}
	g, c, e = reductionModel(t, `<?php function probe(string $separator){`+strings.Repeat(`echo 1;`, 9000)+`return $separator;}`)
	if _, ok := g.collectionSeparator(c, e, growthState{"$separator": {{param: 0, stringOnly: true}}}, nil, e); ok {
		t.Fatal("incomplete separator inventory")
	}
	g, c, e = reductionModel(t, `<?php function probe(){ $separator='x';$separator='y';$nested=function(){};return $separator;}`)
	if _, ok := g.collectionSeparator(c, e, growthState{"$separator": {{param: -1, stringOnly: true}}}, nil, e); ok {
		t.Fatal("multiple separator definitions were guessed")
	}
}

func TestReductionGrowthStateAndBudget(t *testing.T) {
	g, c, _ := reductionModel(t, `<?php function probe($items,$a){foreach($items as$v){$a[]=1;$a[]=2;$a[0]++;if(false){$a[]='never';}$nested=function(){};array_sum($a);}}`)
	loop := c.body.Stmts[0]
	state := growthState{"$a": {{arrayOnly: true, emptyArray: true, excluded: map[string]bool{}, grown: map[string]syntax.Span{}}}}
	state["$a"][0].elements = map[string]growthElements{"": {kind: elementEither}}
	state["$a"][0].grow("", syntax.Span{Start: 1, End: 2}, false)
	grown := g.collectionGrowth(c, loop, state)
	if grown["$a"][0].elements[""].kind != 0 {
		t.Fatal("incremented elements lost the conservative invalidation", grown)
	}
	g.budget = 0
	g.collectionGrowth(c, loop, state)
	// A reference helper carries a native element append into the caller domain.
	g, c, _ = reductionModel(t, `<?php function add(array &$a){$a[]=1;}function probe($items,$a){foreach($items as$v){add($a);array_sum($a);}}`)
	var site *syntax.Assign
	helper := g.scan.calls["add"][0]
	syntax.Inspect(helper.body, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok {
			site = a
		}
		return true
	})
	g.appends[helper.key] = []growthAppend{{param: 0, site: site}}
	carrier := collectionInitialPart(growthElements{kind: elementEither}, false)
	carrier.grow("", syntax.Span{Start: 1, End: 2}, false)
	grown = g.collectionGrowth(c, c.body.Stmts[0], growthState{"$a": {carrier}})
	if grown["$a"][0].elements[""].kind != elementInt {
		t.Fatal("known helper append domain", grown)
	}
	g.appends[helper.key] = []growthAppend{{param: 0}}
	g.collectionGrowth(c, c.body.Stmts[0], growthState{"$a": {carrier}})
	_, _, e := reductionModel(t, `<?php function probe(){return makeArray()[]=1;}`)
	g.collectionAppended(e.(*syntax.Assign), nil)
}

func TestReductionNonemptyForwardedRequirement(t *testing.T) {
	g, c, e := reductionModel(t, `<?php function probe(array $a){return min($a);}`)
	part := collectionInitialPart(growthElements{kind: elementInt}, false)
	part.param = 0
	part.grow("", syntax.Span{Start: 1, End: 2}, false)
	g.processConsumer(c, e, []growthPart{part}, &syntax.For{}, true, GrowingCollectionAggregate, "min", growthConsumerOptions{nonempty: true})
	if len(g.facts[c.file.Path]) != 0 {
		t.Fatal("an empty first call cannot establish repeated min work", g.facts)
	}
}

func TestReductionByteCounterMutationDoesNotEstablishGrowth(t *testing.T) {
	source := `<?php function f(string $text){$s='';for($i=0;$i<strlen($text);$i++){$i=1000000;$s.=$text[$i];strpos($s,'needle');}}`
	if got := processingFacts(source, GrowingStringRescan); len(got) != 0 {
		t.Fatal("out-of-range byte access is not proven nonempty", got)
	}
}

func TestReductionFormalArgumentCompatibility(t *testing.T) {
	for _, tt := range []struct {
		formal, arg string
		want        bool
	}{
		{`mixed $value`, `1`, true},
		{`array $value`, `[]`, true},
		{`array $value`, `1`, false},
		{`int $value`, `1`, true},
		{`int $value`, `'text'`, false},
		{`string $value`, `'text'`, true},
		{`string $value`, `1`, false},
		{`bool $value`, `true`, true},
		{`bool $value`, `false`, true},
		{`bool $value`, `1`, false},
		{`float $value`, `1.5`, true},
		{`float $value`, `'text'`, false},
		{`?int $value`, `1`, false},
		{`UnknownClass $value`, `1`, false},
	} {
		g, c, e := reductionModel(t, `<?php function helper(`+tt.formal+`){return 0;}function probe(){return helper(`+tt.arg+`);}`)
		target := g.scan.calls["helper"][0]
		if got := g.collectionArguments(c, target, scanCallArgs(e), e, nil); got != tt.want {
			t.Fatal(tt.formal, tt.arg, got)
		}
	}
}

func TestReductionRemainingProofBoundaries(t *testing.T) {
	g, _, e := reductionModel(t, `<?php function probe(){return makeArray();}`)
	if !g.collectionWriteback(e, e) {
		t.Fatal("unknown array producer must not prove an independent growing input")
	}
	g, c, e := reductionModel(t, `<?php function probe(string &$separator){return $separator;}`)
	state := growthState{"$separator": {{param: 0, stringOnly: true}}}
	if _, ok := g.collectionSeparator(c, e, state, nil, e); ok {
		t.Fatal("reference separator cannot be forwarded as stable")
	}
	g, c, e = reductionModel(t, `<?php function probe($separator){return $separator;}`)
	if options, ok := g.collectionSeparator(c, e, growthState{"$separator": {{param: 0}}}, nil, e); !ok || len(options.separators) != 1 {
		t.Fatal("untyped wrapper must retain the caller's separator requirement", options, ok)
	}
	g, c, e = reductionModel(t, `<?php function probe(string $separator){$separator.='x';return $separator;}`)
	if _, ok := g.collectionSeparator(c, e, state, nil, e); ok {
		t.Fatal("a compound definition is not a fixed separator")
	}
	positive := `<?php function f($items){$a=[];foreach($items as$v){$a['child'][]=1;array_sum($a['child']);}}`
	if got := reductionRegressionFacts(positive); len(got) != 1 {
		t.Fatal("fresh nested native integer carrier", got)
	}
	negative := `<?php function f($items){$a=[];foreach($items as$v){$a[0][]=1;$a[]=2;array_sum($a);}}`
	if got := reductionRegressionFacts(negative); len(got) != 0 {
		t.Fatal("a nested array write invalidates the outer integer domain", got)
	}
	g, c, _ = reductionModel(t, `<?php function probe($items){$a=[];foreach($items as$v){$a[]=1;array_sum($a);}}`)
	carrier := collectionInitialPart(growthElements{kind: elementEither}, false)
	carrier.grow("", syntax.Span{Start: 1, End: 2}, false)
	g.budget = 0
	g.collectionGrowth(c, c.body.Stmts[1], growthState{"$a": {carrier}})
	if g.budget >= 0 {
		t.Fatal("growth scan did not reserve work from the shared budget")
	}
}
