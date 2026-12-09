package flow

import (
	"fmt"
	"strings"
	"testing"
)

// A scope that runs out of a budget while evaluating says so, even when an
// unresolved call already left a gap of another kind.
func TestSpentBudgetsAreGaps(t *testing.T) {
	for _, tc := range []struct {
		pairs int
		spent bool
	}{{1000, false}, {1800, true}} {
		var b strings.Builder
		for i := range tc.pairs {
			if i > 0 {
				b.WriteString(" && ")
			}
			fmt.Fprintf(&b, "$v%d && g($v%d)", i, i)
		}
		e, f := environment(t, `function t() { $x = $_GET['x']; if (`+b.String()+`) { exec($x); } }`, nil)
		e.Tainted(argument(callsNamed(f, "exec")[0]), Shell)
		spent := false
		for _, gap := range e.Gaps() {
			spent = spent || gap.Reason == "flow-budget"
		}
		if spent != tc.spent {
			t.Errorf("%d pairs: flow-budget gap %v, gaps %v", tc.pairs, spent, e.Gaps())
		}
	}
}

// An expression nested past the evaluation depth is a spent budget as well.
func TestDeepExpressionsAreGaps(t *testing.T) {
	deep := "$x"
	for range MaxDepth * 9 {
		deep = "h(" + deep + ")"
	}
	e, f := environment(t, `function t() { $x = $_GET['x']; g($x); $y = `+deep+`; exec($x); }`, nil)
	e.Tainted(argument(callsNamed(f, "exec")[0]), Shell)
	spent := false
	for _, gap := range e.Gaps() {
		spent = spent || gap.Reason == "flow-budget"
	}
	if !spent {
		t.Errorf("no flow-budget gap in %v", e.Gaps())
	}
}
