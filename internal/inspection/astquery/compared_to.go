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

// Operands returns the operands of comparison b in the order match accepts
// them: left then right when match(b.Left, b.Right) holds, else right then
// left when match(b.Right, b.Left) holds, so `$row['id'] === $key` and
// `$key === $row['id']` both give (`$row['id']`, `$key`) for a match that
// wants the array read first. ok is false when neither order matches. The
// caller checks the operator, which must be symmetric (`===`, `!==`, `==`,
// `!=`).
func Operands(b *syntax.Binary, match func(first, second syntax.Expr) bool) (first, second syntax.Expr, ok bool) {
	switch {
	case match(b.Left, b.Right):
		return b.Left, b.Right, true
	case match(b.Right, b.Left):
		return b.Right, b.Left, true
	}
	return nil, nil, false
}
