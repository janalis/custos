package flow

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// An allow-list that held, identity tests of one variable against literals
// joined by `||` or negated and joined by `&&` that failed, leaves the
// variable one of the literals, in either operand order. Any other test
// among them proves nothing.
func TestAllowListsPinTheVariable(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`$x=$_GET['x']; if($x === 'a' || $x === 'b'){ probe($x); }`, false},
		{`$x=$_GET['x']; if('a' === $x || 'b' === $x){ probe($x); }`, false},
		{`$x=$_GET['x']; if($x === 'a' || $x === 'b' || $x === 'c'){ probe($x); }`, false},
		{`$x=$_GET['x']; if($x === 'a' or $x === 'b'){ probe($x); }`, false},
		{`$x=$_GET['x']; if(!($x !== 'a' && $x !== 'b')){ probe($x); }`, false},
		{`$x=$_GET['x']; if($x !== 'a' && $x !== 'b'){ return; } probe($x);`, false},
		{`$x=$_GET['x']; if($x !== 'a' && 'b' !== $x){ return; } probe($x);`, false},
		// A statement guard tests its left operand alone.
		{`$x=$_GET['x']; ($x === 'a' || $x === 'b') or die(); probe($x);`, false},
		{`$x=$_GET['x']; $x === 'a' || $x === 'b' or die(); probe($x);`, false},
		{`$x=$_GET['x']; ($x === 'a' || $x === 'b') || throw new E(); probe($x);`, false},
		{`$x=$_GET['x']; ($x !== 'a' && $x !== 'b') and throw new E(); probe($x);`, false},
		{`$x=$_GET['x']; ($x === 'a' || $x !== 'b') or die(); probe($x);`, true},
		// Only one operand tests the value, or one lets anything through.
		{`$x=$_GET['x']; if($x === 'a' || $y === 'b'){ probe($x); }`, true},
		{`$x=$_GET['x']; if($x === 'a' || $x !== 'b'){ probe($x); }`, true},
		{`$x=$_GET['x']; if($x === 'a' || is_string($x)){ probe($x); }`, true},
		{`$x=$_GET['x']; if($x !== 'a' && $x !== 'b'){ probe($x); }`, true},
		// The right operand replaces the value the left one tested.
		{`$x=$_GET['x']; if($x === 'a' || ($x = $_GET['y']) !== ''){ probe($x); }`, true},
		// Past the branch the value is what it was.
		{`$x=$_GET['x']; if($x === 'a' || $x === 'b'){ } probe($x);`, true},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted=%v", tc.src, got)
		}
	}
}

// A right operand that assigns and tests a value in place keeps what the
// relation between it and the left operand establishes.
func TestDisjunctionsKeepValuesAssignedInPlace(t *testing.T) {
	for _, tc := range []struct {
		src                        string
		nonFalse, nonNull, tainted bool
	}{
		{`$u = parse_url($a); if ($u === false || ($u = parse_url($b)) === false) { return; } probe($u);`, true, false, false},
		{`$u = f(); if ($u === null || ($u = g($u)) === false) { return; } probe($u);`, true, false, false},
		{`$n = next($l); if ($n === false || ($u = parse_url($n)) === false) { return; } probe($u);`, true, false, false},
		{`do { $n = next($l); } while ($n !== false && ($u = parse_url($n)) === false); if ($n === false) { return; } probe($u);`, true, false, false},
		{`$u = f(); if (!$u || ($u = g($u)) === null) { return; } probe($u);`, false, true, false},
		{`$x=$_GET['x']; if($x !== 'a' && ($x = $_GET['y']) !== 'b'){ return; } probe($x);`, false, false, true},
	} {
		e, f := environment(t, "function t($a, $b, $l) { "+tc.src+" }", nil)
		x := argument(callsNamed(f, "probe")[0])
		if e.Excludes(x, "false") != tc.nonFalse || e.Excludes(x, "null") != tc.nonNull || e.Tainted(x, Shell) != tc.tainted {
			t.Errorf("%s: nonFalse=%v nonNull=%v tainted=%v", tc.src, e.Excludes(x, "false"), e.Excludes(x, "null"), e.Tainted(x, Shell))
		}
	}
}

// A long allow-list refines like a short one, and a deeply nested mix of
// `||` and `&&` costs no more than its size: each path into its branch
// passed one of its identity tests, kept apart as the chains nest. The
// read past the branch, still request data, shows the scope was followed
// to its end: an incomplete one vouches for nothing.
func TestLongAndNestedAllowLists(t *testing.T) {
	var long strings.Builder
	for i := range 60 {
		if i > 0 {
			long.WriteString(" || ")
		}
		fmt.Fprintf(&long, "$x === 'a%d'", i)
	}
	nest := func(nested string) string {
		for i := range 30 {
			if i%2 == 0 {
				nested = "(" + nested + " || $x === 'a')"
			} else {
				nested = "(" + nested + " && $x !== 'b')"
			}
		}
		return nested
	}
	// One path that tests nothing of $x leaves it as it was.
	nested, open := nest(`$x === 'a0'`), nest(`$c`)
	for _, tc := range []struct {
		condition string
		cleared   bool
	}{{long.String(), true}, {nested, true}, {open, false}} {
		condition := tc.condition
		src := `$x=$_GET['x']; if (` + condition + `) { probe($x); } after($x);`
		start := testbudget.CPU()
		e, f := environment(t, src, nil)
		inside := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell)
		after := e.Tainted(argument(callsNamed(f, "after")[0]), Shell)
		if d := testbudget.CPU() - start; d > testbudget.Of(2*time.Second) {
			t.Errorf("%d bytes refined in %v", len(src), d)
		}
		if inside == tc.cleared || !after {
			t.Errorf("%.60s: tainted inside=%v after=%v", condition, inside, after)
		}
	}
}

// A disjunction leaves pending what an earlier short-circuit relates.
func TestDisjunctionsKeepPendingRelations(t *testing.T) {
	src := `$n = next($l); if ($n !== false && ($u = parse_url($n)) === false) { return; } if ($n === false || $n === 'x') { if ($n !== false) { probe($u); } }`
	e, f := environment(t, "function t($l) { "+src+" }", nil)
	if !e.Excludes(argument(callsNamed(f, "probe")[0]), "false") {
		t.Error("the relation to the earlier test was lost")
	}
}

// BenchmarkDisjunctions mixes disjunctions over unrelated variables, which
// refine nothing more, with allow-lists over one variable, which do.
func BenchmarkDisjunctions(b *testing.B) {
	var src strings.Builder
	src.WriteString("function f($c){ $x=$_GET['x']; $y=g();")
	for i := range 120 {
		fmt.Fprintf(&src, "if($x === 'a%d' || 'b%d' === $y || $c){ h($x); } if($y !== %d && !$c){ continue_(); }", i, i, i)
		if i%4 == 0 {
			fmt.Fprintf(&src, "if($y === 'a%d' || $y === 'b%d'){ h($y); }", i, i)
		}
	}
	src.WriteString("probe($x); return $y;}")
	e, f := environment(b, src.String(), nil)
	x := argument(callsNamed(f, "probe")[0])
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("request data lost")
		}
	}
}
