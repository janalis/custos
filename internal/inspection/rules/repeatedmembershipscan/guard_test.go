package repeatedmembershipscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestStatementShapes(t *testing.T) {
	for _, src := range []string{"<?php ;", "<?php {}", "<?php {;}", "<?php {;;}"} {
		f := syntax.ParseBest("shape.php", []byte(src), syntax.Options{})
		only(f.Stmts[0])
	}
	variable(nil)
}

func TestRegionFixPreservesDifferentResults(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	src := "<?php function overlaps(array $xs, array $ys) { foreach($xs as $x) { if(in_array($x,$ys,true)) {return true;} } return false; }"
	for _, change := range [][2]string{{"{", "{ $extra = 1;"}, {"array $xs, array $ys", "array $ys, array $xs"}, {"return false;", "return true;"}, {"return false;", "echo 1;"}, {"return true;", "return false;"}} {
		text := strings.Replace(src, change[0], change[1], 1)
		f := syntax.ParseBest("guard.php", []byte(text), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(text, f.Errors)
		}
		for _, finding := range e.Analyze(f) {
			if len(finding.Fixes) != 1 {
				t.Errorf("missing region fix for %s", text)
			}
		}
	}
}
