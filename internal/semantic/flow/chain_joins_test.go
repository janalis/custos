package flow

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

// The paths that leave a chain early are joined operand after operand. A
// binding offered again what it absorbed last is left as it is: joining
// it again would change nothing, which checkSeenJoins verifies here.
func TestChainJoinsAgainChangeNothing(t *testing.T) {
	checkSeenJoins.Store(true)
	defer checkSeenJoins.Store(false)
	before := seenChecked.Load()
	many := chain(100, "$v%d = f(); ", "")
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`function t() { $x = $_GET['x']; if (` + chain(100, "($v%d = f()) !== false", " && ") + `) { probe($x); } }`, true},
		{`function t() { $x = $_GET['x']; if (` + chain(100, "($v%d = f()) !== false", " && ") + ` && ($x = 'ls')) { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; ` + chain(100, "($v%d = $x . 'a')", " || ") + ` || probe($v99); }`, true},
		{`function t($c) { $x = $_GET['x']; ` + many + `if (` + chain(100, "($x = 'a%d')", " || ") + `) { probe($x); } }`, false},
		{`function t() { $x = 'ls'; ` + many + `if (f() || f() || f() || ($x = $_GET['y']) || f() || f()) { probe($x); } }`, true},
		{`function t() { $x = 'ls'; ` + many + `if (f() || f() || f() || ($x = $_GET['y']) && f() || f()) {} else { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; ` + chain(100, "($c%d = $c) && ($x = $x . 'a')", " and ") + ` and probe($x); }`, true},
		{`function t($c) { $x = 'ls'; if (` + chain(100, "($v%d = f()) !== false", " && ") + ` || ($x = $_GET['x'])) { probe($x); } }`, true},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%.80s: tainted %v, want %v", tc.src, got, tc.tainted)
		}
	}
	if seenChecked.Load() == before {
		t.Error("no join was left as it was")
	}
}

// The check fails a join that would have changed the binding it left as
// it is.
func TestSeenJoinsThatWouldChangeAreCaught(t *testing.T) {
	checkSeenJoins.Store(true)
	defer checkSeenJoins.Store(false)
	held := Value{Expr: &syntax.Literal{Raw: "1"}}
	other := Value{Expr: &syntax.Literal{Raw: "2"}}
	f, b := frame{vars: bindings{}}, frame{vars: bindings{}}
	f.setVar("x", held)
	b.setVar("x", other)
	defer func() {
		if recover() == nil {
			t.Error("a join that changed a binding left as it is was not caught")
		}
	}()
	f.absorbSeen(b, false, joinSeen{"x": {absorbed: other, result: held}})
}
