package flowquery

import (
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// StringLiteralWithReferences returns e when it is a quoted string literal
// without interpolation; otherwise it runs PossibleValuesWithReferences on e
// and returns the only quoted, non-interpolated string literal among the
// results (other values are ignored). nil when there is none or more than
// one, and when the discovery result is unknown (an unstable variable on
// the path). mayWrite resolves argument effects: unknown bindings must be
// treated as possible writes.
func StringLiteralWithReferences(f *syntax.File, e syntax.Expr, mayWrite func(*syntax.Arg) bool) syntax.Expr {
	if _, _, ok := astquery.QuotedStringRaw(e); ok {
		return e
	}
	if _, ok := e.(*syntax.Literal); ok {
		return nil
	}
	var found syntax.Expr
	values, _ := PossibleValuesWithReferences(f, e, mayWrite)
	for _, v := range values {
		if _, _, ok := astquery.QuotedStringRaw(v); ok {
			if found != nil {
				return nil
			}
			found = v
		}
	}
	return found
}
