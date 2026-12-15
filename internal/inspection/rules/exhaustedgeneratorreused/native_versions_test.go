package exhaustedgeneratorreused

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestBeforeLanguageFeature(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP54)
	got := e.Analyze(syntax.Parse("old.php", []byte("<?php function values(){yield 1;} $g=values();iterator_to_array($g);foreach($g as $v){}"), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("old version produced findings: %+v", got)
	}
}
