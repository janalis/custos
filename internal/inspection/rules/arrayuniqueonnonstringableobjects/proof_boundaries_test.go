package arrayuniqueonnonstringableobjects

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestRuleContract(t *testing.T) {
	r := New()
	if r.ID() != "ArrayUniqueOnNonStringableObjects" || len(r.Kinds()) == 0 {
		t.Fatal("invalid rule contract")
	}
	if s, ok := r.(interface{ Semantic() }); ok {
		s.Semantic()
	}
	if f, ok := r.(interface{ Flow() }); ok {
		f.Flow()
	}
}

func TestProofBoundaries(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{{"count([1]);", 0}, {"array_unique($unknown);", 0}, {"array_unique([new Missing]);", 0}, {"array_unique([$unknown]);", 0}, {"array_unique([new $name]);", 0}, {"class C {function __toString(){return \"c\";}} array_unique([new C]);", 0}} {
		e := ruletest.Engine(t, New(), 0)
		findings := e.Analyze(syntax.Parse("test.php", []byte("<?php "+tc.src), syntax.Options{}))
		if len(findings) != tc.want {
			t.Errorf("%s: got %d findings, want %d", tc.src, len(findings), tc.want)
		}
	}
}
