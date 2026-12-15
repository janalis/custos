package domshallowimportdropsdescendants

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
		{"$s=new DOMDocument();$s->loadXML('<list/>');$d=new DOMDocument();$d->importNode($s->documentElement);", 0},
		{"$s=new DOMDocument();$s->loadXML('<list><item/></list>');$d=new DOMDocument();$d->importNode(node:$s->documentElement);", 1},
		{"$s=new DOMDocument();$s->loadXML('<list><item/></list>');$d=new DOMDocument();$d->importNode($s->documentElement,false);", 1},
		{"$s=new DOMDocument();$d=new DOMDocument();$d->importNode($s->documentElement,$deep);", 0},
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
