package iteratormaterializationkeycollision

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestBeforeLanguageFeature(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP54)
	got := e.Analyze(syntax.Parse("old.php", []byte("<?php function rows(){yield 'k'=>1;yield 'k'=>2;} iterator_to_array(rows());"), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("old version produced findings: %+v", got)
	}
}
