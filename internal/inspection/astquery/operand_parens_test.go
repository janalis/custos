package astquery

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestNeedsParensAsEqualityOperand(t *testing.T) {
	cases := map[string]bool{
		"$a;":              false,
		"$a . $b;":         false,
		"$a + $b;":         false,
		"$a < $b;":         false,
		"$a instanceof B;": false,
		"f($a);":           false,
		"!$a;":             false,
		"$a ?: $b;":        true,
		"$a ? $b : $c;":    true,
		"$a ?? $b;":        true,
		"$a === $b;":       true,
		"$a && $b;":        true,
		"$a | $b;":         true,
		"$a = $b;":         true,
		"$a .= $b;":        true,
	}
	for src, want := range cases {
		f := Parse(t, "<?php "+src)
		if got := NeedsParensAsEqualityOperand(FirstExpr(t, f)); got != want {
			t.Errorf("%s: got %v, want %v", src, got, want)
		}
	}
}

// The parser decides: whenever an operation written as an operand of
// another without parentheses is grouped differently (or does not parse),
// OperandNeedsParens must ask for them, except for chains of one
// associative operator.
func TestOperandNeedsParensAgreesWithTheParser(t *testing.T) {
	ops := map[string]syntax.TokenKind{
		"or": syntax.TOr, "xor": syntax.TXor, "and": syntax.TAnd, "??": syntax.TCoalesce,
		"||": syntax.TBooleanOr, "&&": syntax.TBooleanAnd, "|": syntax.TBar, "^": syntax.TCaret,
		"&": syntax.TAmpersand, "==": syntax.TIsEqual, "!==": syntax.TIsNotIdentical, "<=>": syntax.TSpaceship,
		"<": syntax.TLess, ">=": syntax.TIsGreaterOrEqual, ".": syntax.TDot, "<<": syntax.TSl,
		"+": syntax.TPlus, "-": syntax.TMinus, "*": syntax.TMul, "%": syntax.TMod, "**": syntax.TPow,
	}
	grouped := func(src string, ver phpversion.Version, parent, child syntax.TokenKind, left bool) bool {
		f := syntax.Parse("x.php", []byte("<?php "+src+";"), syntax.Options{Version: ver})
		if len(f.Errors) > 0 {
			return false
		}
		top, ok := f.Stmts[0].(*syntax.ExprStmt).Expr.(*syntax.Binary)
		if !ok || top.Op.Kind != parent {
			return false
		}
		side := top.Right
		if left {
			side = top.Left
		}
		b, ok := side.(*syntax.Binary)
		return ok && b.Op.Kind == child
	}
	for cs, child := range ops {
		for ps, parent := range ops {
			if child == parent && associative(child) {
				continue
			}
			got := OperandNeedsParens(child, parent)
			for _, ver := range []phpversion.Version{phpversion.PHP74, phpversion.PHP85} {
				left := grouped("$a "+cs+" $b "+ps+" $x", ver, parent, child, true)
				right := grouped("$x "+ps+" $a "+cs+" $b", ver, parent, child, false)
				if (!left || !right) && !got {
					t.Errorf("%s as an operand of %s (PHP %s): regrouped, but no parentheses asked", cs, ps, ver)
				}
			}
		}
	}
	// Tighter operands keep their grouping without parentheses.
	for _, c := range [][2]syntax.TokenKind{{syntax.TIsEqual, syntax.TBooleanAnd}, {syntax.TMul, syntax.TPlus}, {syntax.TBar, syntax.TBar}, {syntax.TDot, syntax.TIsEqual}} {
		if OperandNeedsParens(c[0], c[1]) {
			t.Errorf("%v in %v asks for parentheses", c[0], c[1])
		}
	}
}

func TestNeedsParensAsOperandOf(t *testing.T) {
	cases := []struct {
		src    string
		parent syntax.TokenKind
		want   bool
	}{
		{"$a;", syntax.TPow, false},
		{"-$a;", syntax.TPow, true},
		{"-$a;", syntax.TBar, false},
		{"$a instanceof B;", syntax.TPow, true},
		{"$a instanceof B;", syntax.TBar, false},
		{"$a || $b;", syntax.TBar, true},
		{"$a | $b;", syntax.TBar, false},
		{"$a & $b;", syntax.TBar, false},
		{"fn() => 1;", syntax.TBar, true},
	}
	for _, c := range cases {
		f := Parse(t, "<?php "+c.src)
		if got := NeedsParensAsOperandOf(FirstExpr(t, f), c.parent); got != c.want {
			t.Errorf("%s in %v: got %v, want %v", c.src, c.parent, got, c.want)
		}
	}
}
