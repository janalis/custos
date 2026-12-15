package arrowfunctioncapturedcounter

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestBeforeLanguageFeature(t *testing.T) {
	e := ruletest.Engine(t, New(), phpversion.PHP73)
	got := e.Analyze(syntax.Parse("old.php", []byte("<?php $n=0; $f=fn()=>++$n; echo $f(),$f();"), syntax.Options{}))
	if len(got) != 0 {
		t.Fatalf("old version produced findings: %+v", got)
	}
}
