package complexity

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/stubs"
)

const (
	GrowingCollectionAggregate     ScanKind = "GrowingCollectionAggregate"
	GrowingCollectionJoin          ScanKind = "GrowingCollectionJoin"
	GrowingCollectionDeduplication ScanKind = "GrowingCollectionDeduplication"
)

const (
	elementInt        uint8 = 1
	elementString     uint8 = 2
	elementEither           = elementInt | elementString
	elementImpossible uint8 = 4
)

type (
	growthElements struct {
		kind     uint8
		nonempty bool
		scalar   bool
	}
	growthConsumerOptions struct {
		nonempty     bool
		separators   []int
		needles      []int
		sets         []int
		setKnown     bool
		setSkipEmpty bool
	}
)

func (g *growthModel) collectionLiteralKind(e syntax.Expr) uint8 {
	e = syntax.UnwrapParens(e)
	if unary, ok := e.(*syntax.Unary); ok && (unary.Op.Kind == syntax.TMinus || unary.Op.Kind == syntax.TPlus) {
		if lit, ok := unary.Expr.(*syntax.Literal); !ok || lit.LitKind != syntax.LitInt {
			return 0
		}
		e = unary.Expr
	}
	literal, ok := e.(*syntax.Literal)
	if !ok {
		return 0
	}
	if literal.LitKind == syntax.LitString {
		if _, ok := syntax.LiteralStringValue(literal); ok {
			return elementString
		}
	}
	if literal.LitKind == syntax.LitInt {
		if _, err := strconv.ParseInt(strings.ReplaceAll(literal.Raw, "_", ""), 0, 64); err == nil {
			return elementInt
		}
	}
	return 0
}

func (g *growthModel) collectionGuard(c *scanCallable, e syntax.Expr, root string) uint8 {
	e = syntax.UnwrapParens(e)
	if binary, ok := e.(*syntax.Binary); ok && binary.Op.Kind == syntax.TBooleanAnd {
		left, right := g.collectionGuard(c, binary.Left, root), g.collectionGuard(c, binary.Right, root)
		if left == elementImpossible || right == elementImpossible {
			return elementImpossible
		}
		if left != 0 && right != 0 {
			if left&right == 0 {
				return elementImpossible
			}
			return left & right
		}
		return left | right
	}
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return 0
	}
	args := scanArgs(call.Args)
	if len(args) != 1 || scanRoot(args[0]) != root {
		return 0
	}
	if g.scan.builtin(c, call, "is_int") {
		return elementInt
	}
	if g.scan.builtin(c, call, "is_string") {
		return elementString
	}
	return 0
}

func (g *growthModel) collectionElementKind(c *scanCallable, e syntax.Expr, at syntax.Node) uint8 {
	if kind := g.collectionLiteralKind(e); kind != 0 {
		return kind
	}
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok || variable.NameExpr != nil || syntax.Superglobal(variable.Name) {
		return 0
	}
	return g.collectionBindingKind(c, variable, at)
}

func (g *growthModel) collectionLiteralElements(c *scanCallable, array *syntax.Array) growthElements {
	proof := growthElements{kind: elementEither, scalar: true, nonempty: len(array.Items) > 0}
	for _, item := range array.Items {
		if item == nil || item.ByRef || item.Unpack {
			return growthElements{}
		}
		proof.kind &= g.collectionElementKind(c, item.Value, array)
		proof.scalar = proof.scalar && g.collectionElementScalar(c, item.Value, array)
	}
	return proof
}

func collectionInitialPart(proof growthElements, container bool) growthPart {
	proof.scalar = proof.scalar || proof.kind != 0
	return growthPart{param: -1, arrayOnly: true, emptyArray: !proof.nonempty, consumerContainer: container, elements: map[string]growthElements{"": proof}, excluded: map[string]bool{}, grown: map[string]syntax.Span{}}
}

func (g *growthModel) checkCollectionConsumers(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) {
	if !g.collectionRelevant(c) {
		return
	}
	call, ok := n.(*syntax.FuncCall)
	if !ok {
		return
	}
	args := scanArgs(call.Args)
	for _, name := range []string{"array_sum", "array_product", "min", "max"} {
		if len(args) == 1 && g.scan.builtin(c, call, name) {
			g.processConsumer(c, n, g.collectionValue(c, args[0], s), loop, publish, GrowingCollectionAggregate, name, growthConsumerOptions{nonempty: name == "min" || name == "max"})
		}
	}
	if g.scan.builtin(c, call, "implode") {
		var source syntax.Expr
		options := growthConsumerOptions{}
		valid := false
		if len(args) == 1 {
			source = args[0]
			valid = true
		}
		if len(args) == 2 {
			source = args[1]
			options, valid = g.collectionSeparator(c, args[0], s, loop, n)
		}
		if valid {
			g.processConsumer(c, n, g.collectionValue(c, source, s), loop, publish, GrowingCollectionJoin, "implode", options)
		}
	}
	if g.scan.builtin(c, call, "array_unique") && len(args) >= 1 && len(args) <= 2 && (len(args) == 1 || g.collectionStringFlag(c, args[1])) {
		if !g.collectionWriteback(n, args[0]) {
			g.processConsumer(c, n, g.collectionValue(c, args[0], s), loop, publish, GrowingCollectionDeduplication, "array_unique")
		}
	}
}

func (g *growthModel) collectionStringFlag(c *scanCallable, e syntax.Expr) bool {
	constant, ok := e.(*syntax.ConstFetch)
	if !ok || constant.Name == nil {
		return false
	}
	name := constant.Name.Value
	f, b := c.resolver.Const(name, constant.Span().Start)
	decl := g.scan.constant(c, f)
	if !decl.ok && b != "" {
		decl = g.scan.constant(c, b)
	}
	if !decl.ok && (f == "SORT_STRING" || b == "SORT_STRING") {
		if stub := stubs.Index().Constant("SORT_STRING", g.scan.php); stub != nil {
			decl = answer{ok: true, name: stub.FQN, builtin: stub.Builtin}
		}
	}
	return decl.ok && decl.builtin && decl.name == "SORT_STRING"
}

func (g *growthModel) collectionWriteback(n syntax.Node, source syntax.Expr) bool {
	root, path, ok := growPath(source)
	if !ok {
		return true
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		if a, ok := p.(*syntax.Assign); ok {
			r, k, valid := growPath(a.Var)
			return valid && r == root && k == path
		}
		switch p.(type) {
		case *syntax.ExprStmt, *syntax.Return:
			return false
		}
	}
	return false
}

func collectionAccept(kind ScanKind, p growthPart, options growthConsumerOptions) bool {
	proof := p.elements[p.path]
	switch kind {
	case GrowingCollectionSetOperation:
		return proof.scalar && options.setKnown
	case GrowingCollectionSearch, GrowingCollectionFilter:
		return proof.scalar
	case GrowingCollectionAggregate:
		return proof.kind&elementInt != 0 && (!options.nonempty || proof.nonempty)
	case GrowingCollectionJoin, GrowingCollectionDeduplication:
		return proof.kind&elementString != 0
	}
	return true
}

func collectionMergeSeparators(old, add []int) []int {
	for _, param := range add {
		found := false
		for _, existing := range old {
			found = found || existing == param
		}
		if !found {
			old = append(old, param)
		}
	}
	return old
}

func (g *growthModel) collectionSeparator(c *scanCallable, e syntax.Expr, s growthState, loop, n syntax.Node) (growthConsumerOptions, bool) {
	options := growthConsumerOptions{}
	if _, ok := growthLiteralString(e); ok {
		return options, true
	}
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok || variable.NameExpr != nil || syntax.Superglobal(variable.Name) {
		return options, false
	}
	parts := g.value(c, e, s)
	if len(parts) == 0 {
		return options, false
	}
	for _, part := range parts {
		if part.arrayOnly || part.consumerContainer || part.conditional || part.location != "" {
			return options, false
		}
		abstract := false
		if loop == nil && part.param >= 0 && part.param < len(c.params) {
			param := c.params[part.param]
			if param.ByRef || param.Variadic {
				return options, false
			}
			if param.Type == nil {
				abstract = true
			} else if name, ok := param.Type.(*syntax.Name); ok && (strings.EqualFold(name.Value, "string") || strings.EqualFold(name.Value, "mixed")) {
				abstract = true
			}
			if abstract {
				options.separators = collectionMergeSeparators(options.separators, []int{part.param})
			}
		}
		if !part.stringOnly && !abstract {
			return options, false
		}
	}
	body := g.collectionBody(c)
	binding := body.bindings["$"+variable.Name]
	if body.unknown || body.global {
		return options, false
	}
	if binding != nil {
		if binding.unsafe || binding.foreachValue || len(binding.definitions) > 1 {
			return options, false
		}
		if len(binding.definitions) == 1 {
			definition := binding.definitions[0]
			if definition.ByRef || definition.Op.Kind != syntax.TEqual || definition.Span().End >= n.Span().Start || !growthDominates(definition, n, loop) {
				return options, false
			}
		}
	}
	return options, true
}

func (g *growthModel) collectionForwardOptions(c, target *scanCallable, n syntax.Expr, s growthState, loop syntax.Node, sink growthSink, args []syntax.Expr) (growthConsumerOptions, bool) {
	options := growthConsumerOptions{nonempty: sink.nonempty, setSkipEmpty: sink.setSkipEmpty}
	if (collectionKind(sink.kind) || sink.kind == GrowingStringTransform || sink.kind == GrowingStringSplit || sink.kind == GrowingStringReplacement) && !g.collectionArguments(c, target, args, n, s) {
		return options, false
	}
	if sink.kind == GrowingCollectionSetOperation {
		options.setKnown = true
		for _, param := range sink.sets {
			if param >= len(args) || sink.param >= len(args) {
				return options, false
			}
			next, ok := g.collectionSetOptions(c, args[sink.param], args[param], s, loop, n, sink.setSkipEmpty)
			if !ok {
				return options, false
			}
			options.setKnown = options.setKnown && next.setKnown
			options.sets = collectionMergeSeparators(options.sets, next.sets)
		}
	}
	for _, param := range sink.needles {
		if param >= len(args) {
			return options, false
		}
		next, ok := g.collectionNeedle(c, args[param], s, loop, n)
		if !ok {
			return options, false
		}
		options.needles = collectionMergeSeparators(options.needles, next.needles)
	}
	for _, param := range sink.separators {
		if param >= len(args) {
			return options, false
		}
		next, ok := g.collectionSeparator(c, args[param], s, loop, n)
		if !ok {
			return options, false
		}
		options.separators = collectionMergeSeparators(options.separators, next.separators)
	}
	return options, true
}

func collectionProof(parts []growthPart, kind uint8) bool {
	for _, part := range parts {
		if part.arrayOnly && !part.conditional && !part.consumerUnsafe && part.location == "" && part.elements[part.path].kind&kind != 0 {
			return true
		}
	}
	return false
}

func (g *growthModel) collectionReadOnly(c *scanCallable, e syntax.Expr, s growthState) bool {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return false
	}
	args := scanArgs(call.Args)
	for _, name := range []string{"array_sum", "array_product", "min", "max"} {
		if len(args) == 1 && g.scan.builtin(c, call, name) {
			return collectionProof(g.collectionValue(c, args[0], s), elementInt)
		}
	}
	if g.scan.builtin(c, call, "implode") {
		if len(args) == 1 {
			return collectionProof(g.collectionValue(c, args[0], s), elementString)
		}
		if len(args) == 2 {
			separator := g.value(c, args[0], s)
			for _, part := range separator {
				if !part.stringOnly || part.arrayOnly || part.location != "" || part.conditional {
					return false
				}
			}
			return len(separator) > 0 && collectionProof(g.collectionValue(c, args[1], s), elementString)
		}
	}
	return len(args) >= 1 && len(args) <= 2 && g.scan.builtin(c, call, "array_unique") && (len(args) == 1 || g.collectionStringFlag(c, args[1])) && collectionProof(g.collectionValue(c, args[0], s), elementString)
}

func (g *growthModel) collectionGrowth(c *scanCallable, loop syntax.Node, s growthState) growthState {
	if !g.collectionLoopRelevant(c, loop) {
		return s
	}
	eligible := false
	for _, parts := range s {
		for _, part := range parts {
			if !part.arrayOnly || part.conditional || part.consumerUnsafe || len(part.grown) == 0 {
				continue
			}
			for _, proof := range part.elements {
				eligible = eligible || proof.kind != 0 || proof.scalar
			}
		}
	}
	if !eligible {
		return s
	}
	kinds := map[string]map[string]uint8{}
	record := func(root, path string, kind uint8) {
		for _, part := range s[root] {
			for key := range part.elements {
				absolute := part.location + strings.TrimPrefix(key, part.path)
				if path == absolute || !growBelow(path, absolute) {
					continue
				}
				if kinds[root] == nil {
					kinds[root] = map[string]uint8{}
				}
				kinds[root][absolute] = 0
			}
		}

		if kinds[root] == nil {
			kinds[root] = map[string]uint8{}
		}
		if old, ok := kinds[root][path]; ok {
			kinds[root][path] = old & kind
		} else {
			kinds[root][path] = kind
		}
	}
	for _, n := range g.collectionBody(c).loopEffects[loop] {
		g.budget--
		if g.budget < 0 {
			break
		}
		if growUnreachable(n, loop) {
			continue
		}
		switch x := n.(type) {
		case *syntax.Assign:
			if root := scanRoot(x.Var); root != "" {
				record(root, "", 0)
			}
			if dim, ok := x.Var.(*syntax.ArrayDimFetch); ok {
				if root, path, ok := growPath(dim.Var); ok {
					kind := uint8(0)
					if !x.ByRef && x.Op.Kind == syntax.TEqual {
						kind = g.collectionElementKind(c, x.Value, x)
					}
					if g.collectionElementScalar(c, x.Value, x) && !x.ByRef && x.Op.Kind == syntax.TEqual {
						kind |= elementScalarProof
					}
					record(root, path, kind)
				}
			}
		case *syntax.IncDec:
			if dim, ok := x.Var.(*syntax.ArrayDimFetch); ok {
				if root, path, ok := growPath(dim.Var); ok {
					record(root, path, 0)
				}
			}
		}
		if e, ok := n.(syntax.Expr); ok {
			if target := g.target(c, e); target != nil {
				args := scanCallArgs(e)
				for _, append := range g.appends[target.key] {
					if append.param < len(args) {
						if root, path, ok := growPath(args[append.param]); ok {
							kind := uint8(0)
							if append.site != nil && g.collectionArguments(c, target, args, e, s) {
								kind = g.collectionElementKind(target, append.site.Value, append.site)
								if g.collectionElementScalar(target, append.site.Value, append.site) {
									kind |= elementScalarProof
								}
							}
							record(root, path+append.path, kind)
						}
					}
				}
			}
		}
	}
	for root, paths := range kinds {
		for i, part := range s[root] {
			for path, kind := range paths {
				if !growBelow(path, part.location) {
					continue
				}

				key := part.path + strings.TrimPrefix(path, part.location)
				proof, known := part.elements[key]
				if !known {
					if part.emptyArray {
						proof.kind = elementEither
						proof.scalar = true
					}
				}
				proof.kind &= kind & elementEither
				proof.scalar = proof.scalar && kind&elementScalarProof != 0
				s[root][i].elements[key] = proof

			}
		}
	}
	return s
}

func (g *growthModel) collectionAppended(a *syntax.Assign, s growthState) {
	dim, ok := a.Var.(*syntax.ArrayDimFetch)
	if !ok || dim.Dim != nil || a.ByRef || a.Op.Kind != syntax.TEqual {
		return
	}
	root, path, ok := growPath(dim.Var)
	if !ok {
		return
	}
	for i, part := range s[root] {
		if !growBelow(path, part.location) {
			continue
		}

		key := part.path + strings.TrimPrefix(path, part.location)
		proof := part.elements[key]
		proof.nonempty = true
		if s[root][i].elements == nil {
			s[root][i].elements = map[string]growthElements{}
		}
		s[root][i].elements[key] = proof

	}
}

func (g *growthModel) collectionUnset(unset *syntax.Unset, s growthState) {
	for _, value := range unset.Vars {
		root, _, ok := growPath(value)
		if !ok {
			continue
		}
		for i, part := range s[root] {
			for key, proof := range part.elements {
				proof.nonempty = false
				s[root][i].elements[key] = proof
			}
		}
	}
}

func (g *growthModel) collectionArguments(c, target *scanCallable, args []syntax.Expr, at syntax.Node, s growthState) bool {
	required := 0
	for _, param := range target.params {
		if param.Default == nil {
			required++
		}
	}
	if len(args) < required || len(args) > len(target.params) {
		return false
	}
	for i, arg := range args {
		typ := target.params[i].Type
		if typ == nil {
			continue
		}
		name, ok := typ.(*syntax.Name)
		if !ok {
			return false
		}
		switch strings.ToLower(name.Value) {
		case "mixed":
			continue
		case "array":
			native := false
			for _, part := range g.value(c, arg, s) {
				native = native || (part.arrayOnly && !part.conditional && part.location == "")
			}
			if !native {
				return false
			}
		case "int":
			if g.collectionElementKind(c, arg, at)&elementInt == 0 {
				return false
			}
		case "string":
			native := g.collectionElementKind(c, arg, at)&elementString != 0
			for _, part := range g.collectionValue(c, arg, s) {
				native = native || part.stringOnly && !part.conditional && !part.consumerUnsafe && part.location == ""
			}
			if !native {
				return false
			}
		case "bool":
			constant, ok := arg.(*syntax.ConstFetch)
			if !ok || constant.Name == nil || (!strings.EqualFold(constant.Name.Value, "true") && !strings.EqualFold(constant.Name.Value, "false")) {
				return false
			}
		case "float":
			literal, ok := arg.(*syntax.Literal)
			if !ok || literal.LitKind != syntax.LitFloat {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// collectionValue skips inputs with no tracked whole-collection provenance.
// Literal outer containers cannot be loop-carried growing collections.
func (g *growthModel) collectionValue(c *scanCallable, e syntax.Expr, s growthState) []growthPart {
	if root, path, ok := growPath(e); ok {
		if path == "" {
			return s[root]
		}
		if len(s[root]) == 0 {
			return nil
		}
		return g.value(c, e, s)
	}
	if g.target(c, e) != nil {
		return g.value(c, e, s)
	}
	return nil
}
