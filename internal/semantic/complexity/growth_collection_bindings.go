package complexity

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

type collectionSite struct {
	node   syntax.Node
	target *scanCallable
	native bool
	effect bool
}

type (
	collectionBinding struct {
		dimWrites    []syntax.Node
		definitions  []*syntax.Assign
		unsafe       bool
		foreachValue bool
	}
	collectionBody struct {
		sites          []collectionSite
		loops          map[syntax.Node]bool
		loopEffects    map[syntax.Node][]syntax.Node
		latestConsumer uint32
		loopUnknown    bool
		native         bool
		targets        []*scanCallable
		bindings       map[string]*collectionBinding
		unknown        bool
		noReturn       bool
		global         bool
	}
)

func (g *growthModel) collectionBody(c *scanCallable) *collectionBody {
	if g.collectionBodies == nil {
		g.collectionBodies = map[*scanCallable]*collectionBody{}
	}
	if old := g.collectionBodies[c]; old != nil {
		return old
	}
	body := &collectionBody{bindings: map[string]*collectionBinding{}}
	g.collectionBodies[c] = body
	binding := func(root string) *collectionBinding {
		if body.bindings[root] == nil {
			body.bindings[root] = &collectionBinding{}
		}
		return body.bindings[root]
	}
	for _, param := range c.params {
		if param.ByRef && param.Var != nil {
			binding("$" + param.Var.Name).unsafe = true
		}
	}
	budget := 8192
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		budget--
		if budget < 0 {
			body.unknown = true
			return false
		}
		if n != c.body {
			switch nested := n.(type) {
			case *syntax.Closure:
				for _, use := range nested.Uses {
					if use.ByRef && use.Var != nil {
						binding("$" + use.Var.Name).unsafe = true
					}
				}
				return false
			case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
				return false
			}
		}
		switch x := n.(type) {
		case *syntax.Assign:
			body.sites = append(body.sites, collectionSite{node: n, effect: true})
			if _, ok := x.Var.(*syntax.ArrayDimFetch); ok {
				binding(growBase(x.Var)).dimWrites = append(binding(growBase(x.Var)).dimWrites, n)
			}
			root := scanRoot(x.Var)
			if root != "" {
				binding(root).definitions = append(binding(root).definitions, x)
			}
			if x.ByRef {
				binding(growBase(x.Var)).unsafe = true
				binding(growBase(x.Value)).unsafe = true
			}
			if root == "" {
				if _, ok := x.Var.(*syntax.Variable); ok {
					body.global = true
				}
			}
		case *syntax.Foreach:
			if root := scanRoot(x.Key); root != "" {
				binding(root).foreachValue = true
			}
			if root := scanRoot(x.Value); root != "" {
				binding(root).foreachValue = true
				if x.ByRef {
					binding(root).unsafe = true
				}
			}
		case *syntax.Catch:
			if x.Var != nil {
				binding("$" + x.Var.Name).unsafe = true
			}
		case *syntax.IncDec:
			body.sites = append(body.sites, collectionSite{node: n, effect: true})
			binding(growBase(x.Var)).unsafe = true
		case *syntax.Unset:
			for _, v := range x.Vars {
				binding(growBase(v)).unsafe = true
			}
		case *syntax.Variable:
			if x.NameExpr != nil {
				body.global = true
			}
		case *syntax.Throw, *syntax.Exit:
			body.noReturn = true
		case *syntax.Global, *syntax.Eval, *syntax.Include:
			body.global = true
		}
		if e, ok := n.(syntax.Expr); ok {
			target := g.target(c, e)
			if target != nil {
				body.targets = append(body.targets, target)
				body.sites = append(body.sites, collectionSite{node: n, target: target, effect: true})
			}
			pure := false
			if call, ok := e.(*syntax.FuncCall); ok {
				args := scanArgs(call.Args)
				for _, name := range []string{"array_sum", "array_product", "min", "max", "implode", "array_unique", "in_array", "array_search", "array_filter", "array_diff", "array_intersect"} {
					valid := len(args) == 1
					if name == "implode" || name == "array_unique" {
						valid = len(args) >= 1 && len(args) <= 2
					}
					if name == "array_diff" || name == "array_intersect" {
						valid = len(args) == 2
					}
					if name == "in_array" || name == "array_search" {
						valid = len(args) == 3 && scanTrue(args[2])
					}
					if valid && g.scan.builtin(c, call, name) {
						source := args[0]
						if name == "in_array" || name == "array_search" {
							source = args[1]
						}
						if name == "implode" && len(args) == 2 {
							source = args[1]
						}
						if _, _, rooted := growPath(source); rooted || g.target(c, source) != nil {
							body.native = true
							body.sites = append(body.sites, collectionSite{node: n, native: true})
						}
					}
				}
				if _, valid := g.replacementInput(c, call); valid {
					pure = true
				}
				if len(args) == 2 && (g.scan.builtin(c, call, "array_diff") || g.scan.builtin(c, call, "array_intersect")) {
					pure = true
				}
				if len(args) == 3 && scanTrue(args[2]) && (g.scan.builtin(c, call, "in_array") || g.scan.builtin(c, call, "array_search")) {
					pure = true
				}
				for _, name := range []string{"is_int", "is_string", "strlen", "str_contains", "strpos", "stripos", "substr_count", "str_split", "implode"} {
					pure = pure || g.scan.builtin(c, call, name)
				}
				if g.scan.builtin(c, call, "extract") {
					body.global = true
				}
			}
			for i, arg := range scanCallArgs(e) {
				root := growBase(arg)
				if root != "" && !pure && (target == nil || i >= len(target.params) || target.params[i].ByRef) {
					binding(root).unsafe = true
				}
			}
		}
		return true
	})
	return body
}

func (g *growthModel) collectionRelevant(c *scanCallable) bool {
	if g.collectionRelevantMemo == nil {
		g.collectionRelevantMemo = map[*scanCallable]bool{}
	}
	if old, ok := g.collectionRelevantMemo[c]; ok {
		return old
	}
	var walk func(*scanCallable, int, map[*scanCallable]bool) bool
	walk = func(at *scanCallable, depth int, seen map[*scanCallable]bool) bool {
		if depth > 5 || seen[at] || at.body == nil {
			return false
		}
		seen[at] = true
		body := g.collectionBody(at)
		if body.native {
			return true
		}
		for _, target := range body.targets {
			if walk(target, depth+1, seen) {
				return true
			}
		}
		return false
	}
	result := walk(c, 0, map[*scanCallable]bool{})
	g.collectionRelevantMemo[c] = result
	return result
}

func (g *growthModel) collectionBindingKind(c *scanCallable, variable *syntax.Variable, at syntax.Node) uint8 {
	body := g.collectionBody(c)
	if body.unknown || body.global {
		return 0
	}
	root := "$" + variable.Name
	binding := body.bindings[root]
	kind := uint8(0)
	if binding != nil && binding.unsafe {
		return 0
	}
	for _, param := range c.params {
		if param.Var != nil && !param.ByRef && param.Var.Name == variable.Name {
			if typ, ok := param.Type.(*syntax.Name); ok {
				if strings.EqualFold(typ.Value, "int") {
					kind = elementInt
				}
				if strings.EqualFold(typ.Value, "string") {
					kind = elementString
				}
			}
		}
	}
	if binding != nil {
		if binding.foreachValue {
			kind = 0
		}
		if len(binding.definitions) > 0 {
			if len(binding.definitions) != 1 {
				return 0
			}
			definition := binding.definitions[0]
			if definition.ByRef || definition.Op.Kind != syntax.TEqual || definition.Span().End >= at.Span().Start || !growthDominates(definition, at, regexLoop(at, c.body)) {
				return 0
			}
			kind = g.collectionLiteralKind(definition.Value)
		}
	}
	for parent := at.Parent(); parent != nil && parent != c.body; parent = parent.Parent() {
		if branch, ok := parent.(*syntax.If); ok && growthContains(branch.Body, at.Span()) {
			guard := g.collectionGuard(c, branch.Cond, root)
			if guard == elementImpossible {
				return 0
			}
			if guard != 0 {
				if kind != 0 {
					kind &= guard
					if kind == 0 {
						return 0
					}
				} else {
					kind = guard
				}
			}
		}
	}
	return kind
}

func collectionKind(kind ScanKind) bool {
	return kind == GrowingCollectionAggregate || kind == GrowingCollectionJoin || kind == GrowingCollectionDeduplication || kind == GrowingCollectionSearch || kind == GrowingCollectionFilter || kind == GrowingCollectionSetOperation
}

func (g *growthModel) collectionSummaryCompatible(c *scanCallable, p growthPart, kinds ...ScanKind) bool {
	if p.location != "" {
		return false
	}
	if p.param >= 0 && p.param < len(c.params) {
		if g.collectionBody(c).noReturn {
			return false
		}
		for _, param := range c.params {
			if param.Variadic || param.ByRef {
				return false
			}
		}
		typ := c.params[p.param].Type
		if typ != nil {
			expected := "array"
			if len(kinds) > 0 && stringGrowthConsumer(kinds[0]) {
				expected = "string"
			}
			if name, ok := typ.(*syntax.Name); !ok || (!strings.EqualFold(name.Value, expected) && !strings.EqualFold(name.Value, "mixed")) {
				return false
			}
		}
	}
	return true
}

// collectionLoopRelevant indexes candidate ancestors once, rather than inspecting
// every loop in a callable that contains an unrelated collection operation.
func (g *growthModel) collectionLoopRelevant(c *scanCallable, loop syntax.Node) bool {
	body := g.collectionBody(c)
	if body.loopUnknown || body.unknown {
		g.budget = -1
		return false
	}
	if body.loops == nil {
		body.loops = map[syntax.Node]bool{}
		body.loopEffects = map[syntax.Node][]syntax.Node{}
		remaining := 8192
		for _, site := range body.sites {
			candidate := site.native || site.target != nil && g.collectionRelevant(site.target)
			if candidate && site.node.Span().Start > body.latestConsumer {
				body.latestConsumer = site.node.Span().Start
			}
			for parent := site.node.Parent(); parent != nil && parent != c.body; parent = parent.Parent() {
				remaining--
				if remaining < 0 {
					body.loopUnknown = true
					g.budget = -1
					return false
				}
				switch parent.(type) {
				case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
					if candidate {
						body.loops[parent] = true
					}
					if site.effect {
						body.loopEffects[parent] = append(body.loopEffects[parent], site.node)
					}
				}
			}
		}
	}
	// Earlier loops can leave entries retained by a later consuming loop.
	return body.loops[loop] || loop.Span().End < body.latestConsumer
}
