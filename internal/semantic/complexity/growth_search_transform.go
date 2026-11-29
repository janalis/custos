package complexity

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

const (
	GrowingCollectionSearch ScanKind = "GrowingCollectionSearch"
	GrowingStringTransform  ScanKind = "GrowingStringTransform"
	elementScalarProof      uint8    = 8
)

func scanTrue(e syntax.Expr) bool {
	constant, ok := e.(*syntax.ConstFetch)
	return ok && constant.Name != nil && strings.EqualFold(constant.Name.Value, "true")
}

type scalarProofKey struct {
	c  *scanCallable
	e  syntax.Expr
	at syntax.Node
}

func (g *growthModel) collectionElementScalar(c *scanCallable, e syntax.Expr, at syntax.Node) bool {
	key := scalarProofKey{c, e, at}
	if g.scalarProofs == nil {
		g.scalarProofs = map[scalarProofKey]bool{}
	}
	if value, ok := g.scalarProofs[key]; ok {
		return value
	}
	value := g.collectionScalarProof(c, e, at)
	g.scalarProofs[key] = value
	return value
}

func (g *growthModel) collectionScalarProof(c *scanCallable, e syntax.Expr, at syntax.Node) bool {
	if g.collectionElementKind(c, e, at) != 0 {
		return true
	}
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok || variable.NameExpr != nil || syntax.Superglobal(variable.Name) {
		return false
	}
	body := g.collectionBody(c)
	binding := body.bindings["$"+variable.Name]
	if body.unknown || body.global || binding != nil && (binding.unsafe || len(binding.definitions) > 0) {
		return false
	}
	for p := at.Parent(); p != nil && p != c.body; p = p.Parent() {
		g.budget--
		if g.budget < 0 {
			return false
		}
		branch, ok := p.(*syntax.If)
		if !ok || !growthContains(branch.Body, at.Span()) {
			continue
		}
		binary, ok := syntax.UnwrapParens(branch.Cond).(*syntax.Binary)
		if ok && binary.Op.Kind == syntax.TBooleanOr {
			left := g.collectionGuard(c, binary.Left, "$"+variable.Name)
			right := g.collectionGuard(c, binary.Right, "$"+variable.Name)
			if left != 0 && right != 0 && left != elementImpossible && right != elementImpossible {
				return true
			}
		}
	}
	return false
}

func (g *growthModel) collectionNeedle(c *scanCallable, e syntax.Expr, s growthState, loop, n syntax.Node) (growthConsumerOptions, bool) {
	options := growthConsumerOptions{}
	variable, variableOK := syntax.UnwrapParens(e).(*syntax.Variable)
	if variableOK && loop == nil {
		body := g.collectionBody(c)
		binding := body.bindings["$"+variable.Name]
		if !body.unknown && !body.global && (binding == nil || !binding.unsafe && !binding.foreachValue && len(binding.definitions) == 0) {
			for i, param := range c.params {
				if param.Var == nil || param.Var.Name != variable.Name || param.ByRef || param.Variadic {
					continue
				}
				if param.Type != nil {
					name, ok := param.Type.(*syntax.Name)
					if !ok || (!strings.EqualFold(name.Value, "int") && !strings.EqualFold(name.Value, "string") && !strings.EqualFold(name.Value, "mixed")) {
						return options, false
					}
				}
				options.needles = []int{i}
				return options, true
			}
		}
	}
	return options, g.collectionElementScalar(c, e, n)
}

func (g *growthModel) checkSearchTransform(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) {
	call, ok := n.(*syntax.FuncCall)
	if !ok {
		return
	}
	args := scanArgs(call.Args)
	if len(args) == 3 && scanTrue(args[2]) {
		for _, name := range []string{"in_array", "array_search"} {
			if !g.scan.builtin(c, call, name) {
				continue
			}
			options, valid := g.collectionNeedle(c, args[0], s, loop, n)
			if valid {
				g.processConsumer(c, n, g.collectionValue(c, args[1], s), loop, publish, GrowingCollectionSearch, name, options)
			}
		}
	}
	if len(args) == 1 {
		for _, name := range []string{"strrev", "str_rot13", "bin2hex", "base64_encode"} {
			if g.scan.builtin(c, call, name) && !g.collectionWriteback(n, args[0]) {
				g.processConsumer(c, n, g.collectionValue(c, args[0], s), loop, publish, GrowingStringTransform, name)
			}
		}
	}
}

func (g *growthModel) searchTransformReadOnly(c *scanCallable, e syntax.Expr, s growthState) bool {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return false
	}
	args := scanArgs(call.Args)
	if len(args) == 3 && scanTrue(args[2]) && (g.scan.builtin(c, call, "in_array") || g.scan.builtin(c, call, "array_search")) {
		if !g.collectionElementScalar(c, args[0], e) {
			return false
		}
		for _, part := range g.collectionValue(c, args[1], s) {
			if part.arrayOnly && !part.conditional && !part.consumerUnsafe && part.location == "" && part.elements[part.path].scalar {
				return true
			}
		}
	}
	if len(args) == 1 {
		native := false
		for _, name := range []string{"strrev", "str_rot13", "bin2hex", "base64_encode"} {
			native = native || g.scan.builtin(c, call, name)
		}
		if native {
			for _, part := range g.collectionValue(c, args[0], s) {
				if part.stringOnly && !part.conditional && !part.consumerUnsafe && part.location == "" {
					return true
				}
			}
		}
	}
	return false
}
