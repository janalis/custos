package flow

import (
	"fmt"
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

// Refining a chain of conditions reads each operand once per enclosing
// operator, not the whole chain once more for each.
func TestLongConditionChainsCostTheirSquare(t *testing.T) {
	for _, condition := range []string{
		chain(1000, "$v%d", " && "),
		chain(1000, "$x !== 'a%d'", " && "),
		chain(500, "$v%d && f($x)", " && "),
	} {
		src := `function t() { $x = $_GET['x']; if (` + condition + `) { probe($x); } after($x); }`
		start := testbudget.CPU()
		e, f := environment(t, src, nil)
		after := e.Tainted(argument(callsNamed(f, "after")[0]), Shell)
		if d := testbudget.CPU() - start; d > testbudget.Of(time.Second) {
			t.Errorf("%.40s: refined in %v", condition, d)
		}
		if !after {
			t.Errorf("%.40s: the scope was given up", condition)
		}
	}
}
