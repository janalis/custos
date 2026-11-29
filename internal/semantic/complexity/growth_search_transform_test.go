package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestCollectionCandidateLoopIndex(t *testing.T) {
	g, c, _ := reductionModel(t, `<?php function total($a){return array_sum($a);} function probe($items){$a=[];foreach($items as$v){$a[]=1;}foreach($items as$v){total($a);}}`)
	first := c.body.Stmts[1]
	second := c.body.Stmts[2]
	if !g.collectionLoopRelevant(c, first) || !g.collectionLoopRelevant(c, second) || !g.collectionLoopRelevant(c, second) {
		t.Fatal("earlier retained entries were excluded from the candidate loop proof")
	}
	g, c, _ = reductionModel(t, `<?php function helper($a){return count($a);}function probe($items){foreach($items as$v){helper($items);}}`)
	if g.collectionLoopRelevant(c, c.body.Stmts[0]) {
		t.Fatal("unrelated helper woke collection proof")
	}
	// Exhaustion cannot publish a partially indexed result.
	body := g.collectionBody(c)
	body.loops = nil
	body.sites = make([]collectionSite, 8194)
	for i := range body.sites {
		body.sites[i] = collectionSite{native: true, node: c.body.Stmts[0].(*syntax.Foreach).Body}
	}
	if g.collectionLoopRelevant(c, c.body.Stmts[0]) || g.budget >= 0 {
		t.Fatal("ancestor budget was not explicit")
	}
	g.budget = 8192
	if g.collectionLoopRelevant(c, c.body.Stmts[0]) || g.budget >= 0 {
		t.Fatal("partial index escaped on a later summary pass")
	}
}

func TestEmptyAppendPruningAndDynamicUnset(t *testing.T) {
	g, c, _ := reductionModel(t, `<?php function probe(&$a,$key){$a[]=1;$nested=function(){};unset($a[$key]);}`)
	before := g.budget
	g.pruneAppends(c)
	if g.budget != before {
		t.Fatal("empty effect set walked the body")
	}
	g.appends[c.key] = []growthAppend{{param: 0}}
	g.pruneAppends(c)
	if len(g.appends[c.key]) != 0 {
		t.Fatal("dynamic unset preserved a retained append effect")
	}
}

func TestConsumerTryControlBarrier(t *testing.T) {
	for _, tt := range []struct {
		body     string
		terminal bool
	}{
		{`try{return;}finally{}`, true},
		{`try{throw new Exception;}catch(Exception $e){}`, true},
		{`try{$x=1;}finally{return;}`, true},
		{`try{$x=1;}finally{}`, false},
		{`try{$x=1;}catch(Exception $e){return;}`, false},
	} {
		_, c, _ := reductionModel(t, `<?php function probe(){`+tt.body+`}`)
		if got := consumerTerminal(c.body.Stmts[0]); got != tt.terminal {
			t.Fatal(tt, got)
		}
	}
}
