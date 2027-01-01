package flow

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// chain joins n operands, each written from format and its index, with op.
func chain(n int, format, op string) string {
	var b strings.Builder
	for i := range n {
		if i > 0 {
			b.WriteString(op)
		}
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}

// A long chain of one operator nests one level per operand, which bounds
// nothing: the scope is followed past it.
func TestLongChainsKeepTheScope(t *testing.T) {
	for _, condition := range []string{
		chain(200, "'part%d'", " . ") + " . $x",
		chain(200, "$v%d", " && "),
		chain(200, "$v%d", " || "),
		chain(200, "$x !== 'a%d'", " && "),
		chain(200, "f%d($x)", " && "),
		chain(200, "$v%d + 1", " + "),
		chain(200, "$v%d", " ?? "),
		chain(200, "$v%d", " ** "),
		chain(200, "$v%d", " ?: "),
	} {
		src := `function t() { $x = $_GET['x']; $q = ` + condition + `; probe($q); after($x); }`
		e, f := environment(t, src, nil)
		if !e.Tainted(argument(callsNamed(f, "after")[0]), Shell) {
			t.Errorf("%.40s: the scope was given up", condition)
		}
	}
	src := `function t() { $x = $_GET['x']; probe(` + chain(200, "'part%d'", " . ") + ` . $x); }`
	e, f := environment(t, src, nil)
	if !e.Tainted(argument(callsNamed(f, "probe")[0]), Shell) {
		t.Error("the request data at the end of the chain was lost")
	}
}

// Queries written as one literal per line build ever longer texts while
// they are folded: past the bytes folding may spend, their value is
// unknown, and the scope is still followed to its end.
func TestLongLiteralConcatenationsKeepTheScope(t *testing.T) {
	query := chain(62, "'    AND table_%02d.column_name = other_table.column_name_abcdefg'", "\n . ")
	src := `function t() { $x = $_GET['x']; $q = ` + query + `; $r = ` + query + `; exec($x); }`
	e, f := environment(t, src, nil)
	if !e.Tainted(argument(callsNamed(f, "exec")[0]), Shell) {
		t.Error("folding the queries exhausted the scope")
	}
}

// A pure function folding texts spends the bytes folding may spend, not
// the operations of the scope that calls it.
func TestPureConcatenationsSpendTheFoldingAllowance(t *testing.T) {
	e, _ := summarized(t, `probe(1);`)
	text := pureConstant(constantScalar{k: 's', s: strings.Repeat("x", 2000)})
	r := &scopeResult{}
	if _, ok := e.evalPure(&pureExpr{kind: pureBinary, op: syntax.TDot, left: text, right: text}, nil, r, MaxDepth); !ok {
		t.Fatal("not folded")
	}
	if r.operations > 3 || r.folded != 4000 {
		t.Errorf("operations=%d folded=%d", r.operations, r.folded)
	}
	r = &scopeResult{folded: MaxTransfers - 3999}
	if _, ok := e.evalPure(&pureExpr{kind: pureBinary, op: syntax.TDot, left: text, right: text}, nil, r, MaxDepth); ok {
		t.Error("folded past the allowance")
	}
}

// A closure the scope runs folds from the same allowance as the scope.
func TestClosuresFoldFromTheScopeAllowance(t *testing.T) {
	text := "'" + strings.Repeat("a", 1000) + "'"
	for _, src := range []string{
		`function t() { $f = fn() => ` + text + ` . ` + text + `; probe($f()); }`,
		`function t() { $f = function () { return ` + text + ` . ` + text + `; }; probe($f()); }`,
		`function t() { probe(array_map(fn($v) => ` + text + ` . ` + text + `, [1])); }`,
	} {
		e, f := environment(t, src, nil)
		if folded := e.scope(f.Stmts[0]).folded; folded != 2000 {
			t.Errorf("%.50s: folded=%d", src, folded)
		}
	}
}

// A chain of one logical operator is evaluated operand after operand: four
// times the operands cost about four times as much, not sixteen.
func TestLongConditionChainsCostTheirLength(t *testing.T) {
	for _, tc := range []struct{ prefix, format, op string }{
		{"", "$v%d", " && "},
		{"", "$v%d", " || "},
		{"", "$x !== 'a%d'", " && "},
		{"", "$x === 'a%d'", " or "},
		{"", "$v%d && f($x)", " && "},
		{"", "$v%d && g()", " && "},
		{"", "$v%d && f($z)", " && "},
		// A reference a call may write through.
		{"$r = &$y;", "$v%d && g()", " && "},
		// Code outside any function.
		{"/* file */", "$v%d && f($z)", " && "},
	} {
		var spent [2]time.Duration
		for i, n := range []int{400, 1600} {
			if strings.Contains(tc.format, " && ") {
				n /= 2
			}
			condition := chain(n, tc.format, tc.op)
			src := `function t() { ` + tc.prefix + ` $x = $_GET['x']; if (` + condition + `) { probe($x); } after($x); }`
			if tc.prefix == "/* file */" {
				src = `$x = $_GET['x']; if (` + condition + `) { probe($x); } after($x);`
			}
			e, f := environment(t, src, nil)
			x := argument(callsNamed(f, "after")[0])
			start := testbudget.CPU()
			for range 5 {
				if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
					t.Fatalf("%s%.40s: the scope was given up", tc.prefix, condition)
				}
			}
			spent[i] = testbudget.CPU() - start
		}
		if spent[1] > testbudget.Of(time.Second) || spent[1] > 8*(spent[0]+testbudget.Step)+testbudget.Of(20*time.Millisecond) {
			t.Errorf("%s%s%s: %v for the chain, %v for a quarter of it", tc.prefix, tc.format, tc.op, spent[1], spent[0])
		}
	}
}

// A chain whose operands each assign a variable in place joins, at each
// operand, the variables written before it.
func TestLongAssignmentChainsStayWithinBudget(t *testing.T) {
	src := `function t() { $x = $_GET['x']; if (` + chain(500, "($m%d = f()) !== false", " && ") + `) { probe($x); } after($x); }`
	start := testbudget.CPU()
	e, f := environment(t, src, nil)
	if !e.Tainted(argument(callsNamed(f, "after")[0]), Shell) {
		t.Error("the scope was given up")
	}
	if d := testbudget.CPU() - start; d > testbudget.Of(time.Second) {
		t.Errorf("refined in %v", d)
	}
}

// BenchmarkLongChains evaluates and refines long chains of one operator.
func BenchmarkLongChains(b *testing.B) {
	src := `function t() { $x = $_GET['x']; $q = ` + chain(300, "'part%d'", " . ") + ` . $x; $c = ` + chain(300, "$c%d", " ?? ") + `;` +
		` if (` + chain(300, "$v%d", " && ") + `) { probe($x); }` +
		` if (` + chain(150, "$w%d && g()", " && ") + `) { probe($q); } after($x); }`
	e, f := environment(b, src, nil)
	x := argument(callsNamed(f, "after")[0])
	b.ReportAllocs()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("the scope was given up")
		}
	}
}

// BenchmarkLongComparisonChains measures the evaluation of long chains of
// comparisons of one variable, each operand refining it on both paths.
func BenchmarkLongComparisonChains(b *testing.B) {
	src := `function t() { $x = $_GET['x']; $y = $_GET['y'];` +
		` if (` + chain(300, "$y === 'a%d'", " || ") + `) { probe($y); }` +
		` if (` + chain(300, "$y !== 'b%d'", " && ") + `) { probe($y); } after($x); }`
	e, f := environment(b, src, nil)
	x := argument(callsNamed(f, "after")[0])
	b.ReportAllocs()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("the scope was given up")
		}
	}
}

// BenchmarkDistinctVariableChains measures a chain each operand of which
// assigns and tests a variable of its own.
func BenchmarkDistinctVariableChains(b *testing.B) {
	src := `function t() { $x = $_GET['x']; if (` + chain(600, "($v%d = f()) !== false", " && ") + `) { probe($x); } after($x); }`
	e, f := environment(b, src, nil)
	x := argument(callsNamed(f, "after")[0])
	b.ReportAllocs()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("the scope was given up")
		}
	}
}

// BenchmarkAlternatingChains measures chains of `&&` operands joined by
// `||`, each operand assigning: every operand is a chain of the other
// operator, whose paths the outer chain keeps apart.
func BenchmarkAlternatingChains(b *testing.B) {
	src := `function t($c) { $x = $_GET['x']; if (` + chain(150, "$c && ($v%d = f())", " || ") + `) { probe($x); }` +
		` $y = ` + chain(150, "($c || !($w%d = f()))", " && ") + `; after($x); }`
	e, f := environment(b, src, nil)
	x := argument(callsNamed(f, "after")[0])
	b.ReportAllocs()
	for b.Loop() {
		if !New(f, e.types, nil, Options{}).Tainted(x, Shell) {
			b.Fatal("the scope was given up")
		}
	}
}

// Finding the global bindings of a file reads each variable once: it does
// not climb from each to its function through a deep expression.
func TestGlobalBindingsCostTheirLength(t *testing.T) {
	sizes := [2]int{900, 3600}
	// Up to three runs of each size, alternated, each on a file parsed again
	// (the indexes the file keeps are built in every run) and after a
	// collection, until the best fit: a collection the allocations before
	// left to the timed work slows one run of either size, a climb per
	// variable every run of the larger.
	spent := [2]time.Duration{1<<63 - 1, 1<<63 - 1}
	fits := func() bool { return spent[1] <= 8*(spent[0]+testbudget.Step)+testbudget.Of(10*time.Millisecond) }
	for range 3 {
		for i, n := range sizes {
			e, f := environment(t, `function t() { $q = `+chain(n, "$v%d", " . ")+`; global $g; }`, nil)
			runtime.GC()
			start := testbudget.CPU()
			for range 5 {
				if !New(f, e.types, nil, Options{}).globals()["g"] {
					t.Fatal("the global binding was missed")
				}
			}
			spent[i] = min(spent[i], testbudget.CPU()-start)
		}
		if fits() {
			break
		}
	}
	if !fits() {
		t.Errorf("%v for the expression, %v for a quarter of it", spent[1], spent[0])
	}
}
