package astquery

import "github.com/janalis/custos/internal/php/syntax"

// ComparedTo returns the operand of comparison b that is compared to a
// constant operand, in either order: `$x === null` and its Yoda form
// `null === $x` both give `$x`. constant tells the constant operand; the
// right operand is tried first. ok is false when neither operand matches.
// The caller checks the operator, which must be symmetric (`===`, `!==`,
// `==`, `!=`).
func ComparedTo(b *syntax.Binary, constant func(syntax.Expr) bool) (syntax.Expr, bool) {
	switch {
	case constant(b.Right):
		return b.Left, true
	case constant(b.Left):
		return b.Right, true
	}
	return nil, false
}
