package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestCountedLoopBoundProofs(t *testing.T) {
	cases := []struct {
		body  string
		valid bool
	}{
		{`for ($i=0;$i<\count($a);$i++) { echo $i; }`, true},
		{`for (;;) { break; }`, false},
		{`for ($i;$i<\count($a);$i++) {}`, false},
		{`for ($a[0]=0;$i<\count($a);$i++) {}`, false},
		{`for ($i=1;$i<\count($a);$i++) {}`, false},
		{`for ($i=0;$i;$i++) {}`, false},
		{`for ($i=0;1<\count($a);$i++) {}`, false},
		{`for ($i=0;$j<\count($a);$i++) {}`, false},
		{`for ($i=0;$i<=\count($a);$i++) {}`, false},
		{`for ($i=0;$i<\count($a);$i+=1) {}`, false},
		{`for ($i=0;$i<\count($a);$j++) {}`, false},
		{`for ($i=0;$i<\count($a);$i--) {}`, false},
		{`for ($i=0;$i<20;$i++) {}`, false},
		{`for ($i=0;$i<count($a);$i++) {}`, false},
		{`for ($i=0;$i<\count();$i++) {}`, false},
		{`for ($i=0;$i<\count(...$a);$i++) {}`, false},
		{`for ($i=0;$i<\count(value:$a);$i++) {}`, false},
		{`for ($i=0;$i<\count($a);$i++) { $i=0; }`, false},
	}
	for _, c := range cases {
		f := syntax.ParseBest("a.php", []byte("<?php "+c.body), syntax.Options{})
		loop := f.Stmts[0].(*syntax.For)
		if _, ok := countedLoop(f, loop); ok != c.valid {
			t.Errorf("%s: %v", c.body, ok)
		}
	}
}

func TestLinearRecurrenceProofs(t *testing.T) {
	cases := []struct {
		body  string
		valid bool
	}{
		{`function f(int $n) { if ($n <= 1) return 1; return f($n-1)+2; }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f($n-1)+f($n-2); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f(other($n,2)); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f(\intdiv($m,2)); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f(\intdiv($n,3)); }`, false},

		{`function f(int $n) { if ($n <= 1) return 1; return f($n-1); }`, true},
		{`function f(int $n) { if ($n <= 1) { return 1; } return f($n-1); }`, true},
		{`function f($n) { if ($n <= 1) return 1; return f($n-1); }`, false},
		{`function f(int $n) { echo 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; else return 2; return f($n-1); }`, false},
		{`function f(int $n) { if ($n) return 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($n < 1) return 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($m <= 1) return 1; return f($n-1); }`, false},
		{`function f(int $n) { if (1 <= 1) return 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= 2) return 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= $x) return 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) { echo 1; return 1; } return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) echo 1; return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return $n; return f($n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; echo 1; }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return 2; }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return other($n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f(value:$n-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f($n); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f($n+1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f($m-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f(1-1); }`, false},
		{`function f(int $n) { if ($n <= 1) return 1; return f($n-$x); }`, false},
	}
	for _, c := range cases {
		f := syntax.ParseBest("a.php", []byte("<?php "+c.body), syntax.Options{})
		fn := f.Stmts[0].(*syntax.Function)
		if _, _, got := recurrence(callable{node: fn, file: f}); got != c.valid {
			t.Errorf("%s: %v", c.body, got)
		}
	}
	if join(nil) != "O(1)" {
		t.Fatal("empty costs")
	}
}

func TestRecurrenceRejectsMalformedArguments(t *testing.T) {
	for _, index := range []int{0, 1} {
		f := syntax.ParseBest("a.php", []byte(`<?php function f(int $n) { if ($n <= 1) return 1; return f(\intdiv($n,2)); }`), syntax.Options{})
		fn := f.Stmts[0].(*syntax.Function)
		call := fn.Body.Stmts[1].(*syntax.Return).Expr.(*syntax.FuncCall)
		half := call.Args.Args[0].(*syntax.Arg).Value.(*syntax.FuncCall)
		half.Args.Args[index] = &syntax.Literal{}
		if _, _, ok := recurrence(callable{node: fn, file: f}); ok {
			t.Fatal("malformed arguments accepted")
		}
	}
}

func TestJoinRemovesConstantTerm(t *testing.T) {
	if got := join([]cost{{}, {"n": 1}, {"n": 1}}); got != "O(n)" {
		t.Fatal(got)
	}
}
