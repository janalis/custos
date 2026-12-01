package complexity

import (
	"fmt"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func estimates(t testing.TB, srcs ...string) map[string]Result {
	t.Helper()
	var files []*syntax.File
	for i, s := range srcs {
		f := syntax.Parse(fmt.Sprintf("f%d.php", i), []byte("<?php "+s), syntax.Options{})
		if len(f.Errors) > 0 {
			t.Fatal(f.Errors)
		}
		files = append(files, f)
	}
	out := map[string]Result{}
	for _, r := range Analyze(files) {
		out[r.Path+":"+r.Name] = r
	}
	return out
}

func TestRecurrenceBelongsToTheResolvedFunction(t *testing.T) {
	got := estimates(t,
		`function f(int $n){ if($n<=1) return 1; return f($n-1)+f($n-1); }`,
		`namespace A; function f(int $n){ if($n<=1) return 1; return \f($n-1); }`)
	if got["f0.php:f"].Time != "O(2^n1)" {
		t.Fatal(got["f0.php:f"])
	}
	// A\f delegates to the exponential global f: never its own linear recurrence.
	if r := got["f1.php:f"]; r.Time == "O(n1)" || !strings.HasPrefix(r.Time, "unknown") {
		t.Fatal(r)
	}
}

func TestArgumentSizeKindMustMatchParameter(t *testing.T) {
	got := estimates(t, `function f(int $n){ if($n<=1) return 1; return f($n-1)+f($n-1); }
function g(string $s){ return f($s); }
function h(int $m){ return f($m); }`)
	if r := got["f0.php:g"]; !strings.HasPrefix(r.Time, "unknown") || !strings.Contains(strings.Join(r.Unknown, ","), "argument size kind") {
		t.Fatal(r)
	}
	if r := got["f0.php:h"]; !strings.Contains(r.Time, "O(2^n1)") || strings.Contains(strings.Join(r.Unknown, ","), "argument size kind") {
		t.Fatal(r)
	}
}

func TestValueOperationsChargeSizedOperands(t *testing.T) {
	got := estimates(t, `function e(array $a, array $b){ return $a == $b; }
function u(array $a, array $b){ return $a + $b; }
function s(array $a){ return [...$a]; }
function o($x){ return (array)$x; }
function c(array $a){ return (string)$a === ''; }
function l(array $a){ return $a === null; }
function i(int $a, int $b){ return $a + $b < $a; }
function n(array $a){ return $a == \NULL || $a === A::class; }
function i2(int $a){ return $a + 1 < 2; }
function k(array $a){ $b = $a; $c = $a; return $b == $c; }
function p(array $a){ return $this->x + $a; }
function q(array $a){ $l = $a; return [...$l]; }
function r(array $a){ return $a + self::DEFAULTS; }
function t(array $a){ return $a + A_CONSTANT; }`)
	for name, want := range map[string]string{"e": "O(n1 + n2)", "u": "O(n1 + n2)", "s": "O(n1)", "l": "O(1)", "i": "O(1)", "n": "O(1)", "i2": "O(1)"} {
		if r := got["f0.php:"+name]; r.Time != want {
			t.Errorf("%s: %+v, want %s", name, r, want)
		}
	}
	if r := got["f0.php:u"]; r.Space != "O(n1 + n2)" {
		t.Error(r)
	}
	// Locals, properties and constants may hold arrays: never O(1).
	for _, name := range []string{"o", "k", "p", "q", "r", "t"} {
		if r := got["f0.php:"+name]; !strings.HasPrefix(r.Time, "unknown") || !strings.Contains(strings.Join(r.Unknown, ","), "operand cost") {
			t.Errorf("%s: %+v", name, r)
		}
	}
	if r := got["f0.php:c"]; r.Time != "O(n1)" {
		t.Error(r)
	}
}

func TestLongCallChainEndsInUnknown(t *testing.T) {
	const n, perFile = 20000, 100
	var srcs []string
	var b strings.Builder
	for i := range n + 1 {
		if i == n {
			fmt.Fprintf(&b, "function f%d(array $a){ return 1; }\n", i)
		} else {
			fmt.Fprintf(&b, "function f%d(array $a){ return f%d($a); }\n", i, i+1)
		}
		if i%perFile == perFile-1 || i == n {
			srcs = append(srcs, b.String())
			b.Reset()
		}
	}
	got := estimates(t, srcs...)
	if len(got) != n+1 {
		t.Fatal(len(got))
	}
	if r := got["f0.php:f0"]; !strings.HasPrefix(r.Time, "unknown") || !strings.Contains(strings.Join(r.Unknown, ","), "callee cost") {
		t.Fatal(r)
	}
	last := fmt.Sprintf("f%d.php:f%d", (n-1)/perFile, n-1)
	if r := got[last]; r.Time != "O(1)" {
		t.Fatal(r)
	}
}

func TestRegexBudgetIsReported(t *testing.T) {
	var b strings.Builder
	b.WriteString("<?php function f(){ $x = [")
	for range 40000 {
		b.WriteString("1,")
	}
	b.WriteString("]; return preg_match('/(a+)+$/', 'x'); }")
	f := syntax.Parse("big.php", []byte(b.String()), syntax.Options{})
	_, unknown := regexFacts([]*syntax.File{f}, nil, phpversion.PHP84, nil)
	if len(unknown[f.Path]) != 1 {
		t.Fatal(unknown)
	}
	if got := BuildScanSnapshot([]*syntax.File{f}, nil, phpversion.PHP84).Unknown(f); !strings.Contains(strings.Join(got, ","), "regex declaration budget") {
		t.Fatal(got)
	}
}

func BenchmarkAnalyzeManyCallables(b *testing.B) {
	var src strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&src, "function f%d(array $a){ foreach ($a as $v) { if (in_array($v, $a, true)) { return f%d($a); } } return 1; }\n", i, (i+1)%2000)
	}
	f := syntax.Parse("bench.php", []byte("<?php "+src.String()), syntax.Options{})
	files := []*syntax.File{f}
	b.ReportAllocs()
	for b.Loop() {
		Analyze(files)
	}
}

func TestFactsAfterACallableStayOutOfIt(t *testing.T) {
	// g ends exactly where f begins: f's growth fact is never g's.
	got := estimates(t, `function g(int $a, int $b){ return $a * 2 < $b; }function f($items){$a=[];foreach($items as$v){$a[]=1;in_array('x',$a,true);}}`)
	if r := got["f0.php:g"]; r.Time != "O(1)" {
		t.Fatal(r)
	}
	if r := got["f0.php:f"]; !strings.Contains(strings.Join(r.Unknown, ","), "aggregate processing") {
		t.Fatal(r)
	}
}
