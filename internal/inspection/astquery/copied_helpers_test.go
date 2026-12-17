package astquery

import (
	"testing"

	"github.com/janalis/custos/internal/diagnostic"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestCountingHeader(t *testing.T) {
	cases := map[string]bool{
		`for ($i = 0; $i < $n; $i++) {}`:       true,
		`for (; $i < $n; $i++) {}`:             true,
		`for ($i = 0; $i < $n, $k; $i++) {}`:   false,
		`for ($i = 0; $i < $n; $i++, $k++) {}`: false,
		`for ($i = 0; $i <= $n; $i++) {}`:      false,
		`for ($i = 0; $k < $n; $i++) {}`:       false,
		`for ($i = 0; $i < $m; $i++) {}`:       false,
		`for ($i = 0; $i < $n; $i--) {}`:       false,
		`for ($i = 0; $i < $n; $k++) {}`:       false,
		`for ($i = 0; f(); $i++) {}`:           false,
		`for ($i = 0; $i < $n; $i += 1) {}`:    false,
	}
	for src, want := range cases {
		loop := parseShapes(t, "<?php "+src).Stmts[0].(*syntax.For)
		if got := CountingHeader(loop, "i", "n"); got != want {
			t.Errorf("%s: got %v, want %v", src, got, want)
		}
	}
}

func TestNextIndex(t *testing.T) {
	want := []bool{true, false, false, false, false}
	for i, arg := range callArgs(t, `<?php f($i + 1, $i + 2, $k + 1, $i - 1, $i);`) {
		if got := NextIndex(arg, "i"); got != want[i] {
			t.Errorf("argument %d: got %v", i, got)
		}
	}
}

func TestCountingLoopAfter(t *testing.T) {
	cases := map[string]string{
		`for ($j = $i + 1; $j < $n; $j++) {}`: "j",
		`for ($j = $i; $j < $n; $j++) {}`:     "",
		`for ($j = $k + 1; $j < $n; $j++) {}`: "",
		`for ($j = 0; $j < $n; $j++) {}`:      "",
		`for ($j = $i + 1; $j < $m; $j++) {}`: "",
		`for (; $j < $n; $j++) {}`:            "",
	}
	for src, want := range cases {
		loop := parseShapes(t, "<?php "+src).Stmts[0].(*syntax.For)
		if got := CountingLoopAfter(loop, "n", "i"); got != want {
			t.Errorf("%s: got %q, want %q", src, got, want)
		}
	}
	loop := parseShapes(t, `<?php for ($i = 0; $i < $n; $i++) {}`).Stmts[0].(*syntax.For)
	if CountingLoopAfter(loop, "n", "") != "i" || CountingLoopAfter(loop, "n", "k") != "" {
		t.Error("zero start")
	}
}

func TestStatementCall(t *testing.T) {
	f := parseShapes(t, `<?php
f();
$x = g();
$x = &h();
$x += k();
$o->m();
return f();
`)
	want := []string{"f", "g", "", "", "", ""}
	for i, s := range f.Stmts {
		call, ok := StatementCall(s)
		got := ""
		if ok {
			_, got, _ = CallName(call)
		}
		if got != want[i] {
			t.Errorf("statement %d: got %q, want %q", i, got, want[i])
		}
	}
}

func TestEndsInRejection(t *testing.T) {
	cases := map[string]bool{
		`if ($a) { f(); return; }`:   true,
		`if ($a) { return false; }`:  true,
		`if ($a) { return FALSE; }`:  true,
		`if ($a) { throw new E(); }`: true,
		`if ($a) { return true; }`:   false,
		`if ($a) { return $x; }`:     false,
		`if ($a) { f(); }`:           false,
		`if ($a) { echo 1; }`:        false,
		`if ($a) {}`:                 false,
		`if ($a) return false;`:      false,
	}
	for src, want := range cases {
		branch := parseShapes(t, "<?php "+src).Stmts[0].(*syntax.If)
		if got := EndsInRejection(branch.Body); got != want {
			t.Errorf("%s: got %v, want %v", src, got, want)
		}
	}
}

func TestIsVariableNamed(t *testing.T) {
	want := []bool{true, false, false, false, false}
	for i, arg := range callArgs(t, `<?php f($a, ($a), $$a, $b, a);`) {
		if got := IsVariableNamed(arg, "a"); got != want[i] {
			t.Errorf("argument %d: got %v", i, got)
		}
	}
	if !IsVariableNamed(&syntax.Variable{}, "") || IsVariableNamed(nil, "") {
		t.Error("empty name")
	}
}

func TestDimFetchBase(t *testing.T) {
	args := callArgs(t, `<?php f($a[1][2], $o->p[0], $b);`)
	if BareVariableName(DimFetchBase(args[0])) != "a" {
		t.Error("nested fetch")
	}
	if _, ok := DimFetchBase(args[1]).(*syntax.PropertyFetch); !ok {
		t.Error("property base")
	}
	if DimFetchBase(args[2]) != args[2] {
		t.Error("not a fetch")
	}
}

func TestIdentifierValue(t *testing.T) {
	f := parseShapes(t, `<?php $o->a; $o->$b; $o->{'c'};`)
	want := []string{"a", "", ""}
	for i, s := range f.Stmts {
		fetch := s.(*syntax.ExprStmt).Expr.(*syntax.PropertyFetch)
		if got := IdentifierValue(fetch.Name); got != want[i] {
			t.Errorf("statement %d: got %q, want %q", i, got, want[i])
		}
	}
}

func TestShortCircuitOperator(t *testing.T) {
	for kind, want := range map[syntax.TokenKind]bool{
		syntax.TBooleanAnd: true,
		syntax.TBooleanOr:  true,
		syntax.TAnd:        true,
		syntax.TOr:         true,
		syntax.TCoalesce:   true,
		syntax.TXor:        false,
		syntax.TPlus:       false,
	} {
		if got := ShortCircuitOperator(kind); got != want {
			t.Errorf("%v: got %v", kind, got)
		}
	}
}

func TestEditFix(t *testing.T) {
	span := syntax.Span{Start: 3, End: 5}
	fix := EditFix("Title", span, "x")
	edits := fix.Edits()
	if fix.Title != "Title" || len(edits) != 1 || edits[0].Span != span || edits[0].NewText != "x" {
		t.Fatalf("%+v %+v", fix, edits)
	}
	if replace := ReplaceFix(span, "y"); replace.Title != "Replace with 'y'" || replace.Edits()[0].NewText != "y" {
		t.Fatalf("%+v", replace)
	}
	if risky := RiskyEditFix("T", span, "z"); !risky.Risky || risky.Edits()[0].NewText != "z" || fix.Risky {
		t.Fatalf("%+v", risky)
	}
	if del := DeleteFix("D", span); del.Title != "D" || del.Edits()[0] != (diagnostic.TextEdit{Span: span}) {
		t.Fatalf("%+v", del)
	}
	calls := 0
	lazy := LazyEditFix("L", span, func() string { calls++; return "w" })
	if calls != 0 || lazy.Edits()[0].NewText != "w" || calls != 1 {
		t.Fatalf("text computed %d times", calls)
	}
}
