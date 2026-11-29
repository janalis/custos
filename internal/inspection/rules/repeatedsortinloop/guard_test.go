package repeatedsortinloop

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestKeySortHasNoIndexedFix(t *testing.T) {
	src := `<?php function ordered(array $xs,array $ys){foreach($xs as $x){ksort($ys);}return $ys;}`
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	got := e.Analyze(syntax.ParseBest("sort.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}

func TestOldPHPSortHasNoFix(t *testing.T) {
	src := `<?php function ordered(array $xs,array $ys){foreach($xs as $x){sort($ys);}return $ys;}`
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{PHP: phpversion.PHP74, Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	got := e.Analyze(syntax.ParseBest("sort.php", []byte(src), syntax.Options{}))
	if len(got) != 1 || len(got[0].Fixes) != 0 {
		t.Fatal(got)
	}
}
