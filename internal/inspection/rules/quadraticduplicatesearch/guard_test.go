package quadraticduplicatesearch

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

func TestFixRequiresRecognizedResults(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	src := "<?php function duplicates(array $xs) { foreach($xs as $i=>$x) { foreach($xs as $j=>$y) { if($i!==$j && $x===$y) {return true;} } } return false; }"
	for _, change := range [][2]string{{"array $xs", "array $other"}, {"return false;", "return true;"}, {"return false;", "echo 1;"}} {
		text := strings.Replace(src, change[0], change[1], 1)
		f := syntax.ParseBest("guard.php", []byte(text), syntax.Options{})
		if len(f.Errors) != 0 {
			t.Fatal(text, f.Errors)
		}
		for _, finding := range e.Analyze(f) {
			if len(finding.Fixes) > 0 {
				t.Errorf("unexpected fix for %s", text)
			}
		}
	}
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
