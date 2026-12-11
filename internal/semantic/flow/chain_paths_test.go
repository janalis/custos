package flow

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

// An operand of a chain runs only once each operand before it decided to
// go on: it reads what those operands assigned, not what they replaced.
func TestChainOperandsReadWhatEarlierOperandsAssigned(t *testing.T) {
	for _, src := range []string{
		`function t($c, $d) { $x = $_GET['x']; if ($c || ($x = h()) && $d || probe($x)) {} }`,
		`function t($c, $d) { $x = $_GET['x']; if ($c && ($x = h()) !== null && $d && probe($x)) {} }`,
		`function t($c, $d) { $x = $_GET['x']; $r = $c or ($x = h()) or $d or probe($x); }`,
	} {
		e, f := environment(t, src, nil)
		if e.Tainted(argument(callsNamed(f, "probe")[0]), Shell) {
			t.Errorf("%s: the request data assigned before the chain was read", src)
		}
	}
}

// What an operand that assigns in place tests of its value still holds
// once any operand of the chain decided it.
func TestChainAssignmentsInPlaceKeepWhatTheyTested(t *testing.T) {
	for _, src := range []string{
		`function t() { if (($m = f()) !== false || ($m = g()) || ($m = g())) { probe($m); } }`,
		`function t($s) { if ($s !== '' || false !== ($m = strpos($s, 'a')) && ($n = g()) || ($m = g())) { probe($m); } }`,
		`function t($y) { if (!(is_array($y) || !$y && false !== ($m = strpos($y, 'a')) || false !== ($m = strpos($y, 'b')))) { return; } probe($m); }`,
		`function t($y) { if (!(is_array($y) || !$y && @(false !== ($m = strpos($y, 'a'))) || @(false !== ($m = strpos($y, 'b'))))) { return; } probe($m); }`,
	} {
		e, f := environment(t, src, nil)
		if !e.Excludes(argument(callsNamed(f, "probe")[0]), "false") {
			t.Errorf("%s: false was not excluded", src)
		}
	}
}

// Each operation inside a chain is recorded and folded as the outermost
// one is: the chain of constants folds to its outcome.
func TestChainOperationsFoldAndAreRecorded(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want bool
	}{
		{`function t() { probe(true && true && false); }`, false},
		{`function t() { $a = 1; $b = 0; probe($a && $a && $b); }`, false},
		{`function t() { probe(false || false || 1); }`, true},
		{`function t() { probe(false or false or 0 or 1); }`, true},
	} {
		e, f := environment(t, tc.src, nil)
		chain := argument(callsNamed(f, "probe")[0])
		v := e.Value(chain)
		if l := v.literal(); l == nil || l.truth() != tc.want {
			t.Errorf("%s: the chain folds to %v", tc.src, l)
		}
		inner := syntax.UnwrapParens(chain).(*syntax.Binary).Left
		if !e.Value(inner).Complete {
			t.Errorf("%s: the operation inside the chain was not recorded", tc.src)
		}
	}
}

// The paths that left a chain at any operand are joined back once it ends:
// one that left before an operand replaced the request data still holds it.
func TestChainPathsThatLeftAreJoinedBack(t *testing.T) {
	for _, src := range []string{
		`function t($c, $d) { $x = $_GET['x']; if ($c || ($x = 'safe') || $d) {} probe($x); }`,
		`function t($c, $d) { $x = $_GET['x']; if ($c && $d && ($x = 'safe') && $d) {} probe($x); }`,
		`function t($c, $d) { $x = $_GET['x']; $r = $c and $d and ($x = 'safe') !== '' and $d; probe($x); }`,
	} {
		e, f := environment(t, src, nil)
		if !e.Tainted(argument(callsNamed(f, "probe")[0]), Shell) {
			t.Errorf("%s: the request data of a path that left the chain was lost", src)
		}
	}
}

// The branch on which every operand of a condition ran reads what they
// assigned, not what the paths that left the chain early held.
func TestBranchesWhereEveryOperandRan(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`function t($c, $d) { $x = $_GET['x']; if ($c && ($x = 'ls') && $d) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'ls')) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if (!$c || !($x = 'ls')) { return; } probe($x); }`, false},
		{`function t($c) { $x = $_GET['x']; if (!($c && ($x = 'ls'))) { return; } probe($x); }`, false},
		{`function t($c) { $x = $_GET['x']; while ($c && ($x = 'ls')) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'ls')) {} else { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if ($c || ($x = 'ls')) { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'ls')) {} probe($x); }`, true},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted %v, want %v", tc.src, got, tc.tainted)
		}
	}
}

// A ternary on a chain takes the same path into the branch where every
// operand ran.
func TestTernariesWhereEveryOperandRan(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`function t($c) { $x = $_GET['x']; $c && ($x = 'ls') ? probe($x) : 0; }`, false},
		{`function t($c) { $x = $_GET['x']; $c || !($x = 'ls') ? 0 : probe($x); }`, false},
		{`function t($c) { $x = $_GET['x']; $c && ($x = 'ls') ? 0 : probe($x); }`, true},
		{`function t($c) { $x = $_GET['x']; $c || ($x = 'ls') ? probe($x) : 0; }`, true},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted %v, want %v", tc.src, got, tc.tainted)
		}
	}
}

// A chain with an operand that is a chain, of the other spelling or in
// parentheses, goes on from the path where every operand of that one ran.
func TestMixedChainsWhereEveryOperandRan(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`function t($c, $d) { $x = $_GET['x']; if ($c && ($x = 'ls') and $d) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if (($c && ($x = 'ls')) && $d) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if ($c || !($x = 'ls') or $d) { return; } probe($x); }`, false},
		{`function t($c, $d) { $x = $_GET['x']; $c && ($x = 'ls') and $d and probe($x); }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if (!($c || ($x = 'ls')) and $d) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if (!($c && ($x = 'ls')) and $d) { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($d and $c && ($x = 'ls')) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if ($d && ($c and ($x = 'ls'))) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if ($d && ($c && ($x = 'ls')) && $c) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if ($d or !$c || !($x = 'ls')) { return; } probe($x); }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if ($d and ($c || ($x = 'ls'))) { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($d and $c && ($x = 'ls')) { } else { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($d and $c && ($x = 'ls')) { } probe($x); }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($c || ($x = 'ls') and $d) { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($c && ($x = 'ls') or $d) { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($c && ($x = 'ls') and $d) { } else { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($c && ($x = 'ls') and $d) { } probe($x); }`, true},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted %v, want %v", tc.src, got, tc.tainted)
		}
	}
}

func TestSilencedConditionsTestWhatTheySilence(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`function t() { $x = $_GET['x']; if (@($x === 'ls')) { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (!@($x !== 'ls')) { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (@($x === 'ls')) {} else { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if (@($c && ($x = 'ls'))) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if ($d && @($c && ($x = 'ls'))) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; if (!@($c || !($x = 'ls'))) { probe($x); } }`, false},
		{`function t($c, $d) { $x = $_GET['x']; $d && @($c && ($x = 'ls')) ? probe($x) : 0; }`, false},
		{`function t($c) { $x = $_GET['x']; if (@($c && ($x = 'ls'))) {} else { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if (@($c || ($x = 'ls'))) { probe($x); } }`, true},
		{`function t($c, $d) { $x = $_GET['x']; if ($d && @($c && ($x = 'ls'))) {} probe($x); }`, true},
		{`function t() { $x = $_GET['x']; if (@$x === 'ls') { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if ('ls' === @$x) { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (@$x !== 'ls') {} else { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (@$x !== 'ls') { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if (@($x === 'ls') & @($c === 1)) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if (@($x === 'ls') | @($c === 1)) { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; $c || @$x !== 'ls' || probe($x); }`, false},
		{`function t() { $x = $_GET['x']; if (@$x === 'a' || @$x === 'b') { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (@($x === 'a') || 'b' === @$x) { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (@$x !== 'a' && @$x !== 'b') {} else { probe($x); } }`, false},
		{`function t() { $x = $_GET['x']; if (@$x === 'a' || @$y === 'b') { probe($x); } }`, true},
		{`function t() { $x = $_GET['x']; if (@'a' === $x || $x === @'b') { probe($x); } }`, false},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted %v, want %v", tc.src, got, tc.tainted)
		}
	}
}

// The branch a chain takes when one of its operands decided reads what
// that operand assigned: an operand that is itself a chain of the other
// operator decides only once every operand of it ran.
func TestBranchesWhereAnOperandDecided(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'a') || $c && ($x = 'b')) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'a') || $c && ($x = 'b') || $c && ($x = 'c')) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if (($x = 'a') && $c || ($x = 'b') && $c) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if (!($c || !($x = 'a')) || $c && ($x = 'b')) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if (($c || !($x = 'a')) && ($c || !($x = 'b'))) {} else { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'a') || $c && ($x = 'b')) {} else { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'a') || $c && ($x = 'b')) {} probe($x); }`, true},
		{`function t($c) { $x = $_GET['x']; if ($c && ($x = 'a') || $c) { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; if ($c || ($x = 'a') && $c) { probe($x); } }`, true},
		{`function t($c) { $x = $_GET['x']; while ($c && ($x = 'a') || $c && ($x = 'b')) { probe($x); } }`, false},
		{`function t($c) { $x = $_GET['x']; $c && ($x = 'a') || $c && ($x = 'b') ? probe($x) : 0; }`, false},
		{`function t($c) { $x = $_GET['x']; $c && ($x = 'a') || $c && ($x = 'b') ? 0 : probe($x); }`, true},
		{`function t($c) { $x = $_GET['x']; ($c || !($x = 'a')) && ($c || !($x = 'b')) ? 0 : probe($x); }`, false},
		{`function t($c, $d, $e) { $x = $_GET['x']; if ((($c && ($x = 'a')) || ($d && ($x = 'b'))) || ($e && ($x = 'c'))) { probe($x); } }`, false},
		{`function t($c, $d, $e) { $x = $_GET['x']; if (($c && ($x = 'a') || $d && ($x = 'b')) && $e) { probe($x); } }`, false},
		{`function t($c, $d, $e) { $x = $_GET['x']; if ($e && ($c && ($x = 'a') || $d && ($x = 'b'))) { probe($x); } }`, false},
		{`function t($c, $d, $e) { $x = $_GET['x']; if (($c && ($x = 'a') || $d) && $e) { probe($x); } }`, true},
		{`function t($c, $d, $e) { $x = $_GET['x']; if (($c && ($x = 'a') || $d && ($x = 'b')) && $e) {} else { probe($x); } }`, true},
	} {
		e, f := environment(t, tc.src, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted %v, want %v", tc.src, got, tc.tainted)
		}
	}
}

// A comparison of a silenced operand bounds the integer, and settles the
// length of the text, the comparison of the operand does.
func TestSilencedComparisonsKeepTheirFacts(t *testing.T) {
	for _, tc := range []struct {
		src    string
		lo, hi int64
	}{
		{`function f($c) { if ($c) { $n = -7; } else { $n = 3; } if (@$n < 0) { probe($n); } }`, -7, -1},
		{`function f($c) { if ($c) { $n = -7; } else { $n = 3; } if (0 > @$n) { probe($n); } }`, -7, -1},
		{`function f($c) { if ($c) { $n = -7; } else { $n = 3; } if (@$n >= 0) { probe($n); } }`, 0, 3},
	} {
		e, f := environment(t, tc.src, nil)
		if lo, hi, known := e.IntRange(argument(callsNamed(f, "probe")[0])); !known || lo != tc.lo || hi != tc.hi {
			t.Errorf("%s: [%d, %d] known %v, want [%d, %d]", tc.src, lo, hi, known, tc.lo, tc.hi)
		}
	}
	for _, src := range []string{
		`function f($b) { $s = gzdecode($b); if (@strlen($s) > 0) { probe($s); } }`,
		`function f($b) { $s = gzdecode($b); if (strlen(@$s) > 0) { probe($s); } }`,
	} {
		e, f := environment(t, src, nil)
		if !e.Excludes(argument(callsNamed(f, "probe")[0]), "false") {
			t.Errorf("%s: a length above zero left the text possibly false", src)
		}
	}
	for _, src := range []string{
		`function f($s) { if ((strlen($s)) === 3) { probe($s); } }`,
		`function f($s) { if (strlen(@$s) === 3) { probe($s); } }`,
	} {
		e, f := environment(t, src, nil)
		if n, ok := e.ExactLength(argument(callsNamed(f, "probe")[0])); !ok || n != 3 {
			t.Errorf("%s: length %d known %v", src, n, ok)
		}
	}
}

// A preg_match() test for line breaks clears a header value written with
// parentheses or a silenced subject as it does without.
func TestLineBreakTestsThroughParenthesesAndSilencing(t *testing.T) {
	for _, tc := range []struct {
		test    string
		tainted bool
	}{
		{`(preg_match('/[\r\n]/', $h)) === 0`, false},
		{`preg_match('/[\r\n]/', @$h) === 0`, false},
		{`0 === (preg_match('/[\n\r]/', @$h))`, false},
		{`preg_match('/[\r\n]/', @$o) === 0`, true},
	} {
		e, f := environment(t, `function t($o) { $h = $_GET['h']; if (`+tc.test+`) { probe($h); } }`, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Header); got != tc.tainted {
			t.Errorf("%s: tainted %v, want %v", tc.test, got, tc.tainted)
		}
	}
}
