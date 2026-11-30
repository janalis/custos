package complexity

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// GrowingCollectionSort identifies repeated sorting of retained append growth.
const GrowingCollectionSort ScanKind = "GrowingCollectionSort"

func growNonempty(a *syntax.Assign) bool {
	if dim, ok := a.Var.(*syntax.ArrayDimFetch); ok && dim.Dim == nil && a.Op.Kind == syntax.TEqual {
		return true
	}
	if a.Op.Kind != syntax.TConcatEqual {
		return false
	}
	literal, ok := syntax.UnwrapParens(a.Value).(*syntax.Literal)
	if !ok {
		return false
	}
	value, ok := syntax.LiteralStringValue(literal)
	return ok && value != ""
}

func (g *growthModel) processConsumer(c *scanCallable, n syntax.Node, parts []growthPart, loop syntax.Node, publish bool, kind ScanKind, via string, options ...growthConsumerOptions) {
	opt := growthConsumerOptions{}
	if len(options) > 0 {
		opt = options[0]
	}
	for _, p := range parts {
		if (collectionKind(kind) || kind == GrowingStringTransform || kind == GrowingStringSplit || kind == GrowingStringReplacement) && !g.collectionSummaryCompatible(c, p, kind) {
			continue
		}
		if p.conditional || p.consumerUnsafe {
			continue
		}
		if p.param >= 0 {
			found := false
			for index := range g.sinks[c.key] {
				old := &g.sinks[c.key][index]
				if old.kind == kind && old.param == p.param && old.path == p.path && strings.Join(old.excluded, "\x00") == growExclusionKey(p.excluded) {
					found = true
					old.nonempty = old.nonempty || opt.nonempty
					old.separators = collectionMergeSeparators(old.separators, opt.separators)
					old.needles = collectionMergeSeparators(old.needles, opt.needles)
					old.sets = collectionMergeSeparators(old.sets, opt.sets)
					old.setSkipEmpty = old.setSkipEmpty || opt.setSkipEmpty
					old.via = min(old.via, via)
				}
			}
			if found {
				slices.SortFunc(g.sinks[c.key], compareSink)
			} else {
				excluded := growExclusions(p.excluded)
				g.sinks[c.key] = insertSink(g.sinks[c.key], growthSink{kind: kind, param: p.param, path: p.path, excluded: excluded, via: via, nonempty: opt.nonempty, separators: append([]int(nil), opt.separators...), needles: append([]int(nil), opt.needles...), sets: append([]int(nil), opt.sets...), setSkipEmpty: opt.setSkipEmpty})
			}
		}
		if loop == nil || !publish || p.location != "" || !g.consumerRepeats(loop) || !g.consumerOperationReachable(n, loop) {
			continue
		}
		if _, ok := p.grown[p.path]; !ok || !growRetains(p, p.path) {
			continue
		}
		if p.param >= 0 && p.param < len(c.params) && c.params[p.param].ByRef {
			continue
		}
		if stringGrowthConsumer(kind) {
			if !p.stringOnly || !p.growthNonempty[p.path] {
				continue
			}
		} else if !p.arrayOnly {
			continue
		}
		if !collectionAccept(kind, p, opt) {
			continue
		}
		source := "local state"
		if p.param >= 0 && p.param < len(c.params) && c.params[p.param].Var != nil {
			source = "$" + c.params[p.param].Var.Name
		}
		unknown := []string{"region work is accumulated across retained state sizes; iteration and input-size bounds remain unknown"}
		if kind == GrowingCollectionSetOperation {
			unknown = append(unknown, "native set-operation fast paths and value distribution can reduce visits; implementation overhead remains unknown")
		}
		if kind == GrowingCollectionDeduplication {
			unknown = append(unknown, "native deduplication overhead is implementation dependent and remains unknown")
		}
		if kind == GrowingCollectionSort {
			unknown = append(unknown, "sorting assumes unit-cost comparisons; element coercion and comparison behavior are not bounded")
		}
		fact := ScanFact{Kind: kind, Span: n.Span(), Source: source, Offset: p.path, Via: via, Repeated: true, Unknown: unknown}
		found := false
		for i, old := range g.facts[c.file.Path] {
			if old.Kind == kind && old.Span == fact.Span && old.Offset == fact.Offset {
				found = true
				g.facts[c.file.Path][i] = minFact(old, fact)
			}
		}
		if !found {
			g.facts[c.file.Path] = append(g.facts[c.file.Path], fact)
		}
	}
}

func growExclusions(excluded map[string]bool) []string {
	keys := make([]string, 0, len(excluded))
	for key := range excluded {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func growExclusionKey(excluded map[string]bool) string {
	return strings.Join(growExclusions(excluded), "\x00")
}

func (g *growthModel) orderOnlyNative(c *scanCallable, e syntax.Expr) bool {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return false
	}
	args := scanArgs(call.Args)
	if len(args) < 1 || len(args) > 2 {
		return false
	}
	known := false
	for _, name := range []string{"sort", "rsort", "asort", "arsort", "ksort", "krsort"} {
		known = known || g.scan.builtin(c, call, name)
	}
	if !known {
		return false
	}
	if len(args) == 1 {
		return true
	}
	if literal, ok := syntax.UnwrapParens(args[1]).(*syntax.Literal); ok && literal.LitKind == syntax.LitInt {
		value, err := strconv.ParseInt(strings.ReplaceAll(literal.Raw, "_", ""), 0, 64)
		return err == nil && (value == 0 || value == 1)
	}
	if constant, ok := syntax.UnwrapParens(args[1]).(*syntax.ConstFetch); ok && constant.Name != nil {
		name, fallback := c.resolver.Const(constant.Name.Value, constant.Span().Start)
		if g.scan.ix.Constant(name, g.scan.php) == nil && fallback != "" {
			name = fallback
		}
		name = strings.TrimPrefix(name, "\\")
		return name == "SORT_REGULAR" || name == "SORT_NUMERIC"
	}
	return false
}

func (g *growthModel) checkCollectionSort(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) {
	e, ok := n.(syntax.Expr)
	if !ok || !g.orderOnlyNative(c, e) {
		return
	}
	args := scanCallArgs(e)
	parts := g.value(c, args[0], s)
	g.processConsumer(c, n, parts, loop, publish, GrowingCollectionSort, "native sort")
	// Order-changing natives preserve cardinality, but reindexed keys cannot
	// certify a formerly named descendant's identity after the call.
	root, path, ok := growPath(args[0])
	if !ok {
		return
	}
	for i := range s[root] {
		p := &s[root][i]
		if !p.arrayOnly {
			clear(p.grown)
			continue
		}
		for key := range p.grown {
			if key != p.path+path {
				delete(p.grown, key)
			}
		}
	}
}

func (g *growthModel) orderOnlyWrapper(c *scanCallable, param int) bool {
	if c.body == nil || len(c.body.Stmts) != 1 || param >= len(c.params) || c.params[param].Var == nil {
		return false
	}
	var expression syntax.Expr
	switch st := c.body.Stmts[0].(type) {
	case *syntax.ExprStmt:
		expression = st.Expr
	case *syntax.Return:
		expression = st.Expr
	}
	if !g.orderOnlyNative(c, expression) {
		return false
	}
	args := scanCallArgs(expression)
	return scanRoot(args[0]) == "$"+c.params[param].Var.Name
}

func consumerRepeats(loop syntax.Node) bool {
	var body syntax.Stmt
	switch l := loop.(type) {
	case *syntax.For:
		body = l.Body
		if len(l.Cond) == 1 {
			if b, ok := l.Cond[0].(*syntax.Binary); ok && b.Op.Kind == syntax.TLess {
				if lit, ok := b.Right.(*syntax.Literal); ok && lit.LitKind == syntax.LitInt && (lit.Raw == "0" || lit.Raw == "1") {
					return false
				}
			}
		}
	case *syntax.Foreach:
		body = l.Body
		if literal, ok := l.Expr.(*syntax.Array); ok && len(literal.Items) < 2 {
			return false
		}
	case *syntax.While:
		body = l.Body
		if truth, known := growBool(l.Cond); known && !truth {
			return false
		}
	case *syntax.DoWhile:
		body = l.Body
		if truth, known := growBool(l.Cond); known && !truth {
			return false
		}
	default:
		return false
	}
	return !consumerTerminal(body)
}

func consumerTerminal(body syntax.Stmt) bool {
	if body == nil {
		return false
	}
	switch s := body.(type) {
	case *syntax.Break, *syntax.Return, *syntax.Goto:
		return true
	case *syntax.ExprStmt:
		_, throw := s.Expr.(*syntax.Throw)
		return throw
	case *syntax.Block:
		for _, st := range s.Stmts {
			if _, next := st.(*syntax.Continue); next {
				return false
			}
			if consumerTerminal(st) {
				return true
			}
		}
	case *syntax.Try:
		// Transfers through catch/finally do not establish a normal backedge.
		// Conservatively reject repetition when either region is terminal.
		return consumerTerminal(s.Body) || s.Finally != nil && consumerTerminal(s.Finally.Body)
	case *syntax.Else:
		return consumerTerminal(s.Body)
	case *syntax.If:
		if truth, known := growBool(s.Cond); known && truth {
			return consumerTerminal(s.Body)
		}
		knownFalse := false
		if truth, known := growBool(s.Cond); known && !truth {
			knownFalse = true
		}
		all := true
		if !knownFalse {
			all = consumerTerminal(s.Body)
		}
		for _, branch := range s.ElseIfs {
			truth, known := growBool(branch.Cond)
			if known && !truth {
				continue
			}
			all = all && consumerTerminal(branch.Body)
			if known && truth {
				return all
			}
		}
		return all && s.Else != nil && consumerTerminal(s.Else)

	}
	return false
}

func (g *growthModel) consumerLoopState(c *scanCallable, loop syntax.Node, s growthState) growthState {
	unsafe := map[string]bool{}
	propertiesInvalidated := false
	syntax.Inspect(loop, func(n syntax.Node) bool {
		g.budget--
		if g.budget < 0 {
			return false
		}
		if growUnreachable(n, loop) {
			return false
		}
		switch x := n.(type) {
		case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
			return false
		case *syntax.Closure:
			for _, capture := range x.Uses {
				if capture.ByRef && capture.Var != nil {
					unsafe["$"+capture.Var.Name] = true
				}
			}
			return false
		case *syntax.Assign:
			if x.ByRef {
				for root := range s {
					unsafe[root] = true
				}
			} else if _, _, append := g.appendAt(c, x); !append {
				root, path, ok := growPath(x.Var)
				if ok && path != "" {
					for _, part := range s[root] {
						for growth := range part.grown {
							if growBelow(growth, part.path+path) {
								unsafe[root] = true
							}
						}
					}
				}
			}
		case *syntax.Unset:
			for _, value := range x.Vars {
				root := growBase(value)
				if root != "" {
					unsafe[root] = true
				}
			}
		case *syntax.Global, *syntax.Eval, *syntax.Include:
			for root := range s {
				unsafe[root] = true
			}
		}
		e, ok := n.(syntax.Expr)
		if !ok {
			return true
		}
		args := scanCallArgs(e)
		if args == nil {
			return true
		}
		safe := g.orderOnlyNative(c, e) || g.readOnlyConsumer(c, e, s) || g.collectionReadOnly(c, e, s) || g.searchTransformReadOnly(c, e, s) || g.splitFilterReadOnly(c, e, s) || g.replacementSetReadOnly(c, e, s)
		if call, ok := e.(*syntax.FuncCall); ok {
			for _, name := range []string{"count", "strlen"} {
				safe = safe || g.scan.builtin(c, call, name)
			}
		}
		if safe {
			return true
		}
		// Opaque calls can mutate receiver properties without receiving them as
		// arguments. Local native values have no equivalent implicit channel.
		if !propertiesInvalidated {
			for root := range s {
				if strings.HasPrefix(root, "$this->") {
					unsafe[root] = true
				}
			}
			propertiesInvalidated = true
		}
		target := g.target(c, e)
		for i, arg := range args {
			root := growBase(arg)
			if root == "" {
				continue
			}
			if target != nil && i < len(target.params) && !target.params[i].ByRef {
				continue
			}
			known := false
			if target != nil {
				known = g.orderOnlyWrapper(target, i)
				for _, append := range g.appends[target.key] {
					known = known || append.param == i
				}
			}
			if !known {
				unsafe[root] = true
			}
		}
		return true
	})
	for root := range unsafe {
		for i := range s[root] {
			s[root][i].consumerUnsafe = true
		}
	}
	if g.budget < 0 {
		return growthState{}
	}
	return s
}

func (g *growthModel) consumerRepeats(loop syntax.Node) bool {
	if g.repeats == nil {
		g.repeats = map[syntax.Node]bool{}
	}
	if result, ok := g.repeats[loop]; ok {
		return result
	}
	syntax.Inspect(loop, func(n syntax.Node) bool { g.budget--; return g.budget >= 0 })
	result := g.budget >= 0 && consumerRepeats(loop)
	g.repeats[loop] = result
	return result
}

func (g *growthModel) consumerOperationReachable(n, loop syntax.Node) bool {
	if g.unreachable == nil {
		g.unreachable = map[*syntax.Block]uint32{}
	}
	for parent := n.Parent(); parent != nil && parent != loop; parent = parent.Parent() {
		g.budget--
		if g.budget < 0 {
			return false
		}
		if binary, ok := parent.(*syntax.Binary); ok && growthContains(binary.Right, n.Span()) {
			if truth, known := growBool(binary.Left); known {
				if (binary.Op.Kind == syntax.TBooleanAnd || binary.Op.Kind == syntax.TAnd) && !truth || (binary.Op.Kind == syntax.TBooleanOr || binary.Op.Kind == syntax.TOr) && truth {
					return false
				}
			}
		}
		if ternary, ok := parent.(*syntax.Ternary); ok {
			if truth, known := growBool(ternary.Cond); known {
				if growthContains(ternary.Then, n.Span()) && !truth || growthContains(ternary.Else, n.Span()) && truth {
					return false
				}
			}
		}

		if branch, ok := parent.(*syntax.If); ok {
			if truth, known := growBool(branch.Cond); known && !growthContains(branch.Cond, n.Span()) {
				inside := branch.Body != nil && growthContains(branch.Body, n.Span())
				if inside && !truth || !inside && truth {
					return false
				}
			}
		}

		if branch, ok := parent.(*syntax.If); ok && !growthContains(branch.Cond, n.Span()) && (branch.Body == nil || !growthContains(branch.Body, n.Span())) {
			for _, alternative := range branch.ElseIfs {
				g.budget--
				if g.budget < 0 {
					return false
				}
				if growthContains(alternative.Cond, n.Span()) || alternative.Body != nil && growthContains(alternative.Body, n.Span()) {
					break
				}
				if truth, known := growBool(alternative.Cond); known && truth {
					return false
				}
			}
		}
		if branch, ok := parent.(*syntax.ElseIf); ok && branch.Body != nil && growthContains(branch.Body, n.Span()) {
			if truth, known := growBool(branch.Cond); known && !truth {
				return false
			}
		}

		if block, ok := parent.(*syntax.Block); ok {
			end, known := g.unreachable[block]
			if !known {
				for _, st := range block.Stmts {
					g.budget--
					if g.budget < 0 {
						return false
					}
					_, next := st.(*syntax.Continue)
					if next || consumerTerminal(st) {
						end = st.Span().End
						break
					}
				}
				g.unreachable[block] = end
			}
			if end > 0 && end <= n.Span().Start {
				return false
			}
		}
	}
	return true
}
