package syntax

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// deepChain parses a file whose function g holds a chain of n operands,
// next to a closure, a method and top-level code.
func deepChain(t *testing.T, n int) *File {
	t.Helper()
	var src strings.Builder
	src.WriteString("<?php $top = $a ?? $b; function g() { $q = $a")
	for i := range n {
		fmt.Fprintf(&src, " ?? $b%d", i)
	}
	src.WriteString(" ?? function () { return $c . $d; }; } class K { function m() { return $e . fn() => $f; } }")
	f := Parse("chain.php", []byte(src.String()), Options{})
	if len(f.Errors) != 0 {
		t.Fatal(f.Errors)
	}
	return f
}

// The indexed lookups find what a climb finds, for every node.
func TestEnclosingVariableScopeInAgreesWithTheClimb(t *testing.T) {
	f := deepChain(t, 200)
	nodes := 0
	exprTop := func(n Node) Node {
		for {
			p := n.Parent()
			if _, expr := p.(Expr); !expr || IsFuncLike(p) {
				return n
			}
			n = p
		}
	}
	InspectFile(f, func(n Node) bool {
		nodes++
		if got, want := EnclosingVariableScopeIn(f, n), EnclosingVariableScope(n); got != want {
			t.Fatalf("scope of %T at %d: %v, want %v", n, n.Span().Start, got, want)
		}
		if got, want := ExprTopIn(f, n), exprTop(n); got != want {
			t.Fatalf("top of %T at %d: %T, want %T", n, n.Span().Start, got, want)
		}
		return true
	})
	if nodes < 400 {
		t.Fatalf("walked %d nodes", nodes)
	}
}

// Without a file, or for a node of another file, a deep node's scope is
// still found.
func TestEnclosingVariableScopeInFallbacks(t *testing.T) {
	deep := "$b"
	for range shortClimb {
		deep = "h(" + deep + ")"
	}
	parse := func(src string) (*File, *Variable) {
		f := Parse("f.php", []byte(src), Options{})
		var v *Variable
		InspectFile(f, func(n Node) bool {
			if x, ok := n.(*Variable); ok && v == nil {
				v = x
			}
			return true
		})
		return f, v
	}
	f, _ := parse("<?php function f() { $a; }")
	other, v := parse("<?php function g() { " + deep + "; }")
	for _, file := range []*File{nil, f, other} {
		if scope, ok := EnclosingVariableScopeIn(file, v).(*Function); !ok || scope.Name.Value != "g" {
			t.Errorf("%v: scope %v", file == nil, scope)
		}
		if _, ok := ExprTopIn(file, v).Parent().(*ExprStmt); !ok {
			t.Errorf("%v: top %T", file == nil, ExprTopIn(file, v))
		}
	}
	if top, v := parse("<?php " + deep + ";"); EnclosingVariableScopeIn(top, v) != nil {
		t.Error("top-level code has a scope")
	}
}

// Looking up the scope of every node of a deep chain costs its length,
// not its square.
func TestEnclosingVariableScopeInCostsTheLength(t *testing.T) {
	var spent [2]time.Duration
	for i, n := range []int{900, 3600} {
		f := deepChain(t, n)
		start := testbudget.CPU()
		InspectFile(f, func(n Node) bool {
			EnclosingVariableScopeIn(f, n)
			return true
		})
		spent[i] = testbudget.CPU() - start
	}
	if spent[1] > 8*(spent[0]+testbudget.Step)+testbudget.Of(10*time.Millisecond) {
		t.Errorf("%v for the chain, %v for a quarter of it", spent[1], spent[0])
	}
}

// BenchmarkEnclosingVariableScopeIn looks up the scope and the expression top
// of every node of an ordinary function, which builds no index, and of a
// deep chain, which builds both.
func BenchmarkEnclosingVariableScopeIn(b *testing.B) {
	t := &testing.T{}
	for _, tc := range []struct {
		name string
		f    *File
	}{
		{"shallow", Parse("f.php", []byte(`<?php function f($a) { if ($a > 1) { return g($a, [$a => h($a)]); } return $a . 'x'; }`), Options{})},
		{"deep", deepChain(t, 2000)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			f := tc.f
			for b.Loop() {
				f.memoMu.Lock()
				f.memo = nil
				f.memoMu.Unlock()
				InspectFile(f, func(n Node) bool {
					EnclosingVariableScopeIn(f, n)
					ExprTopIn(f, n)
					return true
				})
			}
		})
	}
}
