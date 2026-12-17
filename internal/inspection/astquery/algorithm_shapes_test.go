package astquery

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func parseShapes(t *testing.T, src string) *syntax.File {
	t.Helper()
	return syntax.Parse("s.php", []byte(src), syntax.Options{})
}

func TestBareVariableName(t *testing.T) {
	f := parseShapes(t, `<?php f($a, ($b), $$c, 1);`)
	var got []string
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.FuncCall); ok {
			for _, a := range call.Args.Args {
				got = append(got, BareVariableName(a.(*syntax.Arg).Value))
			}
		}
		return true
	})
	want := []string{"a", "", "", ""}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	if BareVariableName(nil) != "" {
		t.Fatal("nil")
	}
}

func TestStatementShapes(t *testing.T) {
	f := parseShapes(t, `<?php
if ($a) { $x = 1; }
if ($a) { $x = 1; $y = 2; }
if ($a) $x = 1;
if ($a) {}
`)
	var bodies []syntax.Stmt
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if s, ok := n.(*syntax.If); ok {
			bodies = append(bodies, s.Body)
		}
		return true
	})
	lens := []int{1, 2, 1, 0}
	sole := []bool{true, false, true, false}
	for i, body := range bodies {
		if got := len(StatementList(body)); got != lens[i] {
			t.Errorf("body %d: %d statements, want %d", i, got, lens[i])
		}
		if got := SoleStatement(body) != nil; got != sole[i] {
			t.Errorf("body %d: sole statement %v, want %v", i, got, sole[i])
		}
	}
}

func TestPlainAssign(t *testing.T) {
	f := parseShapes(t, `<?php
$a = 1;
$a += 1;
$a = &$b;
f();
`)
	stmts := f.Stmts
	want := []bool{true, false, false, false}
	for i, s := range stmts[:len(want)] {
		if got := PlainAssignStmt(s) != nil; got != want[i] {
			t.Errorf("statement %d: %v, want %v", i, got, want[i])
		}
	}
	if PlainAssignStmt(&syntax.Block{}) != nil || PlainAssign(nil) != nil {
		t.Fatal("not an expression statement")
	}
}

func TestFunctionParts(t *testing.T) {
	f := parseShapes(t, `<?php
function &f($a) {}
class C { function m($a, $b) {} }
$c = function () {};
`)
	var got []string
	syntax.InspectFile(f, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.Function, *syntax.Method, *syntax.Closure:
			body, params, byRef := FunctionParts(n)
			if body == nil {
				t.Fatal("no body")
			}
			mark := ""
			if byRef {
				mark = "&"
			}
			got = append(got, mark+string(rune('0'+len(params))))
		}
		return true
	})
	if want := "&1 2 0"; joinShapes(got) != want {
		t.Fatalf("got %q, want %q", joinShapes(got), want)
	}
	if body, params, byRef := FunctionParts(f); body != nil || params != nil || !byRef {
		t.Fatal("a file is no callable")
	}
}

func joinShapes(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " "
		}
		out += p
	}
	return out
}

func TestLiteralIndex(t *testing.T) {
	f := syntax.Parse("s.php", []byte(`<?php f($q[0], $q[1], $r[0], $q['0'], $q{0}, $q);`), syntax.Options{Version: phpversion.PHP73})
	var got []bool
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.FuncCall); ok {
			for _, a := range call.Args.Args {
				got = append(got, LiteralIndex(a.(*syntax.Arg).Value, "q", "0"))
			}
		}
		return true
	})
	want := []bool{true, false, false, false, false, false}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestAppendTarget(t *testing.T) {
	f := parseShapes(t, `<?php $q[] = 1; $r[] = 1; $q[0] = 1; $$q[] = 1; $q = 1;`)
	var got []bool
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok {
			got = append(got, AppendTarget(a.Var, "q"))
		}
		return true
	})
	want := []bool{true, false, false, false, false}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	curly := &syntax.ArrayDimFetch{Var: &syntax.Variable{Name: "q"}, Curly: true}
	if AppendTarget(curly, "q") {
		t.Fatal("curly fetch")
	}
}

func TestIntLiteral(t *testing.T) {
	f := parseShapes(t, `<?php f(0, 1, 0x0, 0.0, (0), -0, '0', $zero);`)
	var got []bool
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.FuncCall); ok {
			for _, a := range call.Args.Args {
				got = append(got, IntLiteral(a.(*syntax.Arg).Value, "0"))
			}
		}
		return true
	})
	want := []bool{true, false, false, false, false, false, false, false}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if IntLiteral(nil, "0") {
		t.Fatal("nil is no literal")
	}
}

func TestDeclaresTicks(t *testing.T) {
	cases := map[string]bool{
		`<?php declare(TICKS=1); f();`:                     true,
		`<?php declare(strict_types=1); f();`:              false,
		`<?php function g() { declare(ticks=1) { f(); } }`: true,
		`<?php f();`: false,
	}
	for src, want := range cases {
		f := parseShapes(t, src)
		if got := DeclaresTicks(f); got != want {
			t.Errorf("%s: %v, want %v", src, got, want)
		}
		if got := DeclaresTicks(f); got != want {
			t.Errorf("%s (memoized): %v, want %v", src, got, want)
		}
	}
}

func TestObservableSource(t *testing.T) {
	cases := map[string]bool{
		`<?php declare(ticks=1); f();`:       true,
		`<?php f(__LINE__);`:                 true,
		`<?php f(__FILE__); declare(a=1) {}`: false,
	}
	for src, want := range cases {
		f := parseShapes(t, src)
		if got := ObservableSource(f); got != want {
			t.Errorf("%s: %v, want %v", src, got, want)
		}
		if got := ObservableSource(f); got != want {
			t.Errorf("%s (memoized): %v, want %v", src, got, want)
		}
	}
}

func callArgs(t *testing.T, src string) []syntax.Expr {
	t.Helper()
	var args []syntax.Expr
	syntax.InspectFile(parseShapes(t, src), func(n syntax.Node) bool {
		if call, ok := n.(*syntax.FuncCall); ok {
			for _, a := range call.Args.Args {
				args = append(args, a.(*syntax.Arg).Value)
			}
		}
		return true
	})
	return args
}

func TestVariableIndex(t *testing.T) {
	want := []bool{true, false, false, false, false}
	for i, arg := range callArgs(t, `<?php f($q[$i], $q[$j], $r[$i], $q[0], $q);`) {
		if got := VariableIndex(arg, "q", "i"); got != want[i] {
			t.Errorf("argument %d: got %v", i, got)
		}
	}
}

func TestInclusiveWidth(t *testing.T) {
	want := []bool{true, false, false, false, false, false}
	for i, arg := range callArgs(t, `<?php f($j - $i + 1, $j - $i + 2, $j + $i + 1, $i - $j + 1, $j - $i - 1, $j);`) {
		if got := InclusiveWidth(arg, "j", "i"); got != want[i] {
			t.Errorf("argument %d: got %v", i, got)
		}
	}
}

func TestCountingLoop(t *testing.T) {
	cases := map[string]string{
		`for ($i = 0; $i < $n; $i++) {}`:         "i",
		`for ($j = $i; $j < $n; $j++) {}`:        "",
		`for ($i = 1; $i < $n; $i++) {}`:         "",
		`for ($i = 0, $k = 0; $i < $n; $i++) {}`: "",
		`for ($i =& $z; $i < $n; $i++) {}`:       "",
		`for ($i += 0; $i < $n; $i++) {}`:        "",
		`for ($i = 0; $i <= $n; $i++) {}`:        "",
		`for ($i = 0; $i < $m; $i++) {}`:         "",
		`for ($i = 0; $k < $n; $i++) {}`:         "",
		`for ($i = 0; $i < $n; $i--) {}`:         "",
		`for ($i = 0; $i < $n; $k++) {}`:         "",
		`for ($i = 0; $i < $n; $i += 1) {}`:      "",
		`for (f(); $i < $n; $i++) {}`:            "",
	}
	for src, want := range cases {
		loop := parseShapes(t, "<?php "+src).Stmts[0].(*syntax.For)
		if got := CountingLoop(loop, "n", ""); got != want {
			t.Errorf("%s: got %q, want %q", src, got, want)
		}
	}
	loop := parseShapes(t, `<?php for ($j = $i; $j < $n; $j++) {}`).Stmts[0].(*syntax.For)
	if CountingLoop(loop, "n", "i") != "j" || CountingLoop(loop, "n", "k") != "" {
		t.Error("variable start")
	}
}

func TestEnclosingScopes(t *testing.T) {
	f := parseShapes(t, `<?php
foreach ($a as $x) { if ($x) { f(1); } }
function g() { switch ($y) { case 1: f(2); } f(3); }
foreach ($a as $x) { $c = function () { f(4); }; }
f(5);
`)
	var calls []*syntax.FuncCall
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.FuncCall); ok {
			if _, name, _ := CallName(call); name == "f" {
				calls = append(calls, call)
			}
		}
		return true
	})
	loops := []bool{true, false, false, false, false}
	conditional := []bool{true, true, false, false, false}
	for i, call := range calls {
		if got := EnclosingForeach(call) != nil; got != loops[i] {
			t.Errorf("call %d: loop %v", i, got)
		}
		if got := InsideConditional(call); got != conditional[i] {
			t.Errorf("call %d: conditional %v", i, got)
		}
	}
	if len(calls) != 5 {
		t.Fatalf("calls %d", len(calls))
	}
}
