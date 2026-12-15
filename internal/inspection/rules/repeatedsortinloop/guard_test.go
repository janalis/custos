package repeatedsortinloop

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestKeySortHasNoIndexedFix(t *testing.T) {
	src := `<?php function ordered(array $xs,array $ys){foreach($xs as $x){ksort($ys);}return $ys;}`
	e := ruletest.Engine(t, New(), 0)
	got := e.Analyze(syntax.ParseBest("sort.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestOldPHPSortHasNoFix(t *testing.T) {
	src := `<?php function ordered(array $xs,array $ys){foreach($xs as $x){sort($ys);}return $ys;}`
	e := ruletest.Engine(t, New(), phpversion.PHP74)
	got := e.Analyze(syntax.ParseBest("sort.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}
