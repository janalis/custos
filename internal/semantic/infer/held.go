package infer

import (
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
)

// HeldType is the type expr holds where it stands. The target of an
// assignment holds the value the assignment yields, not what it held
// before; a property whose type is known keeps it, as PHP converts what is
// assigned to a typed property.
func (e *Env) HeldType(expr syntax.Expr) types.Type {
	a := syntax.AssignmentOf(e.File, expr)
	if a == nil {
		return e.TypeOf(expr)
	}
	switch expr.(type) {
	case *syntax.PropertyFetch, *syntax.StaticPropertyFetch:
		if t := e.TypeOf(expr); !t.IsUnknown() {
			return t
		}
	}
	return e.TypeOf(a)
}
