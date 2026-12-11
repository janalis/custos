package quadraticduplicatesearch

import (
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

func TestDuplicateCollectionOverwrite(t *testing.T) {
	src := "<?php function f(array $xs) { foreach($xs as $i=>$xs) { foreach($xs as $j=>$y) { if($i!==$j && $xs===$y) {return true;} } } return false; }"
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestDuplicateNeedsConditionalComparison(t *testing.T) {
	src := "<?php function f(array $xs) { foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { return true; } } return false; }"
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Analyze(syntax.ParseBest("guard.php", []byte(src), syntax.Options{})); len(got) != 0 {
		t.Fatal(got)
	}
}
