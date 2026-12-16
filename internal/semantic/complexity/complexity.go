// Package complexity estimates bounded, model-based callable costs.
package complexity

import (
	"fmt"
	"sort"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// Dimension describes one independent input size.
type Dimension struct {
	Name    string `json:"name"`
	Meaning string `json:"meaning"`
}

// Result is a callable's cost estimate; unknown components are never constant work.
type Result struct {
	Path        string      `json:"path"`
	Name        string      `json:"name"`
	Span        syntax.Span `json:"span"`
	Time        string      `json:"time"`
	Space       string      `json:"space"`
	Dimensions  []Dimension `json:"dimensions"`
	Assumptions []string    `json:"assumptions"`
	Unknown     []string    `json:"unknown"`
}
type callable struct {
	file       *syntax.File
	node, body syntax.Node
	name       string
	params     []*syntax.Param
}
type cost map[string]int

func product(a, b cost) cost {
	c := cost{}
	for k, v := range a {
		c[k] = v
	}
	for k, v := range b {
		c[k] += v
	}
	return c
}

func text(c cost) string {
	if len(c) == 0 {
		return "O(1)"
	}
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i, k := range keys {
		if c[k] > 1 {
			keys[i] = fmt.Sprintf("%s^%d", k, c[k])
		}
	}
	return "O(" + strings.Join(keys, "*") + ")"
}

func join(cs []cost) string {
	reduced := make([]cost, 0, len(cs))
	for i, c := range cs {
		dominated := false
		for j, other := range cs {
			if i == j {
				continue
			}
			covers := true
			strict := len(other) > len(c)
			for k, power := range c {
				if other[k] < power {
					covers = false
					break
				}
				if other[k] > power {
					strict = true
				}
			}
			if covers && strict {
				dominated = true
				break
			}
		}
		if !dominated {
			reduced = append(reduced, c)
		}
	}
	cs = reduced
	terms := []string{}
	for _, c := range cs {
		s := text(c)
		found := false
		for _, t := range terms {
			if t == s {
				found = true
			}
		}
		if !found {
			terms = append(terms, s)
		}
	}
	if len(terms) == 0 {
		return "O(1)"
	}
	sort.Strings(terms)
	if len(terms) == 1 {
		return terms[0]
	}
	for i, t := range terms {
		terms[i] = strings.TrimSuffix(strings.TrimPrefix(t, "O("), ")")
	}
	return "O(" + strings.Join(terms, " + ") + ")"
}

// AnalyzeSnapshot estimates each declared callable against the scan facts
// published to rules, so estimates and rule findings agree on index, PHP
// version and source bytes.
func AnalyzeSnapshot(files []*syntax.File, scanSnapshot *ScanSnapshot) []Result {
	e := &estimator{
		snapshot: scanSnapshot, cache: map[int]summary{}, active: map[int]bool{},
		globals: map[string]int{}, ambiguous: map[string]bool{},
		perFile: map[*syntax.File]knownFacts{}, scoped: map[*syntax.File]bool{},
	}
	for _, f := range files {
		e.inventory(f, f)
	}
	e.indexGlobals()
	out := make([]Result, 0, len(e.all))
	for i := range e.all {
		out = append(out, e.summarize(i, 0).result)
	}
	return out
}

// estimator holds what the estimates of a set of files share: their
// callables, the summaries made so far and the names calls resolve to.
type estimator struct {
	snapshot *ScanSnapshot
	all      []callable
	cache    map[int]summary
	// active marks the callables being summarized, so recursion ends in an
	// explicit unknown.
	active map[int]bool
	// globals maps a top-level function or a static method (`class::name`)
	// to its callable; ambiguous marks names declared more than once.
	globals   map[string]int
	ambiguous map[string]bool
	perFile   map[*syntax.File]knownFacts
	scoped    map[*syntax.File]bool
}

// summary is a callable's estimate, its time terms for callers to map onto
// their arguments, and whether any part of it is unknown.
type summary struct {
	result  Result
	terms   []cost
	unknown bool
}

// knownFacts are the scan facts of a file and the reasons some are unknown.
type knownFacts struct {
	facts   []ScanFact
	unknown []string
}

// inventory lists the callables of n and its descendants.
func (e *estimator) inventory(f *syntax.File, n syntax.Node) {
	c := callable{file: f, node: n}
	switch x := n.(type) {
	case *syntax.Function:
		c.name = x.Name.Value
		if x.Body != nil {
			c.body = x.Body
		}
		c.params = x.Params
	case *syntax.Method:
		c.name = x.Name.Value
		if x.Body != nil {
			c.body = x.Body
		}
		c.params = x.Params
	case *syntax.Closure:
		c.name = "{closure}"
		if x.Body != nil {
			c.body = x.Body
		}
		c.params = x.Params
	case *syntax.ArrowFunction:
		c.name = "{arrow}"
		c.body = x.Expr
		c.params = x.Params
	}
	if c.name != "" {
		e.all = append(e.all, c)
	}
	syntax.Children(n, func(ch syntax.Node) { e.inventory(f, ch) })
}

// indexGlobals maps the top-level functions and static methods of named
// top-level classes to their callables.
func (e *estimator) indexGlobals() {
	for i, c := range e.all {
		key := strings.ToLower(c.name)
		if method, ok := c.node.(*syntax.Method); ok {
			class, ok := method.Parent().(*syntax.ClassLike)
			if !ok || class.Name == nil {
				continue
			}
			if _, ok := class.Parent().(*syntax.File); !ok {
				continue
			}
			static := false
			for _, modifier := range method.Modifiers {
				if modifier.Kind == syntax.TStatic {
					static = true
				}
			}
			if !static {
				continue
			}
			key = strings.ToLower(class.Name.Value + "::" + c.name)
		} else {
			if _, ok := c.node.(*syntax.Function); !ok {
				continue
			}
			if _, ok := c.node.Parent().(*syntax.File); !ok {
				continue
			}
		}
		if _, ok := e.globals[key]; ok {
			e.ambiguous[key] = true
		}
		e.globals[key] = i
	}
}

// fileFacts verifies each source digest once rather than once per callable.
func (e *estimator) fileFacts(f *syntax.File) knownFacts {
	v, ok := e.perFile[f]
	if !ok {
		v.facts, v.unknown = e.snapshot.FileFacts(f)
		e.perFile[f] = v
	}
	return v
}

// namespaced memoizes whether unqualified calls in a file may resolve
// through a namespace or import, once per file instead of once per call.
func (e *estimator) namespaced(f *syntax.File) bool {
	v, ok := e.scoped[f]
	if !ok {
		for _, stmt := range f.Stmts {
			switch stmt.(type) {
			case *syntax.Namespace, *syntax.Use:
				v = true
			}
		}
		e.scoped[f] = v
	}
	return v
}

// summarize estimates callable ci. chain counts nested callee summaries, so
// a long acyclic call chain ends in an explicit unknown instead of
// unbounded recursion.
func (e *estimator) summarize(ci, chain int) summary {
	if v, ok := e.cache[ci]; ok {
		return v
	}
	c := e.all[ci]
	if e.active[ci] || chain > maxCallChain {
		return summary{unknown: true}
	}
	if recurrenceTime, recurrenceSpace, ok := recurrence(c); ok && !e.ambiguous[strings.ToLower(c.name)] {
		if target, global := e.globals[strings.ToLower(c.name)]; global && target == ci {
			r := Result{Path: c.file.Path, Name: c.name, Span: c.node.Span(), Time: text(recurrenceTime), Space: text(recurrenceSpace), Dimensions: []Dimension{{"n1", "max(0, numeric magnitude of $" + c.params[0].Var.Name + ")"}}, Assumptions: []string{"unit-cost scalar operations; recursive calls consume stack space"}}
			v := summary{r, []cost{recurrenceTime}, false}
			e.cache[ci] = v
			return v
		}
	}
	e.active[ci] = true
	defer delete(e.active, ci)

	w := &estimate{
		e: e, c: c, chain: chain,
		r:    Result{Path: c.file.Path, Name: c.name, Span: c.node.Span(), Space: "unknown", Assumptions: []string{"unit-cost scalar operations; array lookup uses expected hash-table cost"}},
		dims: map[string]string{}, sized: map[string]bool{}, meanings: map[string]string{}, kinds: map[string]string{},
		reasons: map[string]bool{}, terms: []cost{},
	}
	w.parameters()
	if c.body == nil {
		w.reasons["body unavailable"] = true
	} else {
		w.visit(c.body, cost{}, 0)
	}
	w.facts(e.fileFacts(c.file))
	v := w.finish()
	e.cache[ci] = v
	return v
}

// estimate is the estimate of one callable in progress.
type estimate struct {
	e     *estimator
	c     callable
	chain int
	r     Result
	// dims names the dimension of each sized input, sized marks those whose
	// kind proves a size, kinds holds the declared parameter types and
	// meanings what each dimension measures.
	dims, meanings, kinds map[string]string
	sized                 map[string]bool
	// reasons are why the estimate is unknown; terms and spaceTerms the
	// known time and space work.
	reasons      map[string]bool
	terms        []cost
	spaceUnknown bool
	spaceTerms   []cost
}

// parameters gives each parameter a dimension, and its declared type a
// kind and a meaning.
func (w *estimate) parameters() {
	for _, p := range w.c.params {
		if p.Var != nil {
			w.dims[p.Var.Name] = "n" + fmt.Sprint(len(w.dims)+1)
			if typ, ok := p.Type.(*syntax.Name); ok {
				w.kinds[p.Var.Name] = strings.ToLower(typ.Value)
				w.sized[p.Var.Name] = strings.EqualFold(typ.Value, "array") || strings.EqualFold(typ.Value, "string")
				switch strings.ToLower(typ.Value) {
				case "int":
					w.meanings[p.Var.Name] = "max(0, numeric magnitude of $" + p.Var.Name + ")"
				case "array":
					w.meanings[p.Var.Name] = "collection cardinality of $" + p.Var.Name
				case "string":
					w.meanings[p.Var.Name] = "byte length of $" + p.Var.Name
				}
			}
		}
	}
}

// size is the dimension of an input n reads, nil when it is not a sized
// parameter.
func (w *estimate) size(n syntax.Node) cost {
	if v, ok := n.(*syntax.Variable); ok {
		if d, ok := w.dims[v.Name]; ok {
			if !w.sized[v.Name] {
				w.reasons["unproven input size kind"] = true
			}
			return cost{d: 1}
		}
	}
	w.reasons["unresolved input size"] = true
	return nil
}

// scalar proves an operand holds no array or string: scalar literals,
// numeric parameters and arithmetic over them.
func (w *estimate) scalar(op syntax.Expr) bool {
	switch x := op.(type) {
	case *syntax.Variable:
		switch w.kinds[x.Name] {
		case "int", "float", "bool":
			_, parameter := w.dims[x.Name]
			return parameter
		}
	case *syntax.Binary:
		switch x.Op.Kind {
		case syntax.TMinus, syntax.TMul, syntax.TDiv, syntax.TMod, syntax.TPow, syntax.TPlus:
			return w.scalar(x.Left) && w.scalar(x.Right)
		}
	case *syntax.Literal:
		return x.LitKind == syntax.LitInt || x.LitKind == syntax.LitFloat
	}
	return false
}

// operands charges value comparison, array union and copies by the sized
// parameters they read; untyped parameters stay unknown.
func (w *estimate) operands(m cost, compare, space bool, ops ...syntax.Expr) {
	// Comparing with a scalar literal is constant work for any value.
	if compare && len(ops) > 1 {
		for _, op := range ops {
			if scalarLiteral(op) {
				return
			}
		}
	}
	for _, op := range ops {
		if scalarLiteral(op) || w.scalar(op) {
			continue
		}
		v, ok := op.(*syntax.Variable)
		if !ok {
			w.reasons["unresolved operand cost"] = true
			continue
		}
		d, ok := w.dims[v.Name]
		if !ok {
			w.reasons["unresolved operand cost"] = true
			continue
		}
		switch w.kinds[v.Name] { // numeric parameters are scalar above
		case "array", "string":
			w.terms = append(w.terms, product(m, cost{d: 1}))
			if space {
				w.spaceTerms = append(w.spaceTerms, product(m, cost{d: 1}))
			}
		default:
			w.reasons["unresolved operand cost"] = true
		}
	}
}

// visit charges the work of n, run m times, and of its descendants.
func (w *estimate) visit(n syntax.Node, m cost, depth int) {
	if depth > 256 || len(w.terms) > 128 {
		w.reasons["complexity budget"] = true
		return
	}
	switch x := n.(type) {
	case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
		return
	case *syntax.Foreach:
		if x.ByRef {
			w.reasons["reference iteration"] = true
		}
		d := w.size(x.Expr)
		w.terms = append(w.terms, product(m, d))
		w.visit(x.Body, product(m, d), depth+1)
		return
	case *syntax.Assign:
		if v, ok := x.Var.(*syntax.Variable); ok {
			if _, parameter := w.dims[v.Name]; parameter {
				w.reasons["input mutation"] = true
			}
		} else {
			w.reasons["unresolved write cost"] = true
		}
		if x.ByRef || x.Op.Kind != syntax.TEqual {
			w.reasons["unresolved assignment cost"] = true
		}
	case *syntax.Array:
		if _, returned := x.Parent().(*syntax.Return); !returned {
			w.spaceTerms = append(w.spaceTerms, m)
		}
		for _, item := range x.Items {
			if item != nil && item.Unpack {
				w.operands(m, false, true, item.Value)
			}
		}
	case *syntax.Unary:
		if x.Op.Kind == syntax.TArrayCast || x.Op.Kind == syntax.TStringCast {
			w.operands(m, false, true, x.Expr)
		}
	case *syntax.For:
		if bound, ok := multiplicativeLoop(x); ok {
			for _, param := range w.c.params {
				if param.Var != nil && param.Var.Name == bound.Name {
					if typ, ok := param.Type.(*syntax.Name); ok && strings.EqualFold(typ.Value, "int") {
						d := cost{"log(" + w.dims[bound.Name] + ")": 1}
						w.terms = append(w.terms, product(m, d))
						w.visit(x.Body, product(m, d), depth+1)
						return
					}
				}
			}
		}
		if bound, ok := countedLoop(w.c.file, x); ok {
			d := w.size(bound)
			w.terms = append(w.terms, product(m, d))
			w.visit(x.Body, product(m, d), depth+1)
			return
		}
		w.reasons["unproven loop bound"] = true
	case *syntax.While, *syntax.DoWhile:
		w.reasons["unproven loop bound"] = true
	case *syntax.PropertyFetch, *syntax.StaticPropertyFetch, *syntax.ArrayDimFetch:
		w.reasons["unresolved access behavior"] = true
	case *syntax.Eval, *syntax.Include, *syntax.Clone, *syntax.Yield, *syntax.YieldFrom, *syntax.Goto, *syntax.BadExpr, *syntax.BadStmt, *syntax.InterpolatedString, *syntax.Unset:
		w.reasons["unsupported operation"] = true
	case *syntax.Binary:
		switch x.Op.Kind {
		case syntax.TDot:
			w.reasons["unresolved string growth"] = true
		case syntax.TPlus:
			w.operands(m, false, true, x.Left, x.Right)
		case syntax.TIsEqual, syntax.TIsNotEqual, syntax.TIsIdentical, syntax.TIsNotIdentical, syntax.TSpaceship,
			syntax.TLess, syntax.TGreater, syntax.TIsSmallerOrEqual, syntax.TIsGreaterOrEqual:
			w.operands(m, true, false, x.Left, x.Right)
		}
	case *syntax.New:
		w.reasons["unresolved allocation or constructor"] = true
		w.spaceUnknown = true
	case *syntax.FuncCall:
		if !w.funcCall(x, m) {
			return
		}
	case *syntax.StaticCall:
		class, cok := x.Class.(*syntax.Name)
		method, mok := x.Name.(*syntax.Identifier)
		if cok && mok {
			key := strings.ToLower(strings.TrimPrefix(class.Value, "\\") + "::" + method.Value)
			if _, ok := w.e.globals[key]; ok && !w.e.ambiguous[key] {
				w.visit(&syntax.FuncCall{Name: &syntax.Name{Value: key}, Args: x.Args}, m, depth+1)
				return
			}
		}
		w.reasons["unresolved dispatch"] = true
	case *syntax.MethodCall:
		w.reasons["unresolved dispatch"] = true
	}
	syntax.Children(n, func(ch syntax.Node) { w.visit(ch, m, depth+1) })
}

// funcCall charges a function call run m times: a callee of the files by
// its summary mapped onto the arguments, a modeled builtin by its
// arguments. It reports whether the arguments are visited next.
func (w *estimate) funcCall(x *syntax.FuncCall, m cost) bool {
	name, ok := x.Name.(*syntax.Name)
	if !ok {
		w.reasons["dynamic call"] = true
		return true
	}
	key := strings.ToLower(strings.TrimPrefix(name.Value, "\\"))
	if !strings.HasPrefix(name.Value, "\\") && w.e.namespaced(w.c.file) {
		w.reasons["unresolved namespaced call"] = true
		return false
	}
	if target, exists := w.e.globals[key]; exists && !w.e.ambiguous[key] {
		callee := w.e.summarize(target, w.chain+1)
		if callee.result.Space != "O(1)" {
			w.spaceUnknown = true
		}
		if callee.unknown {
			w.reasons["unresolved recursive or callee cost"] = true
		}
		if x.Args == nil || len(x.Args.Args) != len(w.e.all[target].params) {
			w.reasons["unresolved argument binding"] = true
			return true
		}
		for _, term := range callee.terms {
			mapped := cost{}
			for dimension, power := range term {
				for pi := range w.e.all[target].params {
					id := "n" + fmt.Sprint(pi+1)
					if dimension == id || dimension == "log("+id+")" || dimension == "2^"+id {
						arg, ok := x.Args.Args[pi].(*syntax.Arg)
						if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
							w.reasons["unresolved argument binding"] = true
							continue
						}
						if !sameSizeKind(w.kinds, arg.Value, w.e.all[target].params[pi]) {
							w.reasons["argument size kind differs from parameter"] = true
							continue
						}
						for k, v := range w.size(arg.Value) {
							if dimension == "n"+fmt.Sprint(pi+1) {
								mapped[k] += v * power
							} else {
								mapped[strings.ReplaceAll(dimension, "n"+fmt.Sprint(pi+1), k)] += v * power
							}
						}
					}
				}
			}
			w.terms = append(w.terms, product(m, mapped))
		}
		return true
	}
	if w.e.ambiguous[key] {
		w.reasons["ambiguous callable"] = true
		return true
	}

	switch key {
	case "count", "sizeof", "strlen":
		if x.Args == nil || len(x.Args.Args) != 1 {
			w.reasons["unsupported builtin arguments"] = true
			break
		}
		arg, ok := x.Args.Args[0].(*syntax.Arg)
		if !ok || arg.Unpack || arg.Name != nil || arg.ByRef {
			w.reasons["unsupported builtin arguments"] = true
			break
		}
		_ = w.size(arg.Value)
		w.terms = append(w.terms, m)
	case "in_array", "array_search", "array_merge", "array_reverse", "array_values", "array_keys":

		if x.Args != nil && len(x.Args.Args) > 0 {
			valid := true
			for _, packed := range x.Args.Args {
				arg, ok := packed.(*syntax.Arg)
				if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
					valid = false
				}
			}
			if !valid {
				w.reasons["unresolved argument binding"] = true
				break
			}
			index := 0
			if key == "in_array" || key == "array_search" {
				index = 1
			}
			if index >= len(x.Args.Args) {
				w.reasons["invalid builtin arguments"] = true
				break
			}
			if key == "array_merge" {
				for _, packed := range x.Args.Args {
					arg := packed.(*syntax.Arg)
					d := product(m, w.size(arg.Value))
					w.terms = append(w.terms, d)
					if _, returned := x.Parent().(*syntax.Return); !returned {
						w.spaceTerms = append(w.spaceTerms, d)
					}
				}
				break
			}
			if key == "in_array" || key == "array_search" {
				w.r.Assumptions = append(w.r.Assumptions, "membership comparisons use unit-cost elements; nested element size is excluded")
			}
			a := x.Args.Args[index]
			if arg, ok := a.(*syntax.Arg); ok {
				a = arg.Value
			}
			w.terms = append(w.terms, product(m, w.size(a)))
			if key != "in_array" && key != "array_search" {
				if _, returned := x.Parent().(*syntax.Return); !returned {
					w.spaceTerms = append(w.spaceTerms, product(m, w.size(a)))
				}
			}
		}
	default:
		w.reasons["unresolved call: "+name.Value] = true
	}
	return true
}

// facts charges the scan facts starting inside the callable, from those of
// its file.
func (w *estimate) facts(known knownFacts) {
	for _, reason := range known.unknown {
		w.reasons[reason] = true
	}
	scanOrdinal := 0
	sourceOrdinal := 0
	// Facts are ordered by start offset: visit only those starting inside
	// the callable instead of every fact of the file.
	first := sort.Search(len(known.facts), func(i int) bool { return known.facts[i].Span.Start >= w.c.node.Span().Start })
	for _, fact := range known.facts[first:] {
		// Facts nest in the syntax tree: one starting inside ends inside.
		if fact.Span.Start >= w.c.node.Span().End {
			break
		}
		if fact.Kind == GrowingStateSerialization || fact.Kind == GrowingCollectionSort || fact.Kind == GrowingCollectionProjection || collectionKind(fact.Kind) || stringGrowthConsumer(fact.Kind) || fact.Kind == LoopInvariantStringSplit || fact.Kind == LoopInvariantStringSearch || fact.Kind == LoopInvariantStringDigest || fact.Kind == LoopInvariantCollectionJoin || fact.Kind == LoopInvariantCollectionFilter || fact.Kind == LoopInvariantStringReplacement {
			scanOrdinal++
			volume := "g" + fmt.Sprint(scanOrdinal)
			w.dims[volume] = volume
			w.meanings[volume] = "sum of retained state sizes processed across evaluations at byte " + fmt.Sprint(fact.Span.Start)
			if fact.Kind == GrowingCollectionSort {
				w.meanings[volume] = "sum of m_i*log(max(2,m_i)) across retained collection sorts at byte " + fmt.Sprint(fact.Span.Start)
			}
			w.terms = append(w.terms, cost{volume: 1})
			if fact.Kind == GrowingStateSerialization {
				w.reasons["retained serialization volume is not bounded in the input dimensions"] = true
			} else {
				w.reasons["aggregate processing work is not bounded in the input dimensions"] = true
			}
			for _, reason := range fact.Unknown {
				w.reasons[reason] = true
			}
			switch fact.Kind {
			case GrowingStateSerialization:
				w.r.Assumptions = append(w.r.Assumptions, "native serialization visits retained state; object hooks and other callee work remain unknown")
			case GrowingCollectionSort:
				w.r.Assumptions = append(w.r.Assumptions, "sort comparisons use a unit-cost model; unrelated work remains unknown")
			case GrowingStringRescan:
				w.meanings[volume] = "sum of growing string byte lengths at searches at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "unsuccessful or late-match searches may inspect growing string bytes; early matches can cost less")
			case GrowingCollectionSearch:
				w.meanings[volume] = "sum of collection entry examinations and string comparison byte volumes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "strict searches may terminate early; unsuccessful or late-match searches can inspect growing collection entries")
			case LoopInvariantCollectionJoin:
				w.meanings[volume] = "sum of unchanged join entry visits and processed/produced string bytes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "joining unchanged native strings includes entries, string bytes, and output; fast paths can reduce work")
			case LoopInvariantCollectionFilter:
				w.meanings[volume] = "sum of unchanged scalar collection entry visits and filtered output entries at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "default filtering visits native scalar entries and may construct output; native fast paths can reduce work")
			case LoopInvariantStringReplacement:
				w.meanings[volume] = "sum of unchanged replacement subject examinations and output bytes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "literal native replacement depends on match distribution and output construction; fast paths can reduce work")
			case GrowingStringReplacement:
				w.meanings[volume] = "sum of replacement source examinations and produced byte volumes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "literal native replacement examines source bytes and produces output; match distribution affects work")
			case GrowingCollectionSetOperation:
				w.meanings[volume] = "sum of set entries actually visited and scalar conversion/comparison byte volumes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "native set-operation work can shrink through fast paths; implementation-dependent overhead remains unknown")
			case LoopInvariantStringDigest:
				w.meanings[volume] = "sum of unchanged digest input bytes and fixed per-evaluation work at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "native digests process input bytes plus fixed initialization/output work, including empty inputs")
			case GrowingStringSplit:
				w.meanings[volume] = "sum of growing string splitting byte volumes and materialized entries at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "native splitting processes retained bytes and materializes entries; limits and chunk sizes affect work")
			case GrowingCollectionFilter:
				w.meanings[volume] = "sum of growing collection input visits and filtered output entries at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "default filtering visits native scalar entries; output size depends on truthiness")
			case LoopInvariantStringSearch:
				w.meanings[volume] = "sum of repeated unchanged string search byte examinations at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "searching unchanged strings can terminate early; reusing results requires separate semantic proof")
			case GrowingStringTransform:
				w.meanings[volume] = "sum of processed and produced string bytes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "native transformations process whole strings; output factors do not bound unrelated work")
			case LoopInvariantStringSplit:
				w.meanings[volume] = "sum of repeated invariant-input splitting byte and output-entry volumes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "repeated splitting processes the same proven input; moving evaluation requires separate semantic proof")
			case GrowingCollectionAggregate:
				w.meanings[volume] = "sum of native integer collection entry visits at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "integer aggregates visit retained entries; numeric overflow and result types are not predicted")
			case GrowingCollectionJoin:
				w.meanings[volume] = "sum of joined collection entry visits and processed/rendered byte volumes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "joining visits entries and processes strings plus separator expansion; unrelated work remains unknown")
			case GrowingCollectionDeduplication:
				w.meanings[volume] = "sum of deduplication entry visits and processed string byte volumes at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "native string deduplication overhead is implementation dependent and remains unknown")
			default:
				w.meanings[volume] = "sum of materialized collection entry counts at byte " + fmt.Sprint(fact.Span.Start)
				w.r.Assumptions = append(w.r.Assumptions, "array projection materializes collection entries; unrelated work remains unknown")
			}
			continue
		}
		if fact.Kind != SuffixCopyCost && fact.Kind != UnboundedSuffixProcessing && fact.Kind != RepeatedCursorHelperScan && fact.Kind != RepeatedUnicodePrefixScan {
			continue
		}
		source := strings.TrimPrefix(fact.Source, "$")
		dimension := w.dims[source]
		if dimension == "" {
			sourceOrdinal++
			dimension = "s" + fmt.Sprint(sourceOrdinal)
			w.dims[source] = dimension
			w.meanings[source] = "byte length of " + fact.Source
		}
		work := cost{dimension: 1}
		if fact.Repeated {
			scanOrdinal++
			q := "q" + fmt.Sprint(scanOrdinal)
			w.dims[q] = q
			w.meanings[q] = "number of evaluations of the string-processing operation at byte " + fmt.Sprint(fact.Span.Start)
			work[q] = 1
			w.reasons["string-processing repetition count is not proven"] = true
		}
		w.terms = append(w.terms, work)
		if fact.Kind == UnboundedSuffixProcessing || fact.Kind == SuffixCopyCost {
			w.spaceTerms = append(w.spaceTerms, cost{dimension: 1})
		}
		if fact.RegexScan {
			w.reasons["regex engine cost remains pattern dependent"] = true
		}
		w.r.Assumptions = append(w.r.Assumptions, "source byte length bounds each modeled copy or Unicode scan; unrelated work remains unknown")
	}
}

// finish completes the estimate's result from its terms and reasons.
func (w *estimate) finish() summary {
	r := w.r
	r.Time = join(w.terms)
	for reason := range w.reasons {
		r.Unknown = append(r.Unknown, reason)
	}
	sort.Strings(r.Unknown)
	if len(r.Unknown) > 0 {
		r.Time = "unknown (known work: " + r.Time + ")"
	}
	if w.spaceUnknown || len(w.reasons) > 0 {
		r.Unknown = append(r.Unknown, "auxiliary allocation lifetime not proven")
	} else {
		r.Space = join(w.spaceTerms)
	}
	for name, d := range w.dims {
		meaning := w.meanings[name]
		if meaning == "" {
			meaning = "unresolved input size of $" + name
		}
		r.Dimensions = append(r.Dimensions, Dimension{d, meaning})
	}
	sort.Slice(r.Dimensions, func(i, j int) bool { return r.Dimensions[i].Name < r.Dimensions[j].Name })
	return summary{r, w.terms, len(w.reasons) > 0}
}

// countedLoop accepts only a zero-based increasing counter and an immutable,
// explicitly global count bound. Other loop forms have no termination proof.
func countedLoop(f *syntax.File, loop *syntax.For) (syntax.Node, bool) {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return nil, false
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef {
		return nil, false
	}
	counter, ok := init.Var.(*syntax.Variable)
	if !ok {
		return nil, false
	}
	zero, ok := init.Value.(*syntax.Literal)
	if !ok || zero.Raw != "0" {
		return nil, false
	}
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok {
		return nil, false
	}
	left, ok := cond.Left.(*syntax.Variable)
	if !ok || left.Name != counter.Name {
		return nil, false
	}
	if string(f.Src[cond.Op.Span.Start:cond.Op.Span.End]) != "<" {
		return nil, false
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok {
		return nil, false
	}
	v, ok := step.Var.(*syntax.Variable)
	if !ok || v.Name != counter.Name || string(f.Src[step.Op.Span.Start:step.Op.Span.End]) != "++" {
		return nil, false
	}
	call, ok := cond.Right.(*syntax.FuncCall)
	if !ok {
		return nil, false
	}
	name, ok := call.Name.(*syntax.Name)
	if !ok || !strings.EqualFold(name.Value, "\\count") || call.Args == nil || len(call.Args.Args) != 1 {
		return nil, false
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Unpack || arg.Name != nil {
		return nil, false
	}
	immutable := true
	var inspect func(syntax.Node)
	inspect = func(n syntax.Node) {
		switch n.(type) {
		case *syntax.Assign, *syntax.IncDec, *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall, *syntax.Foreach:
			immutable = false
		}
		syntax.Children(n, inspect)
	}
	inspect(loop.Body)
	return arg.Value, immutable
}

// scalarLiteral reports a literal whose value is a scalar or null,
// including a class-name string (X::class).
func scalarLiteral(n syntax.Expr) bool {
	switch x := n.(type) {
	case *syntax.Literal:
		return true
	case *syntax.ClassConstFetch:
		id, ok := x.Name.(*syntax.Identifier)
		return ok && strings.EqualFold(id.Value, "class")
	case *syntax.ConstFetch:
		if x.Name != nil {
			switch strings.ToLower(strings.TrimPrefix(x.Name.Value, "\\")) {
			case "null", "true", "false":
				return true
			}
		}
	}
	return false
}

// maxCallChain bounds nested callee summaries.
const maxCallChain = 64

// sameSizeKind reports whether an argument variable measures the same input
// size as the callee parameter it binds: numeric magnitude, byte length or
// cardinality only transfer between declarations of the same kind.
func sameSizeKind(kinds map[string]string, arg syntax.Expr, param *syntax.Param) bool {
	v, ok := arg.(*syntax.Variable)
	if !ok {
		return true // size() reports the unresolved argument itself
	}
	typ, ok := param.Type.(*syntax.Name)
	return ok && kinds[v.Name] == strings.ToLower(typ.Value)
}

// linearRecurrence recognizes a closed scalar tail recurrence with a guard
// before the sole recursive call. This proof does not generalize to cycles.
func recurrence(c callable) (cost, cost, bool) {
	f, ok := c.node.(*syntax.Function)
	if !ok || len(f.Params) != 1 || f.Body == nil || len(f.Body.Stmts) != 2 {
		return nil, nil, false
	}
	p := f.Params[0]
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "int") || p.ByRef || p.Variadic || p.Var == nil {
		return nil, nil, false
	}
	guard, ok := f.Body.Stmts[0].(*syntax.If)
	if !ok || guard.Else != nil || len(guard.ElseIfs) > 0 {
		return nil, nil, false
	}
	cond, ok := guard.Cond.(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TIsSmallerOrEqual {
		return nil, nil, false
	}
	v, ok := cond.Left.(*syntax.Variable)
	if !ok || v.Name != p.Var.Name {
		return nil, nil, false
	}
	one, ok := cond.Right.(*syntax.Literal)
	if !ok || one.Raw != "1" {
		return nil, nil, false
	}
	base := guard.Body
	if b, ok := base.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil, nil, false
		}
		base = b.Stmts[0]
	}
	ret, ok := base.(*syntax.Return)
	if !ok {
		return nil, nil, false
	}
	if _, ok := ret.Expr.(*syntax.Literal); !ok {
		return nil, nil, false
	}
	end, ok := f.Body.Stmts[1].(*syntax.Return)
	if !ok {
		return nil, nil, false
	}
	expr := end.Expr
	branches := 1
	if sum, ok := expr.(*syntax.Binary); ok && sum.Op.Kind == syntax.TPlus {
		left, lok := sum.Left.(*syntax.FuncCall)
		right, rok := sum.Right.(*syntax.FuncCall)
		if !lok || !rok || string(c.file.Src[left.Span().Start:left.Span().End]) != string(c.file.Src[right.Span().Start:right.Span().End]) {
			return nil, nil, false
		}
		branches = 2
		expr = left
	}
	call, ok := expr.(*syntax.FuncCall)
	if !ok {
		return nil, nil, false
	}
	name, ok := call.Name.(*syntax.Name)
	if !ok || !strings.EqualFold(strings.TrimPrefix(name.Value, "\\"), f.Name.Value) || call.Args == nil || len(call.Args.Args) != 1 {
		return nil, nil, false
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
		return nil, nil, false
	}
	if half, ok := arg.Value.(*syntax.FuncCall); ok {
		name, ok := half.Name.(*syntax.Name)
		if !ok || !strings.EqualFold(name.Value, "\\intdiv") || half.Args == nil || len(half.Args.Args) != 2 {
			return nil, nil, false
		}
		first, ok := half.Args.Args[0].(*syntax.Arg)
		if !ok {
			return nil, nil, false
		}
		v, ok := first.Value.(*syntax.Variable)
		if !ok || v.Name != p.Var.Name {
			return nil, nil, false
		}
		second, ok := half.Args.Args[1].(*syntax.Arg)
		if !ok {
			return nil, nil, false
		}
		two, ok := second.Value.(*syntax.Literal)
		if !ok || two.Raw != "2" {
			return nil, nil, false
		}
		if branches == 2 {
			return cost{"n1": 1}, cost{"log(n1)": 1}, true
		}
		return cost{"log(n1)": 1}, cost{"log(n1)": 1}, true
	}
	dec, ok := arg.Value.(*syntax.Binary)
	if !ok || dec.Op.Kind != syntax.TMinus {
		return nil, nil, false
	}
	variable, ok := dec.Left.(*syntax.Variable)
	if !ok || variable.Name != p.Var.Name {
		return nil, nil, false
	}
	lit, ok := dec.Right.(*syntax.Literal)
	if !ok || lit.Raw != "1" {
		return nil, nil, false
	}
	if branches == 2 {
		return cost{"2^n1": 1}, cost{"n1": 1}, true
	}
	return cost{"n1": 1}, cost{"n1": 1}, true
}

func multiplicativeLoop(loop *syntax.For) (*syntax.Variable, bool) {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return nil, false
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.Op.Kind != syntax.TEqual || init.ByRef {
		return nil, false
	}
	counter, ok := init.Var.(*syntax.Variable)
	if !ok {
		return nil, false
	}
	one, ok := init.Value.(*syntax.Literal)
	if !ok || one.Raw != "1" {
		return nil, false
	}
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TLess {
		return nil, false
	}
	left, ok := cond.Left.(*syntax.Variable)
	if !ok || left.Name != counter.Name {
		return nil, false
	}
	bound, ok := cond.Right.(*syntax.Variable)
	if !ok || bound.Name == counter.Name {
		return nil, false
	}
	step, ok := loop.Loop[0].(*syntax.Assign)
	if !ok || step.Op.Kind != syntax.TMulEqual || step.ByRef {
		return nil, false
	}
	v, ok := step.Var.(*syntax.Variable)
	if !ok || v.Name != counter.Name {
		return nil, false
	}
	two, ok := step.Value.(*syntax.Literal)
	if !ok || two.Raw != "2" {
		return nil, false
	}
	safe := true
	var walk func(syntax.Node)
	walk = func(n syntax.Node) {
		switch n.(type) {
		case *syntax.Assign, *syntax.IncDec, *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall, *syntax.Foreach:
			safe = false
		}
		syntax.Children(n, walk)
	}
	walk(loop.Body)
	return bound, safe
}
