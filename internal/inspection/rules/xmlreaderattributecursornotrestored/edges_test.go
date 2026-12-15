package xmlreaderattributecursornotrestored

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestEdges(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{"function f(XMLReader $r){if($r->moveToAttribute('x')){$r->nodeType == XMLReader::ELEMENT; $r->other===XMLReader::ELEMENT;$r->nodeType===DOMNode::ELEMENT_NODE;$r->nodeType===XMLReader::ATTRIBUTE;}}", 0},
		{"function f(XMLReader $r,XMLReader $other){if($r->moveToAttribute('x')){$other->nodeType===XMLReader::ELEMENT;}}", 0},
		{"function f(XMLReader $r){if($flag){$r->nodeType===XMLReader::ELEMENT;}}", 0},
		{"function f(XMLReader $r){if($r->moveToFirstAttribute()){XMLReader::ELEMENT===$r->nodeType;}}", 1},
	} {
		t.Run(tc.src, func(t *testing.T) {
			e := ruletest.Engine(t, New(), 0)
			f := syntax.Parse("edges.php", []byte("<?php "+tc.src), syntax.Options{})
			got := e.Analyze(f)
			if len(got) != tc.want {
				t.Fatalf("got %d want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
