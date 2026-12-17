package astquery

import (
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// OperandNeedsParens reports whether a binary operation on operator child
// must be parenthesised to stand as an operand of operator parent: child
// binds more loosely, or as tightly without being the same associative
// operator (`a | b | c` keeps its value however it groups; `a - b - c`
// and `a == b == c` do not). `.` changed level in PHP 8.0, so next to
// `+`, `-`, `<<` and `>>` it needs parentheses on either side.
func OperandNeedsParens(child, parent syntax.TokenKind) bool {
	if dotMoved(child, parent) || dotMoved(parent, child) {
		return true
	}
	c, p := syntax.Precedence(child, phpversion.PHP80), syntax.Precedence(parent, phpversion.PHP80)
	return c < p || c == p && !(child == parent && associative(child))
}

// dotMoved reports whether a is `.` and b an operator `.` bound like
// before PHP 8.0.
func dotMoved(a, b syntax.TokenKind) bool {
	return a == syntax.TDot && (b == syntax.TPlus || b == syntax.TMinus || b == syntax.TSl || b == syntax.TSr)
}

// associative reports whether chaining op gives one value however the
// chain groups.
func associative(op syntax.TokenKind) bool {
	switch op {
	case syntax.TBar, syntax.TCaret, syntax.TAmpersand, syntax.TBooleanAnd, syntax.TBooleanOr,
		syntax.TAnd, syntax.TOr, syntax.TXor, syntax.TDot:
		return true
	}
	return false
}

// NeedsParensAsOperandOf reports whether e must be parenthesised to stand
// as an operand of the binary operator parent: a binary operation or
// instanceof that OperandNeedsParens says so of, a ternary, an assignment
// or a low-precedence keyword expression (print, yield, include, throw,
// fn), and a prefix operation or cast as an operand of `**`.
func NeedsParensAsOperandOf(e syntax.Expr, parent syntax.TokenKind) bool {
	switch x := e.(type) {
	case *syntax.Binary:
		return OperandNeedsParens(x.Op.Kind, parent)
	case *syntax.Instanceof:
		return OperandNeedsParens(syntax.TInstanceof, parent)
	case *syntax.Unary:
		return parent == syntax.TPow
	case *syntax.Ternary, *syntax.Assign, *syntax.Print, *syntax.Yield,
		*syntax.YieldFrom, *syntax.Include, *syntax.Throw, *syntax.ArrowFunction:
		return true
	}
	return false
}

// NeedsParensAsEqualityOperand reports whether e must be parenthesised when
// it becomes an operand of an equality operator (`===`, `!==`, `==`, `!=`).
func NeedsParensAsEqualityOperand(e syntax.Expr) bool {
	return NeedsParensAsOperandOf(e, syntax.TIsIdentical)
}
