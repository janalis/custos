package semanticquery

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// WrittenConst reports whether e is a constant fetch whose source text is
// name, ignoring case: `TRUE` matches "true", `\true` does not.
func WrittenConst(ctx *analysis.Context, e syntax.Expr, name string) bool {
	constant, ok := e.(*syntax.ConstFetch)
	return ok && strings.EqualFold(ctx.Text(constant), name)
}

// ArrayInputCallable returns the body and the parameter of a function,
// method or closure the algorithm rules rewrite: PHP 8.0 or later, returned
// and captured by value, with a body of exactly the given number of
// statements and a single plain parameter declared `array`. It returns nils
// for anything else.
func ArrayInputCallable(ctx *analysis.Context, n syntax.Node, statements int) (*syntax.Block, *syntax.Param) {
	if !ctx.PHP.AtLeast(phpversion.PHP80) {
		return nil, nil
	}
	switch fn := n.(type) {
	case *syntax.Function:
		if fn.ByRef {
			return nil, nil
		}
	case *syntax.Method:
		if fn.ByRef {
			return nil, nil
		}
	case *syntax.Closure:
		if fn.ByRef {
			return nil, nil
		}
		for _, capture := range fn.Uses {
			if capture.ByRef {
				return nil, nil
			}
		}
	default:
		return nil, nil
	}
	body := syntax.FuncLikeBody(n)
	params := syntax.FuncLikeParams(n)
	if body == nil || len(body.Stmts) != statements || len(params) != 1 {
		return nil, nil
	}
	p := params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(ctx.Text(p.Type), "array") {
		return nil, nil
	}
	return body, p
}

// RewritableRoles reports whether the locals an algorithm rewrite binds to
// roles can be renamed and reordered in callable n: each role is a distinct
// ordinary local name that a closure does not capture, loop leaves the
// parameter p unmodified, and body holds no comment the rewrite would drop.
func RewritableRoles(ctx *analysis.Context, n syntax.Node, body *syntax.Block, loop *syntax.For, p *syntax.Param, roles []string) bool {
	names := map[string]bool{}
	for _, name := range roles {
		if !astquery.OrdinaryLocalName(name) || names[name] {
			return false
		}
		names[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && names[capture.Var.Name] {
				return false
			}
		}
	}
	return LoopLocalUnmodifiedExcept(ctx, loop, p.Var, nil) && !astquery.HasComment(ctx.File, body.Span())
}
