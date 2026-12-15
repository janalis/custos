package repeatedvaluefrequencyscan

import (
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestFileLineObservabilityPreventsRewrite(t *testing.T) {
	for _, src := range []string{example + "\nfunction observed(){return __LINE__;}", "<?php function observed(){return __line__;}\n" + strings.TrimPrefix(example, "<?php ")} {
		f := syntax.ParseBest("line.php", []byte(src), syntax.Options{})
		got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f)
		if len(got) != 0 {
			t.Fatalf("source lines are observable: %+v", got)
		}
		first, second := astquery.ObservableSource(f), astquery.ObservableSource(f)
		if !first || !second {
			t.Fatal("line barrier not memoized")
		}
	}
	src := example + "\nfunction textOnly(){return '__LINE__';} /* __LINE__ */"
	f := syntax.ParseBest("text.php", []byte(src), syntax.Options{})
	got := ruletest.Engine(t, New(), phpversion.PHP80).Analyze(f)
	if len(got) != 1 || len(got[0].Fixes) != 0 || astquery.ObservableSource(f) {
		t.Fatalf("line-like text is not observable: %+v", got)
	}
}
