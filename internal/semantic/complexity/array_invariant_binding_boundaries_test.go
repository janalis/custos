package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestArrayScalarDomainBoundaries(t *testing.T) {
	for _, tt := range []struct {
		params, setup, expr string
		want                uint8
	}{
		{"", "", "'x'", elementString},
		{"", "", "1", elementInt},
		{"", "", "-1", elementInt},
		{"", "", "1.5", 0},
		{"", "", "[]", 0},
		{"$v", "", "$v", 0},
		{"string $v", "", "$v", elementString},
		{"int $v", "", "$v", elementInt},
		{"bool $v", "", "$v", 0},
		{"string &$v", "", "$v", 0},
		{"string ...$v", "", "$v", 0},
		{"", "$v='x';", "$v", elementString},
		{"", "$x='x';$v=$x;", "$v", elementString},
		{"", "$v='x';$v='y';", "$v", 0},
		{"", "$v='x';$v[0]='y';", "$v", 0},
		{"$x", "$v=&$x;", "$v", 0},
		{"string $v", "", "$$v", 0},
		{"", "", "$_GET", 0},
		{"", "", "$this", 0},
		{"string $v", "", "$v[0]", 0},
	} {
		m, c, e := scanRegressionModel(t, `<?php function probe(`+tt.params+`){`+tt.setup+`return `+tt.expr+`;}`)
		s := m.stringLoopSummary(c)
		if got := m.arrayScalarDomain(s, e, e, map[string]bool{}); got != tt.want {
			t.Fatal(tt, got)
		}
		s.remaining = 0
		if got := m.arrayScalarDomain(s, e, e, map[string]bool{}); got != 0 {
			t.Fatal("budget", tt, got)
		}
	}
	m, c, e := scanRegressionModel(t, `<?php function probe(string $v){return $v;}`)
	s := m.stringLoopSummary(c)
	if m.arrayScalarDomain(s, e, e, map[string]bool{"$v": true}) != 0 {
		t.Fatal("cycle")
	}
	m, c, e = scanRegressionModel(t, `<?php function probe($other,string $v){return $v;}`)
	s = m.stringLoopSummary(c)
	s.remaining = 2
	if m.arrayScalarDomain(s, e, e, map[string]bool{}) != 0 || s.complete {
		t.Fatal("parameter budget")
	}
	m, c, e = scanRegressionModel(t, `<?php function probe(){$v='x';$other=1;return $v;}`)
	s = m.stringLoopSummary(c)
	s.remaining = 3
	if m.arrayScalarDomain(s, e, e, map[string]bool{}) != 0 || s.complete {
		t.Fatal("write proof budget")
	}
}

func TestArrayWritesClearBoundaries(t *testing.T) {
	m, c, e := scanRegressionModel(t, `<?php function probe($items){$a=[];foreach($items as$v){$a[]='x';}return $a;}`)
	var loop syntax.Node
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.Foreach); ok {
			loop = n
		}
		return true
	})
	for _, tt := range []struct {
		root          string
		after, before uint32
		loop          syntax.Node
		want          bool
	}{
		{"$missing", 0, e.Span().End, nil, true},
		{"$a", 0, e.Span().End, nil, false},
		{"$a", e.Span().End, e.Span().End, nil, true},
		{"$a", e.Span().End, e.Span().End, loop, false},
	} {
		s := m.stringLoopSummary(c)
		if got := m.arrayWritesClear(s, tt.root, tt.after, tt.before, tt.loop); got != tt.want {
			t.Fatal(tt, got)
		}
	}
	s := m.stringLoopSummary(c)
	s.remaining = 0
	if m.arrayWritesClear(s, "$a", 0, e.Span().End, nil) || s.complete {
		t.Fatal("incomplete writes")
	}
}

func TestArrayScalarLoopWritesAndBudget(t *testing.T) {
	for _, tt := range []struct {
		write string
		want  uint8
	}{
		{"", elementString}, {`$part='changed';`, 0},
	} {
		m, c, _ := scanRegressionModel(t, `<?php function probe(string $part,$items){foreach($items as$v){$out=[$part];`+tt.write+`}}`)
		var e syntax.Expr
		syntax.Inspect(c.body, func(n syntax.Node) bool {
			if item, ok := n.(*syntax.ArrayItem); ok {
				e = item.Value
			}
			return true
		})
		s := m.stringLoopSummary(c)
		if got := m.arrayScalarDomain(s, e, e, map[string]bool{}); got != tt.want {
			t.Fatal(tt, got)
		}
		s = m.stringLoopSummary(c)
		s.remaining = 1
		if m.arrayScalarDomain(s, e, e, map[string]bool{}) != 0 || s.complete {
			t.Fatal("loop effect budget")
		}
	}
}
