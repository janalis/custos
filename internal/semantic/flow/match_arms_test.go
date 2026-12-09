package flow

import "testing"

// A match arm whose conditions are literals runs only when the variable it
// matches is identical to one of them: there the variable is that literal.
func TestMatchArmsPinTheSubject(t *testing.T) {
	for _, tc := range []struct {
		src     string
		tainted bool
	}{
		{`$r = match($x){ 'a' => $x, default => 'z' };`, false},
		{`$r = match($x){ 'a', 'b' => $x, default => 'z' };`, false},
		{`$r = match($x){ 1 => $x, default => 0 };`, false},
		// The default arm and any other expression prove nothing.
		{`$r = match($x){ 'a' => 'ok', default => $x };`, true},
		{`$r = match($x){ 'a', $y => $x, default => 'z' };`, true},
		{`$r = match($x){ PATH => $x, default => 'z' };`, true},
		{`$r = match(($x)){ 'a' => $x, default => 'z' };`, false},
		{`$r = match($x){ 'b' => 'n', 'a' => $x, default => 'z' };`, false},
		{`$r = match($x){ null => 'n', true, -1 => 'm', 'a' => $x, default => 'z' };`, false},
		{`$r = match($x){ -$y => 'n', 'a' => $x, default => 'z' };`, true},
		{`$r = match($x){ 'a', g($x) => $x, default => 'z' };`, true},
		// An earlier condition may have written the variable after the
		// subject was read.
		{`$r = match($x){ g($x) => 'n', 'a' => $x, default => 'z' };`, true},
		{`$r = match($x){ 'b', g($x) => 'n', 'a' => $x, default => 'z' };`, true},
		{`$r = match($x){ [$x] = [$_GET['q']] => 'n', 'a' => $x, default => 'z' };`, true},
		{`$y = &$x; $r = match($x){ ($y = $_GET['q']) => 'n', 'a' => $x, default => 'z' };`, true},
		{`$n = 'x'; $r = match($x){ ($$n = $_GET['q']) => 'n', 'a' => $x, default => 'z' };`, true},
		{`$r = match($x){ extract($_GET) => 'n', 'a' => $x, default => 'z' };`, true},
		{`$r = match($x){ "$o" => 'n', 'a' => $x, default => 'z' };`, true},
		// Only a variable subject is the variable.
		{`$r = match($x . ''){ 'a' => $x, default => 'z' };`, true},
	} {
		e, f := environment(t, `function g(&$v) { $v = $_GET['y']; } function t() { $x = $_GET['x']; `+tc.src+` probe($r); after($x); }`, nil)
		if got := e.Tainted(argument(callsNamed(f, "probe")[0]), Shell); got != tc.tainted {
			t.Errorf("%s: tainted=%v", tc.src, got)
		}
		// Past the match the variable is what it was.
		if !e.Tainted(argument(callsNamed(f, "after")[0]), Shell) {
			t.Errorf("%s: the variable stayed pinned", tc.src)
		}
	}
}
