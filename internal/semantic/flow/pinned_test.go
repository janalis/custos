package flow

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/stubs"
)

// A binding pinned by an identity test remembers a syntax node; no summary
// may keep it, whether the binding is returned, passed to a sink, written
// through a reference or stored in a global.
func TestPinnedBindingsStayOutOfSummaries(t *testing.T) {
	for _, src := range []string{
		`<?php function a(){ $m = g(); if ($m !== 'a') { throw new E(); } return $m; }`,
		`<?php function b(){ $m = $_GET['a']; if ('a' === $m) { readfile($m); } }`,
		`<?php function c(){ $m = $_GET['a']; if ($m === 'a') { header($m); } }`,
		`<?php function d(&$r){ $r = g(); if ($r === 1) { return; } }`,
		`<?php function e(){ global $q; $q = g(); if (1 === $q) { return; } }`,
		`<?php function f(){ $m = g(); if ($m === 1) { return [$m]; } return fn() => $m; }`,
		`<?php function h(){ static $s; $s = g(); if ($s === 1) { yield $s; } }`,
	} {
		f := syntax.ParseBest("t.php", []byte(src), syntax.Options{Version: phpversion.PHP84})
		ix := index.New(stubs.Index())
		ix.Add(index.Extract(f))
		_, file := Summarize(f, infer.NewEnv(f, names.New(f), ix, phpversion.PHP84, infer.Options{}), nil, Options{})
		e := NewEncoder()
		e.File(file)
		if e.Err() != nil {
			t.Errorf("%s: %v", src, e.Err())
		}
	}
}

// pinnedBranches tests request data against literals in both operand
// orders, nested and in loops, so every join meets a pinned binding.
func pinnedBranches(n int) string {
	var src strings.Builder
	src.WriteString("function f($c){ $x=$_GET['x']; $y=g();")
	for i := range n {
		switch i % 4 {
		case 0:
			fmt.Fprintf(&src, "if($x === 'a%d'){ $m = $c ? 1 : 2; }", i)
		case 1:
			fmt.Fprintf(&src, "if('a%d' === $y){ if($y === 'b%d'){ h(); } }", i, i)
		case 2:
			fmt.Fprintf(&src, "while(c()){ if(%d === $x){ h(); } }", i)
		default:
			fmt.Fprintf(&src, "if($x !== 'a%d'){ h(); } elseif($y === %d){ h(); }", i, i)
		}
	}
	src.WriteString("probe($x); return $y;}")
	return src.String()
}

// A literal is never false or null: testing a binding against one, in
// either order, keeps what it was known not to be.
func TestPinsKeepNullAndFalseFacts(t *testing.T) {
	for _, test := range []string{`'a' === $x`, `$x === 'a'`, `0 === $x`, `$x !== '0'`} {
		for _, guard := range []string{`if($x === null){return;}`, `if(!$x){return;}`} {
			src := `$x=f(); ` + guard + ` if(` + test + `){} probe($x);`
			e, f := environment(t, src, nil)
			x := argument(callsNamed(f, "probe")[0])
			if !e.Excludes(x, "null") {
				t.Errorf("%s: may be null", src)
			}
			if guard == `if(!$x){return;}` && !e.Excludes(x, "false") {
				t.Errorf("%s: may be false", src)
			}
		}
	}
	// Inside the branch the binding is the literal, which is neither.
	e, f := environment(t, `$x=f(); if(1 === $x){ probe($x); }`, nil)
	x := argument(callsNamed(f, "probe")[0])
	if !e.Excludes(x, "null") || !e.Excludes(x, "false") {
		t.Error("a pinned literal may be null or false")
	}
}

// Two tests of one literal keep it; 1 and '1' are different literals.
func TestSameLiteral(t *testing.T) {
	lit := func(src string) syntax.Expr {
		f := syntax.ParseBest("t.php", []byte("<?php "+src+";"), syntax.Options{Version: phpversion.PHP84})
		var found syntax.Expr
		syntax.InspectFile(f, func(n syntax.Node) bool {
			if l, ok := n.(*syntax.Literal); ok && found == nil {
				found = l
			}
			return true
		})
		return found
	}
	for _, tc := range []struct {
		a, b string
		same bool
	}{
		{"1", "1", true}, {"'a'", `"a"`, true}, {"1", "'1'", false}, {"1", "2", false}, {"1.0", "1", false},
	} {
		if got := sameLiteral(lit(tc.a), lit(tc.b)); got != tc.same {
			t.Errorf("%s vs %s: %v", tc.a, tc.b, got)
		}
	}
	if sameLiteral(lit("1"), &syntax.Variable{}) {
		t.Error("a variable is no literal")
	}
}

// A test that pins a binding to a literal, in either order, leaves every
// other fact of the binding in place once the paths rejoin: its exact
// length, its producers when the paths disagree, and an invalidation by a
// call that may run the scope again.
func TestPinsKeepTheBindingFacts(t *testing.T) {
	for _, test := range []string{`'abcd' === $x`, `$x === 'abcd'`} {
		src := `$x=$_GET['x']; if(4 !== strlen($x)){return;} if(` + test + `){} probe($x);`
		e, f := environment(t, src, nil)
		if n, ok := e.ExactLength(argument(callsNamed(f, "probe")[0])); !ok || n != 4 {
			t.Errorf("%s: length=%d/%v", src, n, ok)
		}
	}
	for _, test := range []string{`1 === $x`, `$x === 1`} {
		src := `if (c()) { $x = f(); } else { $x = g(); } if (` + test + `) {} probe($x);`
		e, f := environment(t, src, nil)
		origins, _ := e.Reaching(argument(callsNamed(f, "probe")[0]))
		if len(origins) != 2 {
			t.Errorf("%s: %d origins", src, len(origins))
		}
	}
	for _, test := range []string{`1 === $s`, `$s === 1`} {
		src := `function z(){ static $s; $s = g(); if (` + test + `) { z(); } probe($s); }`
		e, f := environment(t, src, nil)
		if _, known := e.Resolve(argument(callsNamed(f, "probe")[0])); known {
			t.Errorf("%s: the static is trusted after the scope ran again", src)
		}
	}
}

func BenchmarkPinnedBranches(b *testing.B) {
	e, f := environment(b, pinnedBranches(120), nil)
	x := argument(callsNamed(f, "probe")[0])
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("request data lost")
		}
	}
}
