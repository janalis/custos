package complexity

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

const (
	GrowingStringReplacement      ScanKind = "GrowingStringReplacement"
	GrowingCollectionSetOperation ScanKind = "GrowingCollectionSetOperation"
)

type setBindingKey struct {
	c        *scanCallable
	root     string
	loop, at syntax.Node
}

func (g *growthModel) replacementInput(c *scanCallable, call *syntax.FuncCall) (syntax.Expr, bool) {
	args := scanArgs(call.Args)
	if len(args) != 3 || !g.scan.builtin(c, call, "str_replace") {
		return nil, false
	}
	search, ok := growthLiteralString(args[0])
	if !ok || search == "" {
		return nil, false
	}
	if _, ok := growthLiteralString(args[1]); !ok {
		return nil, false
	}
	return args[2], true
}

func (g *growthModel) stableSetBinding(c *scanCallable, variable *syntax.Variable, loop, at syntax.Node) bool {
	key := setBindingKey{c, "$" + variable.Name, loop, at}
	if g.setBindings == nil {
		g.setBindings = map[setBindingKey]bool{}
	}
	if old, ok := g.setBindings[key]; ok {
		return old
	}
	stable := g.setBindingProof(c, variable, loop, at)
	g.setBindings[key] = stable
	return stable
}

func (g *growthModel) setBindingProof(c *scanCallable, variable *syntax.Variable, loop, at syntax.Node) bool {
	if variable.NameExpr != nil || syntax.Superglobal(variable.Name) {
		return false
	}
	body := g.collectionBody(c)
	if body.unknown || body.global {
		return false
	}
	binding := body.bindings["$"+variable.Name]
	if binding == nil {
		return true
	}
	if binding.unsafe || binding.foreachValue || len(binding.definitions) > 1 {
		return false
	}
	if len(binding.definitions) == 1 {
		definition := binding.definitions[0]
		if definition.ByRef || definition.Op.Kind != syntax.TEqual || definition.Span().End >= at.Span().Start || !growthDominates(definition, at, loop) {
			return false
		}
		if _, ok := syntax.UnwrapParens(definition.Value).(*syntax.Array); !ok {
			return false
		}
	}
	for _, write := range binding.dimWrites {
		g.budget--
		if g.budget < 0 {
			return false
		}
		if loop == nil || loop.Span().Contains(write.Span()) {
			return false
		}
	}
	return true
}

func (g *growthModel) collectionSetOptions(c *scanCallable, first, second syntax.Expr, s growthState, loop, at syntax.Node, skipEmpty ...bool) (growthConsumerOptions, bool) {
	options := growthConsumerOptions{}
	if len(skipEmpty) > 0 {
		options.setSkipEmpty = skipEmpty[0]
	}
	variable, ok := syntax.UnwrapParens(second).(*syntax.Variable)
	if !ok || !g.stableSetBinding(c, variable, loop, at) {
		return options, false
	}
	if options.setSkipEmpty && g.setEmptyAt(c, variable, at) {
		return options, false
	}
	firstRoot, _, firstKnown := growPath(first)
	firstBinding := g.collectionBody(c).bindings[firstRoot]
	if !firstKnown || firstRoot == "$"+variable.Name || firstBinding != nil && firstBinding.unsafe {
		return options, false
	}
	parts := g.collectionValue(c, second, s)
	options.setKnown = scalarCollection(parts)
	for _, part := range parts {
		if part.location != "" {
			continue
		}
		if part.conditional || part.consumerUnsafe {
			return options, false
		}
		if part.param >= 0 && part.param < len(c.params) {
			param := c.params[part.param]
			if param.ByRef || param.Variadic {
				return options, false
			}
			if param.Type != nil {
				name, ok := param.Type.(*syntax.Name)
				if !ok || (!strings.EqualFold(name.Value, "array") && !strings.EqualFold(name.Value, "mixed")) {
					return options, false
				}
			}
			options.sets = collectionMergeSeparators(options.sets, []int{part.param})
		}
	}
	return options, options.setKnown || len(options.sets) > 0
}

func (g *growthModel) checkReplacementSet(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) {
	call, ok := n.(*syntax.FuncCall)
	if !ok {
		return
	}
	if input, valid := g.replacementInput(c, call); valid && !g.collectionWriteback(n, input) {
		root, _, known := growPath(input)
		binding := g.collectionBody(c).bindings[root]
		if known && binding != nil && binding.unsafe {
			return
		}
		g.processConsumer(c, n, g.collectionValue(c, input, s), loop, publish, GrowingStringReplacement, "str_replace")
	}
	args := scanArgs(call.Args)
	if len(args) != 2 {
		return
	}
	for _, name := range []string{"array_diff", "array_intersect"} {
		if !g.scan.builtin(c, call, name) || g.collectionWriteback(n, args[0]) || g.collectionWriteback(n, args[1]) {
			continue
		}
		options, valid := g.collectionSetOptions(c, args[0], args[1], s, loop, n, name == "array_diff")
		if valid {
			g.processConsumer(c, n, g.collectionValue(c, args[0], s), loop, publish, GrowingCollectionSetOperation, name, options)
		}
	}
}

func (g *growthModel) replacementSetReadOnly(c *scanCallable, e syntax.Expr, s growthState) bool {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return false
	}
	if input, valid := g.replacementInput(c, call); valid {
		for _, part := range g.collectionValue(c, input, s) {
			if part.stringOnly && !part.conditional && !part.consumerUnsafe && part.location == "" {
				return true
			}
		}
	}
	args := scanArgs(call.Args)
	return len(args) == 2 && (g.scan.builtin(c, call, "array_diff") || g.scan.builtin(c, call, "array_intersect")) && scalarCollection(g.collectionValue(c, args[0], s)) && scalarCollection(g.collectionValue(c, args[1], s))
}

func (g *growthModel) setEmptyAt(c *scanCallable, variable *syntax.Variable, at syntax.Node) bool {
	binding := g.collectionBody(c).bindings["$"+variable.Name]
	if binding == nil || len(binding.definitions) != 1 {
		return false
	}
	array, ok := syntax.UnwrapParens(binding.definitions[0].Value).(*syntax.Array)
	if !ok || len(array.Items) != 0 {
		return false
	}
	for _, write := range binding.dimWrites {
		g.budget--
		if g.budget < 0 || write.Span().Start < at.Span().Start {
			return false
		}
	}
	return true
}
