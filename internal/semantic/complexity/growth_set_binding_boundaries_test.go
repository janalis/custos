package complexity

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestSetBindingProofBoundaries(t *testing.T) {
	for _, tt := range []struct {
		body string
		want bool
	}{
		{`return $other;`, true},
		{`$other=['x'];return $other;`, true},
		{`$other='x';return $other;`, false},
		{`$other=$input;return $other;`, false},
		{`$other=['x'];$other=['y'];return $other;`, false},
		{`$other=&$input;return $other;`, false},
		{`$other.='x';return $other;`, false},
		{`foreach($input as$other){}return $other;`, false},
		{`if($input){$other=['x'];}return $other;`, false},
		{`return $other;$other=['x'];`, false},
		{`$other=['x'];$other[]=1;return $other;`, false},
		{`global $other;return $other;`, false},
	} {
		g, c, e := reductionModel(t, `<?php function probe(array $input){`+tt.body+`}`)
		variable := e.(*syntax.Variable)
		for range 2 {
			if got := g.stableSetBinding(c, variable, nil, e); got != tt.want {
				t.Fatal(tt, got)
			}
		}
	}
	g, c, e := reductionModel(t, `<?php function probe($input){return $input;}`)
	for _, v := range []*syntax.Variable{{Name: "_GET"}, {Name: "input", NameExpr: e}} {
		if g.setBindingProof(c, v, nil, e) {
			t.Fatal("unknown binding", v)
		}
	}
	g, c, e = reductionModel(t, `<?php function probe(){`+strings.Repeat(`$x=1;`, 3000)+`return $other;}`)
	if g.setBindingProof(c, e.(*syntax.Variable), nil, e) {
		t.Fatal("incomplete body")
	}
}

func TestSetBindingDimensionWriteTiming(t *testing.T) {
	g, c, _ := reductionModel(t, `<?php function probe(array $other,$items){$other[]=1;foreach($items as$v){return $other;}}`)
	var value *syntax.Variable
	var loop *syntax.Foreach
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Return:
			value = x.Expr.(*syntax.Variable)
		case *syntax.Foreach:
			loop = x
		}
		return true
	})
	if !g.setBindingProof(c, value, loop, value) {
		t.Fatal("write before loop is stable")
	}
	g.budget = 0
	if g.setBindingProof(c, value, loop, value) {
		t.Fatal("budget exhaustion")
	}
	g, c, _ = reductionModel(t, `<?php function probe(array $other,$items){foreach($items as$v){$other[]=1;return $other;}}`)
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Return:
			value = x.Expr.(*syntax.Variable)
		case *syntax.Foreach:
			loop = x
		}
		return true
	})
	if g.setBindingProof(c, value, loop, value) {
		t.Fatal("write inside loop")
	}
}
