package semanticquery

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// ChangesWhenRepeated reports whether evaluating e twice provably differs from
// evaluating it once: it contains an assignment, an increment or
// decrement, an argument bound to a by-reference parameter of a resolved
// function, or a call to an astquery.ImpureBuiltin. Other calls prove
// nothing either way and answer false.
func ChangesWhenRepeated(ctx *analysis.Context, e syntax.Expr) bool {
	found := false
	syntax.Inspect(e, func(x syntax.Node) bool {
		switch c := x.(type) {
		case *syntax.Assign, *syntax.IncDec:
			found = true
		case *syntax.FuncCall:
			f := ctx.Types().ResolveFunction(c)
			found = found || astquery.ImpureBuiltin(ctx.GlobalFunctionName(c)) ||
				f != nil && ArgBindsByRef(c.Args, f.Params, false)
		}
		return !found
	})
	return found
}
