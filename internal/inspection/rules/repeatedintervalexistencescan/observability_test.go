package repeatedintervalexistencescan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestFileLineObservabilityPreventsRewrite(t *testing.T) {
	for _, src := range []string{original + "\nfunction observed(){return __LINE__;}", "<?php function observed(){return __line__;}\n" + strings.TrimPrefix(original, "<?php ")} {
		f := syntax.ParseBest("line.php", []byte(src), syntax.Options{})
		got := engine(t, phpversion.PHP80).Analyze(f)
		if len(got) != 1 || len(got[0].Fixes) != 0 {
			t.Fatalf("source lines are observable: %+v", got)
		}
		first, second := hasObservableSource(f), hasObservableSource(f)
		if !first || !second {
			t.Fatal("line barrier not memoized")
		}
	}
	src := original + "\nfunction textOnly(){return '__LINE__';} /* __LINE__ */"
	f := syntax.ParseBest("text.php", []byte(src), syntax.Options{})
	got := engine(t, phpversion.PHP80).Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 1 || hasObservableSource(f) {
		t.Fatalf("line-like text is not observable: %+v", got)
	}
}
