package flow

import (
	"math"

	"github.com/janalis/custos/internal/php/syntax"
)

// Operands are read from the evaluation snapshot, not reevaluated from their
// syntax. The constant operator evaluator rejects mixed coercions and overflow.
func evaluatedScalar(expr syntax.Expr, value Value, r *scopeResult) Value {
	if !value.Complete || value.replaced() || value.Invalidated != 0 {
		return value
	}
	var scalar constantScalar
	var known bool
	switch n := expr.(type) {
	case *syntax.Binary:
		left, lk := knownScalar(r.values.at(n.Left))
		right, rk := knownScalar(r.values.at(n.Right))
		if lk && rk {
			if n.Op.Kind == syntax.TDot && left.k == 's' && right.k == 's' {
				if !r.fold(len(left.s) + len(right.s)) {
					return value
				}
			}
			scalar, known = constantBinary(n.Op.Kind, left, right)
		}
	case *syntax.Unary:
		operand, ok := knownScalar(r.values.at(n.Expr))
		if !ok {
			return value
		}
		switch n.Op.Kind {
		case syntax.TExclaim:
			scalar, known = constantScalar{k: 'b', b: !operand.truth()}, true
		case syntax.TPlus:
			scalar, known = operand, operand.k == 'i' || operand.k == 'f'
		case syntax.TMinus:
			if operand.k == 'i' && operand.i != math.MinInt64 {
				scalar, known = constantScalar{k: 'i', i: -operand.i}, true
			}
			if operand.k == 'f' {
				scalar, known = constantScalar{k: 'f', f: -operand.f}, true
			}
		}
	}
	if known {
		literal := scalar
		value.setLiteral(&literal)
	}
	return value
}

// fold reserves the bytes a constant concatenation builds. A long chain of
// literals builds ever longer texts, quadratic in its length: past the
// allowance its value is left unknown, which costs nothing else.
func (r *scopeResult) fold(cost int) bool {
	if cost > 4096 || cost > MaxTransfers-r.folded {
		return false
	}
	r.folded += cost
	return true
}
