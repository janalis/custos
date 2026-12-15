package unpackbuffertooshort

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestVersion155(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.MustParse("5.3"))
	got := e.Analyze(syntax.Parse("test.php", []byte("<?php unpack('Jvalue','x');"), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("unsupported contract: %+v", got)
	}
}

func TestVersion508(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.MustParse("5.3"))
	got := e.Analyze(syntax.Parse("test.php", []byte("<?php unpack('Nvalue','xxxx',1);"), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("unsupported contract: %+v", got)
	}
}
