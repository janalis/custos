package growingarraymerge

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestFixRequiresRecognizedResults(t *testing.T) {
	e, err := analysis.NewEngine([]analysis.Rule{New()}, analysis.Config{Only: []string{New().ID()}})
	if err != nil {
		t.Fatal(err)
	}
	src := "<?php function collect(array $xs) { $out=[]; foreach($xs as $x) { $out=array_merge($out,[$x]); } return $out; }"
	for _, change := range [][2]string{{"$out=[]; ", ""}, {"$out=array_merge", "$out=/* preserve */array_merge"}} {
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

func TestOutsideLoop(t *testing.T) {
	f := syntax.ParseBest("shape.php", []byte("<?php array_merge([],[]);"), syntax.Options{})
	if loopOf(f.Stmts[0]) != nil {
		t.Fatal("loop outside scope")
	}
}
