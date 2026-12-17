package complexity

import (
	"maps"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// GrowingStateSerialization identifies retained loop-carried serialization work.
const GrowingStateSerialization ScanKind = "GrowingStateSerialization"

type growthPart struct {
	conditional       bool
	consumerUnsafe    bool
	consumerContainer bool
	elements          map[string]growthElements
	stringOnly        bool
	arrayOnly         bool
	emptyArray        bool
	growthNonempty    map[string]bool
	location          string
	param             int
	path              string
	excluded          map[string]bool
	grown             map[string]syntax.Span
}
type (
	growthState map[string][]growthPart
	growthSink  struct {
		kind         ScanKind
		nonempty     bool
		separators   []int
		needles      []int
		sets         []int
		setSkipEmpty bool
		stringOnly   bool
		location     string
		conditional  bool
		param        int
		path         string
		excluded     []string
		via          string
	}
)

type growthAppend struct {
	site     *syntax.Assign
	nonempty bool
	param    int
	path     string
}
type growthModel struct {
	setBindings            map[setBindingKey]bool
	scalarProofs           map[scalarProofKey]bool
	collectionBodies       map[*scanCallable]*collectionBody
	collectionRelevantMemo map[*scanCallable]bool
	repeats                map[syntax.Node]bool
	unreachable            map[*syntax.Block]uint32
	scan                   *scanModel
	sinks                  map[string][]growthSink
	returns                map[string][]growthSink
	appends                map[string][]growthAppend
	facts                  map[string][]ScanFact
	budget                 int
}

func growPath(e syntax.Expr) (string, string, bool) {
	if root := scanRoot(e); root != "" {
		return root, "", true
	}
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly {
		return "", "", false
	}
	root, path, ok := growPath(dim.Var)
	if !ok {
		return "", "", false
	}
	if dim.Dim == nil {
		return root, path, true
	}
	literal, ok := syntax.UnwrapParens(dim.Dim).(*syntax.Literal)
	if !ok {
		return "", "", false
	}
	if literal.LitKind != syntax.LitString && literal.LitKind != syntax.LitInt {
		return "", "", false
	}
	key := literal.Raw
	if literal.LitKind == syntax.LitString {
		var decoded bool
		key, decoded = syntax.LiteralStringValue(literal)
		if !decoded {
			return "", "", false
		}
	} else {
		number, err := strconv.ParseInt(strings.ReplaceAll(key, "_", ""), 0, 64)
		if err != nil {
			return "", "", false
		}
		key = strconv.FormatInt(number, 10)
	}
	return root, path + "/" + strconv.Itoa(len(key)) + ":" + key, true
}

func growBelow(path, parent string) bool {
	return path == parent || strings.HasPrefix(path, parent+"/")
}

// growCopy copies parts with maps of their own. An empty map stays nil
// (most are): the setters below create one on first write.
func growCopy(parts []growthPart) []growthPart {
	out := make([]growthPart, len(parts))
	for i, p := range parts {
		out[i] = p
		out[i].elements = growMap(p.elements)
		out[i].excluded = growMap(p.excluded)
		out[i].grown = growMap(p.grown)
		out[i].growthNonempty = growMap(p.growthNonempty)
	}
	return out
}

func growMap[V any](m map[string]V) map[string]V {
	if len(m) == 0 {
		return nil
	}
	return maps.Clone(m)
}

func (p *growthPart) setElement(key string, proof growthElements) {
	if p.elements == nil {
		p.elements = map[string]growthElements{}
	}
	p.elements[key] = proof
}

func (p *growthPart) exclude(key string) {
	if p.excluded == nil {
		p.excluded = map[string]bool{}
	}
	p.excluded[key] = true
}

func (p *growthPart) grow(key string, at syntax.Span, nonempty bool) {
	if p.grown == nil {
		p.grown = map[string]syntax.Span{}
	}
	if p.growthNonempty == nil {
		p.growthNonempty = map[string]bool{}
	}
	p.grown[key] = at
	p.growthNonempty[key] = nonempty
}

func growClone(s growthState) growthState {
	out := growthState{}
	for k, v := range s {
		out[k] = growCopy(v)
	}
	return out
}

func growRetains(p growthPart, path string) bool {
	for excluded := range p.excluded {
		if growBelow(path, excluded) {
			return false
		}
	}
	return true
}

func (g *growthModel) value(c *scanCallable, e syntax.Expr, s growthState) []growthPart {
	if e == nil {
		return nil
	}
	g.budget--
	if g.budget < 0 {
		return nil
	}
	e = syntax.UnwrapParens(e)
	if root, path, ok := growPath(e); ok {
		out := []growthPart{}
		for _, p := range growCopy(s[root]) {
			if growBelow(p.location, path) {
				p.location = strings.TrimPrefix(p.location, path)
			} else if growBelow(path, p.location) {
				suffix := strings.TrimPrefix(path, p.location)
				if suffix != "" {
					p.arrayOnly = p.emptyArray
					p.stringOnly = false
					p.emptyArray = false
				}
				p.path += suffix
				p.location = ""
			} else {
				continue
			}
			for key := range p.grown {
				if !growBelow(key, p.path) {
					delete(p.grown, key)
				}
			}
			out = append(out, p)
		}
		return out
	}
	switch x := e.(type) {
	case *syntax.Literal:
		if x.LitKind == syntax.LitString {
			return []growthPart{{param: -1, stringOnly: true}}
		}
	case *syntax.Array:
		relevant := g.collectionRelevant(c)
		proof := growthElements{}
		if relevant {
			proof = g.collectionLiteralElements(c, x)
		}
		out := []growthPart{}
		for _, item := range x.Items {
			if item == nil || item.ByRef || item.Unpack {
				return nil
			}
			parts := g.value(c, item.Value, s)
			if item.Key != nil {
				if _, path, ok := growPath(&syntax.ArrayDimFetch{Var: &syntax.Variable{Name: "container"}, Dim: item.Key}); ok {
					for i := range parts {
						parts[i].location = path + parts[i].location
					}
				} else {
					return nil
				}
			} else {
				for i := range parts {
					parts[i].location = "/?element" + parts[i].location
				}
			}
			out = append(out, parts...)
		}
		if relevant {
			if len(out) == 0 {
				out = []growthPart{collectionInitialPart(proof, false)}
			} else {
				out = append(out, collectionInitialPart(proof, true))
			}
		} else if len(out) == 0 {
			out = []growthPart{{param: -1, arrayOnly: true, emptyArray: len(x.Items) == 0}}
		}
		return out
	case *syntax.Binary:
		if x.Op.Kind == syntax.TDot {
			parts := append(g.value(c, x.Left, s), g.value(c, x.Right, s)...)
			out := parts[:0]
			for _, part := range parts {
				if part.stringOnly {
					out = append(out, part)
				}
			}
			return out
		}
	}
	if target := g.target(c, e); target != nil {
		args := scanCallArgs(e)
		out := []growthPart{}
		for _, ret := range g.returns[target.key] {
			if ret.param >= len(args) {
				continue
			}
			parts := g.value(c, args[ret.param], s)
			for i := range parts {
				base := parts[i].path
				parts[i].path += ret.path
				parts[i].location = ret.location + parts[i].location
				parts[i].conditional = parts[i].conditional || ret.conditional || g.conditional(c, e)
				if g.conditional(c, e) {
					parts[i].exclude("?dispatch")
				}
				for _, p := range ret.excluded {
					parts[i].exclude(base + p)
				}
			}
			out = append(out, parts...)
		}
		return out
	}
	return nil
}

func (g *growthModel) remember(c *scanCallable, p growthPart, via string) {
	if p.param < 0 {
		return
	}
	excluded := make([]string, 0, len(p.excluded))
	for key := range p.excluded {
		excluded = append(excluded, key)
	}
	sort.Strings(excluded)
	for i, old := range g.sinks[c.key] {
		if old.kind == "" && old.param == p.param && old.path == p.path && old.conditional == p.conditional && old.stringOnly == p.stringOnly && strings.Join(old.excluded, "\x00") == strings.Join(excluded, "\x00") {
			if via < old.via {
				g.sinks[c.key] = slices.Delete(g.sinks[c.key], i, i+1)
				break
			}
			return
		}
	}
	g.sinks[c.key] = insertSink(g.sinks[c.key], growthSink{param: p.param, path: p.path, excluded: excluded, via: via, stringOnly: p.stringOnly, conditional: p.conditional})
}

func (g *growthModel) process(c *scanCallable, n syntax.Node, parts []growthPart, loop syntax.Node, publish bool, via string) {
	for _, p := range parts {
		if p.consumerContainer {
			continue
		}
		g.remember(c, p, via)
		if loop == nil || !publish {
			continue
		}
		paths := []string{}
		for path := range p.grown {
			if growBelow(path, p.path) && growRetains(p, path) {
				paths = append(paths, path)
			}
		}
		sort.Strings(paths)
		if len(paths) == 0 {
			continue
		}
		root := "local state"
		if p.param >= 0 && p.param < len(c.params) && c.params[p.param].Var != nil {
			root = "$" + c.params[p.param].Var.Name
		}
		fact := ScanFact{Kind: GrowingStateSerialization, Span: n.Span(), Source: root, Offset: paths[0], Via: via, Repeated: true, Conditional: p.conditional, Unknown: []string{"work follows the sum of retained state sizes; payload sizes and iteration count are not proven"}}
		// The conditions are map keys: collect them first so the reasons
		// come in one order, once each, in full and incremental builds alike.
		var dispatch, configured, references bool
		for condition := range p.excluded {
			dispatch = dispatch || strings.Contains(condition, "?dispatch")
			configured = configured || strings.Contains(condition, "?configured-exclusion")
			references = references || strings.Contains(condition, "?reference-effects")
		}
		if dispatch {
			fact.Unknown = append(fact.Unknown, "overridable helper dispatch is not proven")
		}
		if configured {
			fact.Unknown = append(fact.Unknown, "configured exclusions may remove the growth path")
		}
		if references {
			fact.Unknown = append(fact.Unknown, "a prior reference-capable call leaves initial contents or escaped aliases unknown")
		}
		found := false
		for i, old := range g.facts[c.file.Path] {
			if old.Span == fact.Span && old.Kind == fact.Kind && old.Offset == fact.Offset {
				found = true
				g.facts[c.file.Path][i] = minFact(old, fact)
			}
		}
		if !found {
			g.facts[c.file.Path] = append(g.facts[c.file.Path], fact)
		}
	}
}

func (g *growthModel) appendAt(c *scanCallable, a *syntax.Assign) (string, string, bool) {
	root, path, ok := growPath(a.Var)
	if !ok || a.ByRef {
		return "", "", false
	}
	appended := false
	if dim, ok := a.Var.(*syntax.ArrayDimFetch); ok && dim.Dim == nil && a.Op.Kind == syntax.TEqual {
		appended = true
	}
	if a.Op.Kind == syntax.TConcatEqual {
		appended = true
	}
	if !appended {
		return "", "", false
	}
	for i, p := range c.params {
		if p.ByRef && p.Var != nil && root == "$"+p.Var.Name {
			entry := growthAppend{param: i, path: path, nonempty: g.consumerNonempty(c, a), site: a}
			found := false
			for _, old := range g.appends[c.key] {
				found = found || old == entry
			}
			if !found {
				i, _ := slices.BinarySearchFunc(g.appends[c.key], entry, compareAppend)
				g.appends[c.key] = slices.Insert(g.appends[c.key], i, entry)
			}
		}
	}
	return root, path, true
}

func (g *growthModel) mutations(c *scanCallable, loop syntax.Node, s growthState) growthState {
	out := growClone(s)
	invalid := map[string]bool{}
	grown := map[string]map[string]syntax.Span{}
	nonempty := map[string]map[string]bool{}
	syntax.Inspect(loop, func(n syntax.Node) bool {
		g.budget--
		if g.budget < 0 {
			return false
		}
		if growUnreachable(n, loop) {
			return false
		}
		switch x := n.(type) {
		case *syntax.Closure, *syntax.ArrowFunction, *syntax.Function, *syntax.Method:
			return false
		case *syntax.Foreach:
			if x.ByRef {
				for key := range out {
					invalid[key] = true
				}
			}
		case *syntax.Assign:
			root, path, append := g.appendAt(c, x)
			if append {
				if grown[root] == nil {
					grown[root] = map[string]syntax.Span{}
				}
				grown[root][path] = x.Span()
				if nonempty[root] == nil {
					nonempty[root] = map[string]bool{}
				}
				nonempty[root][path] = g.consumerNonempty(c, x)
			} else if root, _, ok := growPath(x.Var); ok {
				if scanRoot(x.Var) != "" || x.ByRef {
					invalid[root] = true
				}
			} else if root := growBase(x.Var); root != "" {
				invalid[root] = true
			} else {
				for key := range out {
					invalid[key] = true
				}
			}
		}
		if e, ok := n.(syntax.Expr); ok {
			if target := g.target(c, e); target != nil {
				args := scanCallArgs(e)
				for _, a := range g.appends[target.key] {
					if a.param < len(args) {
						root, path, ok := growPath(args[a.param])
						if ok {
							if grown[root] == nil {
								grown[root] = map[string]syntax.Span{}
							}
							grown[root][path+a.path] = n.Span()
							if nonempty[root] == nil {
								nonempty[root] = map[string]bool{}
							}
							nonempty[root][path+a.path] = a.nonempty
						}
					}
				}
			}
		}
		return true
	})
	if g.budget < 0 {
		return growthState{}
	}
	for root, paths := range grown {
		if invalid[root] {
			for i := range out[root] {
				out[root][i].conditional = true
			}
			continue
		}
		parts := out[root]
		for i := range parts {
			for path, span := range paths {
				if growBelow(path, parts[i].location) {
					key := parts[i].path + strings.TrimPrefix(path, parts[i].location)
					parts[i].grow(key, span, nonempty[root][path])
				}
			}
		}
		out[root] = parts
	}
	return g.consumerLoopState(c, loop, g.collectionGrowth(c, loop, out))
}

func (g *growthModel) walk(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) growthState {
	if n == nil {
		return s
	}
	g.budget--
	if g.budget < 0 {
		return growthState{}
	}
	switch x := n.(type) {
	case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
		return s
	case *syntax.Closure:
		for _, capture := range x.Uses {
			if capture.ByRef && capture.Var != nil {
				root := "$" + capture.Var.Name
				for i := range s[root] {
					s[root][i].conditional = true
					s[root][i].exclude("?reference-effects")
				}
			}
		}
		return s
	case *syntax.Block:
		for _, st := range x.Stmts {
			s = g.walk(c, st, s, loop, publish)
		}
		return s
	case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
		var body syntax.Stmt
		switch l := x.(type) {
		case *syntax.For:
			body = l.Body
		case *syntax.Foreach:
			body = l.Body
		case *syntax.While:
			body = l.Body
		case *syntax.DoWhile:
			body = l.Body
		}
		inner := g.mutations(c, n, s)
		after := g.walk(c, body, inner, n, publish)
		for root, parts := range s {
			mergeLoopDomains(parts, after[root])
			changed := false
			for _, part := range after[root] {
				if part.conditional || len(part.excluded) > 0 {
					changed = true
				}
			}
			if len(after[root]) < len(parts) {
				changed = true
			}
			if changed {
				for i := range parts {
					parts[i].conditional = true
					parts[i].exclude("?configured-exclusion")
				}
				s[root] = parts
			}
		}
		return s
	case *syntax.If:
		if truth, known := growBool(x.Cond); known {
			if truth {
				return g.walk(c, x.Body, s, loop, publish)
			}
			if x.Else != nil {
				return g.walk(c, x.Else, s, loop, publish)
			}
			return s
		}
		g.walk(c, x.Cond, s, loop, publish)
		g.walk(c, x.Body, growClone(s), loop, publish)
		for _, branch := range x.ElseIfs {
			g.walk(c, branch.Body, growClone(s), loop, publish)
		}
		if x.Else != nil {
			g.walk(c, x.Else, growClone(s), loop, publish)
		}
		return s
	case *syntax.Assign:
		parts := g.value(c, x.Value, s)
		s = g.walk(c, x.Value, s, loop, publish)
		root, path, ok := growPath(x.Var)
		if x.ByRef {
			return growthState{}
		}
		if !ok {
			if root := growBase(x.Var); root != "" {
				delete(s, root)
				return s
			}
			return growthState{}
		}
		if scanRoot(x.Var) != "" && x.Op.Kind == syntax.TEqual {
			s[root] = parts
			return s
		}
		if _, _, append := g.appendAt(c, x); append {
			g.collectionAppended(x, s)
			return s
		}
		for i := range s[root] {
			for p := range s[root][i].grown {
				if growBelow(p, s[root][i].path+path) {
					delete(s[root][i].grown, p)
				}
			}
		}
		return s
	case *syntax.Return:
		for _, p := range g.value(c, x.Expr, s) {
			if p.param < 0 {
				continue
			}

			sink := growthSink{param: p.param, path: p.path, location: p.location, conditional: p.conditional}
			for key := range p.excluded {
				sink.excluded = append(sink.excluded, key)
			}
			sort.Strings(sink.excluded)
			found := false
			for _, old := range g.returns[c.key] {
				if old.param == sink.param && old.path == sink.path && old.conditional == sink.conditional && old.location == sink.location && strings.Join(old.excluded, ";") == strings.Join(sink.excluded, ";") {
					found = true
				}
			}
			if !found {
				g.returns[c.key] = insertSink(g.returns[c.key], sink)
			}
		}
	case *syntax.Unset:
		g.collectionUnset(x, s)
		for _, e := range x.Vars {
			root, path, ok := growPath(e)
			if !ok {
				if dim, ok := e.(*syntax.ArrayDimFetch); ok {
					if root := scanRoot(dim.Var); root != "" {
						for i := range s[root] {
							s[root][i].conditional = true
							s[root][i].exclude("?configured-exclusion")
						}
						continue
					}
				}
				return growthState{}
			}
			if path == "" {
				delete(s, root)
				continue
			}
			parts := s[root][:0]
			for _, part := range s[root] {
				if growBelow(part.location, path) {
					continue
				}
				if growBelow(path, part.location) {
					part.exclude(part.path + strings.TrimPrefix(path, part.location))
				}
				parts = append(parts, part)
			}
			s[root] = parts
		}
		return s
	case *syntax.Global, *syntax.Eval, *syntax.Include:
		return growthState{}
	}
	g.checkCollectionSort(c, n, s, loop, publish)
	g.checkStringProjection(c, n, s, loop, publish)
	g.checkCollectionConsumers(c, n, s, loop, publish)
	g.checkSearchTransform(c, n, s, loop, publish)
	g.checkSplitFilter(c, n, s, loop, publish)
	g.checkReplacementSet(c, n, s, loop, publish)
	if e, ok := n.(syntax.Expr); ok {
		args := scanCallArgs(e)
		if call, ok := e.(*syntax.FuncCall); ok {
			index := -1
			for _, native := range []string{"serialize", "json_encode", "md5", "sha1"} {
				if g.scan.builtin(c, call, native) {
					index = 0
				}
			}
			if g.scan.builtin(c, call, "hash") {
				index = 1
			}
			if index >= 0 && index < len(args) {
				parts := g.value(c, args[index], s)
				if g.scan.builtin(c, call, "hash") || g.scan.builtin(c, call, "md5") || g.scan.builtin(c, call, "sha1") {
					filtered := parts[:0]
					for _, part := range parts {
						if part.stringOnly {
							filtered = append(filtered, part)
						}
					}
					parts = filtered
				}
				g.process(c, n, parts, loop, publish, "native serialization/hash")
			}
		}
		if target := g.target(c, e); target != nil {
			for _, sink := range g.sinks[target.key] {
				if sink.param >= len(args) {
					continue
				}
				parts := g.value(c, args[sink.param], s)
				if sink.stringOnly {
					filtered := parts[:0]
					for _, part := range parts {
						if part.stringOnly {
							filtered = append(filtered, part)
						}
					}
					parts = filtered
				}
				for i := range parts {
					parts[i].conditional = parts[i].conditional || sink.conditional || g.conditional(c, e)
					if g.conditional(c, e) {
						parts[i].exclude("?dispatch")
					}
					base := parts[i].path
					parts[i].path += sink.path
					for _, path := range sink.excluded {
						parts[i].exclude(base + path)
					}
				}
				if sink.kind != "" {
					if options, ok := g.collectionForwardOptions(c, target, e, s, loop, sink, args); ok {
						g.processConsumer(c, n, parts, loop, publish, sink.kind, target.key, options)
					}
				} else {
					g.process(c, n, parts, loop, publish, target.key)
				}
			}
		}
	}
	syntax.Children(n, func(child syntax.Node) { s = g.walk(c, child, s, loop, publish) })
	if e, ok := n.(syntax.Expr); ok {
		args := scanCallArgs(e)
		target := g.target(c, e)
		native := false
		if call, ok := e.(*syntax.FuncCall); ok {
			for _, name := range []string{"serialize", "json_encode", "hash", "md5", "sha1", "count", "strlen"} {
				native = native || g.scan.builtin(c, call, name)
			}
		}
		native = native || g.orderOnlyNative(c, e) || g.readOnlyConsumer(c, e, s) || g.collectionReadOnly(c, e, s) || g.searchTransformReadOnly(c, e, s) || g.splitFilterReadOnly(c, e, s) || g.replacementSetReadOnly(c, e, s)
		if !native {
			for i, arg := range args {
				if target != nil && i < len(target.params) && !target.params[i].ByRef {
					continue
				}
				knownAppend := target != nil && g.orderOnlyWrapper(target, i)
				if target != nil {
					for _, a := range g.appends[target.key] {
						knownAppend = knownAppend || a.param == i
					}
				}
				if !knownAppend {
					if target != nil && g.safeReferenceMutation(target, i) {
						if root, _, ok := growPath(arg); ok {
							for j := range s[root] {
								s[root][j].conditional = true
								s[root][j].exclude("?configured-exclusion")
							}
						}
						continue
					}
					if root, _, ok := growPath(arg); ok {
						if loop == nil && len(s[root]) > 0 {
							parts := growCopy(s[root])
							for j := range parts {
								clear(parts[j].grown)
								parts[j].conditional = true
								parts[j].exclude("?reference-effects")
							}
							s[root] = parts
						} else {
							delete(s, root)
						}
					}
				}
			}
		}
	}
	return s
}

func growthFacts(m *scanModel) map[string][]ScanFact {
	keys := make([]string, 0, len(m.calls))
	for key := range m.calls {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return growthRun(m, nil, keys).facts
}

// growthResult is the outcome of the growth passes: facts per file, the
// summaries they ended with, the callables that ran out of budget in some
// pass, and whether the passes reached a fixed point.
type growthResult struct {
	facts          map[string][]ScanFact
	sinks, returns map[string][]growthSink
	appends        map[string][]growthAppend
	overflowed     map[string]bool
	settled        bool
}

// growthMaxPasses bounds the summary passes; a fixed point is reached well
// before on real code.
const growthMaxPasses = 64

// growthRun repeats the growth summary passes over keys until one changes
// nothing, then publishes facts in a last pass. With an incremental plan it
// walks only the callables an edit can affect, seeded with the summaries of
// the others.
func growthRun(m *scanModel, plan *scanPlan, keys []string) growthResult {
	g := growthModel{scan: m, sinks: map[string][]growthSink{}, returns: map[string][]growthSink{}, appends: map[string][]growthAppend{}, facts: map[string][]ScanFact{}}
	plan.seedGrowth(&g)
	out := growthResult{overflowed: map[string]bool{}}
	for pass := 0; ; pass++ {
		publish := out.settled || pass == growthMaxPasses-1
		passKeys := plan.walk(keys)
		if publish {
			passKeys = plan.publish(keys)
		}
		var before growthSummaries
		if !publish {
			before = g.summaries()
		}
		for _, key := range passKeys {
			if len(m.calls[key]) != 1 {
				continue
			}
			c := m.calls[key][0]
			if c.body == nil {
				continue
			}
			s := growthState{}
			for i, p := range c.params {
				if p.Var == nil {
					continue
				}
				isString := false
				isArray := false
				if typ, ok := p.Type.(*syntax.Name); ok && strings.EqualFold(typ.Value, "string") {
					isString = true
				}
				if typ, ok := p.Type.(*syntax.Name); ok && strings.EqualFold(typ.Value, "array") {
					isArray = true
				}
				s["$"+p.Var.Name] = []growthPart{{param: i, stringOnly: isString, arrayOnly: isArray}}
			}
			g.budget = 8192
			// A walk out of budget publishes nothing: facts it merged into
			// earlier ones are restored too.
			var facts []ScanFact
			if publish {
				facts = slices.Clone(g.facts[c.file.Path])
			}
			g.walk(c, c.body, s, nil, publish)
			g.pruneAppends(c)
			if g.budget < 0 {
				if publish {
					g.facts[c.file.Path] = facts
				}
				delete(g.sinks, c.key)
				delete(g.returns, c.key)
				out.overflowed[c.key] = true
			}
		}
		if publish {
			break
		}
		out.settled = reflect.DeepEqual(before, g.summaries())
	}
	plan.restoreGrowth(m, out)
	// Every overflow gives the same reason: one per file.
	paths := map[string]bool{}
	for key := range out.overflowed {
		paths[m.calls[key][0].file.Path] = true
	}
	for path := range paths {
		m.unknown[path] = append(m.unknown[path], growthBudget)
	}
	plan.restoreGrowthFacts(&g)
	out.facts, out.sinks, out.returns, out.appends = g.facts, g.sinks, g.returns, g.appends
	return out
}

// growthSummaries is a deep copy of the growth summaries, compared between
// passes to find the fixed point.
type growthSummaries struct {
	sinks, returns map[string][]growthSink
	appends        map[string][]growthAppend
}

func (g *growthModel) summaries() growthSummaries {
	copySinks := func(in map[string][]growthSink) map[string][]growthSink {
		out := make(map[string][]growthSink, len(in))
		for key, sinks := range in {
			out[key] = cloneSinks(sinks)
		}
		return out
	}
	appends := make(map[string][]growthAppend, len(g.appends))
	for key, list := range g.appends {
		appends[key] = slices.Clone(list)
	}
	return growthSummaries{copySinks(g.sinks), copySinks(g.returns), appends}
}

// cloneSinks copies sinks with their slices: merges update entries in place.
func cloneSinks(in []growthSink) []growthSink {
	out := make([]growthSink, len(in))
	for i, sink := range in {
		sink.separators = slices.Clone(sink.separators)
		sink.needles = slices.Clone(sink.needles)
		sink.sets = slices.Clone(sink.sets)
		sink.excluded = slices.Clone(sink.excluded)
		out[i] = sink
	}
	return out
}

// growthBudget is the unknown reason of a growth walk out of budget.
const growthBudget = "growing-state analysis budget"

func (g *growthModel) pruneAppends(c *scanCallable) {
	if len(g.appends[c.key]) == 0 {
		return
	}
	blocked := map[int]bool{}
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		g.budget--
		if g.budget < 0 {
			return false
		}
		switch x := n.(type) {
		case *syntax.Closure, *syntax.ArrowFunction, *syntax.Function, *syntax.Method:
			return false
		case *syntax.Assign:
			if root := scanRoot(x.Var); root != "" {
				for i, p := range c.params {
					if p.Var != nil && root == "$"+p.Var.Name && x.Op.Kind != syntax.TConcatEqual {
						blocked[i] = true
					}
				}
			}
		case *syntax.Unset:
			for _, v := range x.Vars {
				root, path, ok := growPath(v)
				if !ok {
					for i := range c.params {
						blocked[i] = true
					}
					continue
				}
				for _, a := range g.appends[c.key] {
					if a.param < len(c.params) && c.params[a.param].Var != nil && root == "$"+c.params[a.param].Var.Name && growBelow(a.path, path) {
						blocked[a.param] = true
					}
				}
			}
		}
		return true
	})
	if g.budget < 0 {
		delete(g.appends, c.key)
		return
	}
	kept := g.appends[c.key][:0]
	for _, a := range g.appends[c.key] {
		if !blocked[a.param] {
			kept = append(kept, a)
		}
	}
	g.appends[c.key] = kept
}

func (g *growthModel) target(c *scanCallable, e syntax.Expr) *scanCallable {
	if target := g.scan.target(c, e); target != nil {
		return target
	}
	owner, method := "", ""
	switch x := e.(type) {
	case *syntax.MethodCall:
		if v, ok := x.Var.(*syntax.Variable); ok && v.Name == "this" && v.NameExpr == nil {
			owner = c.class
		}
		if name, ok := x.Name.(*syntax.Identifier); ok {
			method = name.Value
		}
	case *syntax.StaticCall:
		if name, ok := x.Class.(*syntax.Name); ok && strings.EqualFold(name.Value, "parent") {
			if fn, ok := c.node.(*syntax.Method); ok {
				if cls, ok := fn.Parent().(*syntax.ClassLike); ok {
					owner = c.resolver.ParentFQN(cls)
				}
			}
		}
		if name, ok := x.Name.(*syntax.Identifier); ok {
			method = name.Value
		}
	}
	if owner == "" || method == "" {
		return nil
	}
	decl := g.scan.findMethod(c, owner, method)
	if !decl.ok {
		return nil
	}
	return g.scan.callable(strings.ToLower(decl.class + "::" + decl.name))
}

func (g *growthModel) conditional(c *scanCallable, e syntax.Expr) bool {
	if g.scan.target(c, e) != nil {
		return false
	}
	_, method := e.(*syntax.MethodCall)
	return method
}

func growBase(e syntax.Expr) string {
	if root := scanRoot(e); root != "" {
		return root
	}
	if dim, ok := e.(*syntax.ArrayDimFetch); ok {
		return growBase(dim.Var)
	}
	return ""
}

func growBool(e syntax.Expr) (bool, bool) {
	switch x := syntax.UnwrapParens(e).(type) {
	case *syntax.ConstFetch:
		if x.Name != nil {
			if strings.EqualFold(x.Name.Value, "false") {
				return false, true
			}
			if strings.EqualFold(x.Name.Value, "true") {
				return true, true
			}
		}
	case *syntax.Literal:
		if x.LitKind == syntax.LitInt {
			if x.Raw == "0" {
				return false, true
			}
			if x.Raw == "1" {
				return true, true
			}
		}
	}
	return false, false
}

func growUnreachable(n, stop syntax.Node) bool {
	for p := n.Parent(); p != nil && p != stop; p = p.Parent() {
		if branch, ok := p.(*syntax.If); ok {
			truth, known := growBool(branch.Cond)
			if known {
				inside := n.Span().Start >= branch.Body.Span().Start && n.Span().End <= branch.Body.Span().End
				if inside && !truth {
					return true
				}
				if !inside && truth {
					return true
				}
			}
		}
	}
	return false
}

func (g *growthModel) safeReferenceMutation(c *scanCallable, param int) bool {
	if c.body == nil || param >= len(c.params) || c.params[param].Var == nil {
		return false
	}
	root := "$" + c.params[param].Var.Name
	safe := true
	budget := 1024
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		budget--
		if budget < 0 {
			safe = false
			return false
		}
		switch x := n.(type) {
		case *syntax.Assign:
			if x.ByRef || scanRoot(x.Var) == root {
				safe = false
			}
		case *syntax.Closure:
			for _, capture := range x.Uses {
				if capture.ByRef && capture.Var != nil && "$"+capture.Var.Name == root {
					safe = false
				}
			}
			return false
		case *syntax.Unset:
			for _, e := range x.Vars {
				if scanRoot(e) == root {
					safe = false
				}
			}
		case *syntax.Global, *syntax.Eval, *syntax.Include:
			safe = false
		}
		if e, ok := n.(syntax.Expr); ok {
			for _, arg := range scanCallArgs(e) {
				syntax.Inspect(arg, func(ch syntax.Node) bool {
					if expr, ok := ch.(syntax.Expr); ok && scanRoot(expr) == root {
						safe = false
					}
					return true
				})
			}
		}
		return safe
	})
	return safe
}

// mergeLoopDomains retains conservative native facts for both zero iterations
// and every possible state left by the loop.
func mergeLoopDomains(before, after []growthPart) {
	for i := range before {
		matched := false
		for _, part := range after {
			if part.param != before[i].param || part.path != before[i].path || part.location != before[i].location || part.consumerContainer != before[i].consumerContainer {
				continue
			}
			matched = true
			before[i].stringOnly = before[i].stringOnly && part.stringOnly
			before[i].arrayOnly = before[i].arrayOnly && part.arrayOnly
			for key, proof := range before[i].elements {
				next := part.elements[key]
				proof.kind &= next.kind
				proof.scalar = proof.scalar && next.scalar
				proof.nonempty = proof.nonempty && next.nonempty
				before[i].elements[key] = proof
			}
		}
		if !matched {
			before[i].stringOnly = false
			before[i].arrayOnly = false
			for key := range before[i].elements {
				before[i].elements[key] = growthElements{}
			}
		}
	}
}
