package semanticquery

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// NativeCallback resolves an inline or same-file named callback without
// executing its body. Unknown dynamic callbacks remain unknown.
func NativeCallback(ctx *analysis.Context, e syntax.Expr) ([]*syntax.Param, syntax.Node) {
	v := NativeValue(ctx, e)
	params, body := astquery.ScopeParts(v)
	if body != nil {
		return params, body
	}
	if name, ok := NativeString(ctx, e); ok {
		if fn := ctx.Index().Function(name, ctx.PHP); fn != nil && len(ctx.Index().FunctionDecls(fn.FQN, ctx.PHP)) == 1 {
			if declaration := FunctionDecl(ctx.File, fn); declaration != nil && unconditionalFunction(declaration) {
				return astquery.ScopeParts(declaration)
			}
		}
	}
	return nil, nil
}

func unconditionalFunction(declaration *syntax.Function) bool {
	switch declaration.Parent().(type) {
	case *syntax.File, *syntax.Namespace:
		return true
	}
	return false
}

// NativeReturns collects explicit returns of one callback, excluding nested
// scopes. A bare return or generator prevents a complete value-only contract.
func NativeReturns(body syntax.Node) ([]syntax.Expr, bool) {
	if body == nil {
		return nil, false
	}
	if e, ok := body.(syntax.Expr); ok {
		return []syntax.Expr{e}, true
	}
	block, ok := body.(*syntax.Block)
	if !ok || !syntax.Terminates(block) {
		return nil, false
	}
	var values []syntax.Expr
	complete := true
	syntax.Inspect(body, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Function, *syntax.Closure, *syntax.ArrowFunction, *syntax.ClassLike:
			return false
		case *syntax.Return:
			if n.Expr == nil {
				complete = false
			} else {
				values = append(values, n.Expr)
			}
		case *syntax.Yield, *syntax.YieldFrom:
			complete = false
		}
		return true
	})
	return values, complete && len(values) > 0
}

// NativeFunctionBody returns a same-file resolved named function body.
func NativeFunctionBody(ctx *analysis.Context, call *syntax.FuncCall) *syntax.Block {
	fn := ctx.Types().ResolveFunction(call)
	decl := FunctionDecl(ctx.File, fn)
	if decl == nil || !unconditionalFunction(decl) || len(ctx.Index().FunctionDecls(fn.FQN, ctx.PHP)) != 1 {
		return nil
	}
	return decl.Body
}

// NativeGeneratorBody recognizes yields owned by this body, not nested scopes.
func NativeGeneratorBody(body *syntax.Block) bool {
	return body != nil && yields(body)
}

// yields reports whether n yields outside nested function-likes and
// classes.
func yields(n syntax.Node) bool {
	found := false
	syntax.Inspect(n, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.Function, *syntax.Closure, *syntax.ArrowFunction, *syntax.ClassLike:
			return false
		case *syntax.Yield, *syntax.YieldFrom:
			found = true
		}
		return !found
	})
	return found
}

// NativeCallbackReachable excludes callback statements after termination and
// bodies whose literal condition proves they cannot execute. Unknown branches
// remain possible; this is a reachability filter, not execution prediction.
// The answer is kept for every rule that asks about n.
func NativeCallbackReachable(ctx *analysis.Context, n syntax.Node) bool {
	known := ctx.Shared(reachableKey{}, func() any { return map[syntax.Node]bool{} }).(map[syntax.Node]bool)
	reachable, ok := known[n]
	if !ok {
		truths := ctx.Shared(truthKey{}, func() any { return truths{} }).(truths)
		reachable = nativeCallbackReachable(n, truths)
		known[n] = reachable
	}
	return reachable
}

type reachableKey struct{}

type truthKey struct{}

// truths keeps the literal truth of each condition asked about: the nodes
// of a long chain of operators each climb through all of its operators.
// Bit 1 is known and bit 0 the truth.
type truths map[syntax.Expr]uint8

func nativeCallbackReachable(n syntax.Node, memo truths) bool {
	// One climb finds the variable scope and the constant branches on the way.
	var scope syntax.Node
	child := n
	for parent := n.Parent(); parent != nil; child, parent = parent, parent.Parent() {
		if syntax.IsVariableScope(parent) {
			scope = parent
			break
		}
		switch x := parent.(type) {
		case *syntax.If:
			truth, known := memo.literalTruth(x.Cond)
			if known && !truth && x.Body.Span().Contains(n.Span()) {
				return false
			}
			if known && truth && x.Else != nil && x.Else.Body.Span().Contains(n.Span()) {
				return false
			}
		case *syntax.Binary:
			// `0 && probe()` never calls the right operand.
			if truth, known := memo.literalTruth(x.Left); known && child == x.Right && shortCircuits(x, truth) {
				return false
			}
		}
	}
	return flowquery.Reachable(n, scope)
}

// literalTruth returns the truth of a condition written with literals only:
// `true`, `false`, `0`, `1`, and `&&` or `||` decided by its left operand.
func (memo truths) literalTruth(e syntax.Expr) (truth, known bool) {
	if bits, seen := memo[e]; seen {
		return bits&1 != 0, bits&2 != 0
	}
	switch x := syntax.UnwrapParens(e).(type) {
	case *syntax.Literal:
		truth, known = x.Raw != "0", x.LitKind == syntax.LitInt && (x.Raw == "0" || x.Raw == "1")
	case *syntax.Binary:
		if left, leftKnown := memo.literalTruth(x.Left); leftKnown && shortCircuits(x, left) {
			truth, known = left, true
		}
	default:
		truth, known = astquery.BoolConst(syntax.UnwrapParens(e))
	}
	var bits uint8
	if truth {
		bits |= 1
	}
	if known {
		bits |= 2
	}
	memo[e] = bits
	return truth, known
}

// shortCircuits reports whether a logical operator skips its right operand
// after a left operand of the given truth.
func shortCircuits(x *syntax.Binary, left bool) bool {
	switch x.Op.Kind {
	case syntax.TBooleanAnd, syntax.TAnd:
		return !left
	case syntax.TBooleanOr, syntax.TOr:
		return left
	}
	return false
}
