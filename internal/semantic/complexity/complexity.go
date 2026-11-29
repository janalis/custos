// Package complexity estimates bounded, model-based callable costs.
package complexity

import (
	"fmt"
	"sort"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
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

// Analyze estimates each declared callable for the latest supported PHP version
// without modifying its syntax tree.
// Unresolved operations and recursion remain explicit unknowns.
func Analyze(files []*syntax.File) []Result {
	return AnalyzeSnapshot(files, BuildScanSnapshot(files, nil, phpversion.Max))
}

// AnalyzeSnapshot estimates each declared callable against the scan facts
// published to rules, so estimates and rule findings agree on index, PHP
// version and source bytes.
func AnalyzeSnapshot(files []*syntax.File, scanSnapshot *ScanSnapshot) []Result {
	var all []callable
	var inventory func(*syntax.File, syntax.Node)
	inventory = func(f *syntax.File, n syntax.Node) {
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
			all = append(all, c)
		}
		syntax.Children(n, func(ch syntax.Node) { inventory(f, ch) })
	}
	for _, f := range files {
		inventory(f, f)
	}
	type summary struct {
		result  Result
		terms   []cost
		unknown bool
	}
	cache := map[int]summary{}
	active := map[int]bool{}
	globals := map[string]int{}
	ambiguous := map[string]bool{}
	for i, c := range all {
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
		if _, ok := globals[key]; ok {
			ambiguous[key] = true
		}
		globals[key] = i
	}
	type knownFacts struct {
		facts   []ScanFact
		unknown []string
	}
	perFile := map[*syntax.File]knownFacts{}
	// fileFacts verifies each source digest once rather than once per callable.
	fileFacts := func(f *syntax.File) knownFacts {
		v, ok := perFile[f]
		if !ok {
			v.facts, v.unknown = scanSnapshot.FileFacts(f)
			perFile[f] = v
		}
		return v
	}
	scoped := map[*syntax.File]bool{}
	// namespaced memoizes whether unqualified calls in a file may resolve
	// through a namespace or import, once per file instead of once per call.
	namespaced := func(f *syntax.File) bool {
		v, ok := scoped[f]
		if !ok {
			for _, stmt := range f.Stmts {
				switch stmt.(type) {
				case *syntax.Namespace, *syntax.Use:
					v = true
				}
			}
			scoped[f] = v
		}
		return v
	}
	var summarize func(int, int) summary
	// chain counts nested callee summaries, so a long acyclic call chain ends
	// in an explicit unknown instead of unbounded recursion.
	summarize = func(ci, chain int) summary {
		if v, ok := cache[ci]; ok {
			return v
		}
		c := all[ci]
		if active[ci] || chain > maxCallChain {
			return summary{unknown: true}
		}
		if recurrenceTime, recurrenceSpace, ok := recurrence(c); ok && !ambiguous[strings.ToLower(c.name)] {
			if target, global := globals[strings.ToLower(c.name)]; global && target == ci {
				r := Result{Path: c.file.Path, Name: c.name, Span: c.node.Span(), Time: text(recurrenceTime), Space: text(recurrenceSpace), Dimensions: []Dimension{{"n1", "max(0, numeric magnitude of $" + c.params[0].Var.Name + ")"}}, Assumptions: []string{"unit-cost scalar operations; recursive calls consume stack space"}}
				v := summary{r, []cost{recurrenceTime}, false}
				cache[ci] = v
				return v
			}
		}
		active[ci] = true
		defer delete(active, ci)

		r := Result{Path: c.file.Path, Name: c.name, Span: c.node.Span(), Space: "unknown", Assumptions: []string{"unit-cost scalar operations; array lookup uses expected hash-table cost"}}
		dims := map[string]string{}
		sized := map[string]bool{}
		meanings := map[string]string{}
		kinds := map[string]string{}
		for _, p := range c.params {
			if p.Var != nil {
				dims[p.Var.Name] = "n" + fmt.Sprint(len(dims)+1)
				if typ, ok := p.Type.(*syntax.Name); ok {
					kinds[p.Var.Name] = strings.ToLower(typ.Value)
					sized[p.Var.Name] = strings.EqualFold(typ.Value, "array") || strings.EqualFold(typ.Value, "string")
					switch strings.ToLower(typ.Value) {
					case "int":
						meanings[p.Var.Name] = "max(0, numeric magnitude of $" + p.Var.Name + ")"
					case "array":
						meanings[p.Var.Name] = "collection cardinality of $" + p.Var.Name
					case "string":
						meanings[p.Var.Name] = "byte length of $" + p.Var.Name
					}
				}
			}
		}
		reasons := map[string]bool{}
		terms := []cost{}
		spaceUnknown := false
		spaceTerms := []cost{}
		var visit func(syntax.Node, cost, int)
		size := func(n syntax.Node) cost {
			if v, ok := n.(*syntax.Variable); ok {
				if d, ok := dims[v.Name]; ok {
					if !sized[v.Name] {
						reasons["unproven input size kind"] = true
					}
					return cost{d: 1}
				}
			}
			reasons["unresolved input size"] = true
			return nil
		}
		// operands charges value comparison, array union and copies by the
		// sized parameters they read; untyped parameters stay unknown.
		// scalar proves an operand holds no array or string: scalar literals,
		// numeric parameters and arithmetic over them.
		var scalar func(syntax.Expr) bool
		scalar = func(op syntax.Expr) bool {
			switch x := op.(type) {
			case *syntax.Variable:
				switch kinds[x.Name] {
				case "int", "float", "bool":
					_, parameter := dims[x.Name]
					return parameter
				}
			case *syntax.Binary:
				switch x.Op.Kind {
				case syntax.TMinus, syntax.TMul, syntax.TDiv, syntax.TMod, syntax.TPow, syntax.TPlus:
					return scalar(x.Left) && scalar(x.Right)
				}
			case *syntax.Literal:
				return x.LitKind == syntax.LitInt || x.LitKind == syntax.LitFloat
			}
			return false
		}
		operands := func(m cost, compare, space bool, ops ...syntax.Expr) {
			// Comparing with a scalar literal is constant work for any value.
			if compare && len(ops) > 1 {
				for _, op := range ops {
					if scalarLiteral(op) {
						return
					}
				}
			}
			for _, op := range ops {
				if scalarLiteral(op) || scalar(op) {
					continue
				}
				v, ok := op.(*syntax.Variable)
				if !ok {
					reasons["unresolved operand cost"] = true
					continue
				}
				d, ok := dims[v.Name]
				if !ok {
					reasons["unresolved operand cost"] = true
					continue
				}
				switch kinds[v.Name] { // numeric parameters are scalar above
				case "array", "string":
					terms = append(terms, product(m, cost{d: 1}))
					if space {
						spaceTerms = append(spaceTerms, product(m, cost{d: 1}))
					}
				default:
					reasons["unresolved operand cost"] = true
				}
			}
		}
		visit = func(n syntax.Node, m cost, depth int) {
			if depth > 256 || len(terms) > 128 {
				reasons["complexity budget"] = true
				return
			}
			switch x := n.(type) {
			case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
				return
			case *syntax.Foreach:
				if x.ByRef {
					reasons["reference iteration"] = true
				}
				d := size(x.Expr)
				terms = append(terms, product(m, d))
				visit(x.Body, product(m, d), depth+1)
				return
			case *syntax.Assign:
				if v, ok := x.Var.(*syntax.Variable); ok {
					if _, parameter := dims[v.Name]; parameter {
						reasons["input mutation"] = true
					}
				} else {
					reasons["unresolved write cost"] = true
				}
				if x.ByRef || x.Op.Kind != syntax.TEqual {
					reasons["unresolved assignment cost"] = true
				}
			case *syntax.Array:
				if _, returned := x.Parent().(*syntax.Return); !returned {
					spaceTerms = append(spaceTerms, m)
				}
				for _, item := range x.Items {
					if item != nil && item.Unpack {
						operands(m, false, true, item.Value)
					}
				}
			case *syntax.Unary:
				if x.Op.Kind == syntax.TArrayCast || x.Op.Kind == syntax.TStringCast {
					operands(m, false, true, x.Expr)
				}
			case *syntax.For:
				if bound, ok := multiplicativeLoop(x); ok {
					for _, param := range c.params {
						if param.Var != nil && param.Var.Name == bound.Name {
							if typ, ok := param.Type.(*syntax.Name); ok && strings.EqualFold(typ.Value, "int") {
								d := cost{"log(" + dims[bound.Name] + ")": 1}
								terms = append(terms, product(m, d))
								visit(x.Body, product(m, d), depth+1)
								return
							}
						}
					}
				}
				if bound, ok := countedLoop(c.file, x); ok {
					d := size(bound)
					terms = append(terms, product(m, d))
					visit(x.Body, product(m, d), depth+1)
					return
				}
				reasons["unproven loop bound"] = true
			case *syntax.While, *syntax.DoWhile:
				reasons["unproven loop bound"] = true
			case *syntax.PropertyFetch, *syntax.StaticPropertyFetch, *syntax.ArrayDimFetch:
				reasons["unresolved access behavior"] = true
			case *syntax.Eval, *syntax.Include, *syntax.Clone, *syntax.Yield, *syntax.YieldFrom, *syntax.Goto, *syntax.BadExpr, *syntax.BadStmt, *syntax.InterpolatedString, *syntax.Unset:
				reasons["unsupported operation"] = true
			case *syntax.Binary:
				switch x.Op.Kind {
				case syntax.TDot:
					reasons["unresolved string growth"] = true
				case syntax.TPlus:
					operands(m, false, true, x.Left, x.Right)
				case syntax.TIsEqual, syntax.TIsNotEqual, syntax.TIsIdentical, syntax.TIsNotIdentical, syntax.TSpaceship,
					syntax.TLess, syntax.TGreater, syntax.TIsSmallerOrEqual, syntax.TIsGreaterOrEqual:
					operands(m, true, false, x.Left, x.Right)
				}
			case *syntax.New:
				reasons["unresolved allocation or constructor"] = true
				spaceUnknown = true
			case *syntax.FuncCall:
				name, ok := x.Name.(*syntax.Name)
				if !ok {
					reasons["dynamic call"] = true
					break
				}
				key := strings.ToLower(strings.TrimPrefix(name.Value, "\\"))
				if !strings.HasPrefix(name.Value, "\\") && namespaced(c.file) {
					reasons["unresolved namespaced call"] = true
					return
				}
				if target, exists := globals[key]; exists && !ambiguous[key] {
					callee := summarize(target, chain+1)
					if callee.result.Space != "O(1)" {
						spaceUnknown = true
					}
					if callee.unknown {
						reasons["unresolved recursive or callee cost"] = true
					}
					if x.Args == nil || len(x.Args.Args) != len(all[target].params) {
						reasons["unresolved argument binding"] = true
						break
					}
					for _, term := range callee.terms {
						mapped := cost{}
						for dimension, power := range term {
							for pi := range all[target].params {
								id := "n" + fmt.Sprint(pi+1)
								if dimension == id || dimension == "log("+id+")" || dimension == "2^"+id {
									arg, ok := x.Args.Args[pi].(*syntax.Arg)
									if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
										reasons["unresolved argument binding"] = true
										continue
									}
									if !sameSizeKind(kinds, arg.Value, all[target].params[pi]) {
										reasons["argument size kind differs from parameter"] = true
										continue
									}
									for k, v := range size(arg.Value) {
										if dimension == "n"+fmt.Sprint(pi+1) {
											mapped[k] += v * power
										} else {
											mapped[strings.ReplaceAll(dimension, "n"+fmt.Sprint(pi+1), k)] += v * power
										}
									}
								}
							}
						}
						terms = append(terms, product(m, mapped))
					}
					break
				}
				if ambiguous[key] {
					reasons["ambiguous callable"] = true
					break
				}

				switch key {
				case "count", "sizeof", "strlen":
					if x.Args == nil || len(x.Args.Args) != 1 {
						reasons["unsupported builtin arguments"] = true
						break
					}
					arg, ok := x.Args.Args[0].(*syntax.Arg)
					if !ok || arg.Unpack || arg.Name != nil || arg.ByRef {
						reasons["unsupported builtin arguments"] = true
						break
					}
					_ = size(arg.Value)
					terms = append(terms, m)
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
							reasons["unresolved argument binding"] = true
							break
						}
						index := 0
						if key == "in_array" || key == "array_search" {
							index = 1
						}
						if index >= len(x.Args.Args) {
							reasons["invalid builtin arguments"] = true
							break
						}
						if key == "array_merge" {
							for _, packed := range x.Args.Args {
								arg := packed.(*syntax.Arg)
								d := product(m, size(arg.Value))
								terms = append(terms, d)
								if _, returned := x.Parent().(*syntax.Return); !returned {
									spaceTerms = append(spaceTerms, d)
								}
							}
							break
						}
						if key == "in_array" || key == "array_search" {
							r.Assumptions = append(r.Assumptions, "membership comparisons use unit-cost elements; nested element size is excluded")
						}
						a := x.Args.Args[index]
						if arg, ok := a.(*syntax.Arg); ok {
							a = arg.Value
						}
						terms = append(terms, product(m, size(a)))
						if key != "in_array" && key != "array_search" {
							if _, returned := x.Parent().(*syntax.Return); !returned {
								spaceTerms = append(spaceTerms, product(m, size(a)))
							}
						}
					}
				default:
					reasons["unresolved call: "+name.Value] = true
				}
			case *syntax.StaticCall:
				class, cok := x.Class.(*syntax.Name)
				method, mok := x.Name.(*syntax.Identifier)
				if cok && mok {
					key := strings.ToLower(strings.TrimPrefix(class.Value, "\\") + "::" + method.Value)
					if _, ok := globals[key]; ok && !ambiguous[key] {
						visit(&syntax.FuncCall{Name: &syntax.Name{Value: key}, Args: x.Args}, m, depth+1)
						return
					}
				}
				reasons["unresolved dispatch"] = true
			case *syntax.MethodCall:
				reasons["unresolved dispatch"] = true
			}
			syntax.Children(n, func(ch syntax.Node) { visit(ch, m, depth+1) })
		}
		if c.body == nil {
			reasons["body unavailable"] = true
		} else {
			visit(c.body, cost{}, 0)
		}
		scanOrdinal := 0
		sourceOrdinal := 0
		known := fileFacts(c.file)
		for _, reason := range known.unknown {
			reasons[reason] = true
		}
		// Facts are ordered by start offset: visit only those starting inside
		// the callable instead of every fact of the file.
		first := sort.Search(len(known.facts), func(i int) bool { return known.facts[i].Span.Start >= c.node.Span().Start })
		for _, fact := range known.facts[first:] {
			// Facts nest in the syntax tree: one starting inside ends inside.
			if fact.Span.Start >= c.node.Span().End {
				break
			}
			if fact.Kind == GrowingStateSerialization || fact.Kind == GrowingCollectionSort || fact.Kind == GrowingCollectionProjection || collectionKind(fact.Kind) || stringGrowthConsumer(fact.Kind) || fact.Kind == LoopInvariantStringSplit || fact.Kind == LoopInvariantStringSearch || fact.Kind == LoopInvariantStringDigest || fact.Kind == LoopInvariantCollectionJoin || fact.Kind == LoopInvariantCollectionFilter || fact.Kind == LoopInvariantStringReplacement {
				scanOrdinal++
				volume := "g" + fmt.Sprint(scanOrdinal)
				dims[volume] = volume
				meanings[volume] = "sum of retained state sizes processed across evaluations at byte " + fmt.Sprint(fact.Span.Start)
				if fact.Kind == GrowingCollectionSort {
					meanings[volume] = "sum of m_i*log(max(2,m_i)) across retained collection sorts at byte " + fmt.Sprint(fact.Span.Start)
				}
				terms = append(terms, cost{volume: 1})
				if fact.Kind == GrowingStateSerialization {
					reasons["retained serialization volume is not bounded in the input dimensions"] = true
				} else {
					reasons["aggregate processing work is not bounded in the input dimensions"] = true
				}
				for _, reason := range fact.Unknown {
					reasons[reason] = true
				}
				switch fact.Kind {
				case GrowingStateSerialization:
					r.Assumptions = append(r.Assumptions, "native serialization visits retained state; object hooks and other callee work remain unknown")
				case GrowingCollectionSort:
					r.Assumptions = append(r.Assumptions, "sort comparisons use a unit-cost model; unrelated work remains unknown")
				case GrowingStringRescan:
					meanings[volume] = "sum of growing string byte lengths at searches at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "unsuccessful or late-match searches may inspect growing string bytes; early matches can cost less")
				case GrowingCollectionSearch:
					meanings[volume] = "sum of collection entry examinations and string comparison byte volumes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "strict searches may terminate early; unsuccessful or late-match searches can inspect growing collection entries")
				case LoopInvariantCollectionJoin:
					meanings[volume] = "sum of unchanged join entry visits and processed/produced string bytes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "joining unchanged native strings includes entries, string bytes, and output; fast paths can reduce work")
				case LoopInvariantCollectionFilter:
					meanings[volume] = "sum of unchanged scalar collection entry visits and filtered output entries at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "default filtering visits native scalar entries and may construct output; native fast paths can reduce work")
				case LoopInvariantStringReplacement:
					meanings[volume] = "sum of unchanged replacement subject examinations and output bytes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "literal native replacement depends on match distribution and output construction; fast paths can reduce work")
				case GrowingStringReplacement:
					meanings[volume] = "sum of replacement source examinations and produced byte volumes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "literal native replacement examines source bytes and produces output; match distribution affects work")
				case GrowingCollectionSetOperation:
					meanings[volume] = "sum of set entries actually visited and scalar conversion/comparison byte volumes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "native set-operation work can shrink through fast paths; implementation-dependent overhead remains unknown")
				case LoopInvariantStringDigest:
					meanings[volume] = "sum of unchanged digest input bytes and fixed per-evaluation work at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "native digests process input bytes plus fixed initialization/output work, including empty inputs")
				case GrowingStringSplit:
					meanings[volume] = "sum of growing string splitting byte volumes and materialized entries at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "native splitting processes retained bytes and materializes entries; limits and chunk sizes affect work")
				case GrowingCollectionFilter:
					meanings[volume] = "sum of growing collection input visits and filtered output entries at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "default filtering visits native scalar entries; output size depends on truthiness")
				case LoopInvariantStringSearch:
					meanings[volume] = "sum of repeated unchanged string search byte examinations at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "searching unchanged strings can terminate early; reusing results requires separate semantic proof")
				case GrowingStringTransform:
					meanings[volume] = "sum of processed and produced string bytes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "native transformations process whole strings; output factors do not bound unrelated work")
				case LoopInvariantStringSplit:
					meanings[volume] = "sum of repeated invariant-input splitting byte and output-entry volumes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "repeated splitting processes the same proven input; moving evaluation requires separate semantic proof")
				case GrowingCollectionAggregate:
					meanings[volume] = "sum of native integer collection entry visits at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "integer aggregates visit retained entries; numeric overflow and result types are not predicted")
				case GrowingCollectionJoin:
					meanings[volume] = "sum of joined collection entry visits and processed/rendered byte volumes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "joining visits entries and processes strings plus separator expansion; unrelated work remains unknown")
				case GrowingCollectionDeduplication:
					meanings[volume] = "sum of deduplication entry visits and processed string byte volumes at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "native string deduplication overhead is implementation dependent and remains unknown")
				default:
					meanings[volume] = "sum of materialized collection entry counts at byte " + fmt.Sprint(fact.Span.Start)
					r.Assumptions = append(r.Assumptions, "array projection materializes collection entries; unrelated work remains unknown")
				}
				continue
			}
			if fact.Kind != SuffixCopyCost && fact.Kind != UnboundedSuffixProcessing && fact.Kind != RepeatedCursorHelperScan && fact.Kind != RepeatedUnicodePrefixScan {
				continue
			}
			source := strings.TrimPrefix(fact.Source, "$")
			dimension := dims[source]
			if dimension == "" {
				sourceOrdinal++
				dimension = "s" + fmt.Sprint(sourceOrdinal)
				dims[source] = dimension
				meanings[source] = "byte length of " + fact.Source
			}
			work := cost{dimension: 1}
			if fact.Repeated {
				scanOrdinal++
				q := "q" + fmt.Sprint(scanOrdinal)
				dims[q] = q
				meanings[q] = "number of evaluations of the string-processing operation at byte " + fmt.Sprint(fact.Span.Start)
				work[q] = 1
				reasons["string-processing repetition count is not proven"] = true
			}
			terms = append(terms, work)
			if fact.Kind == UnboundedSuffixProcessing || fact.Kind == SuffixCopyCost {
				spaceTerms = append(spaceTerms, cost{dimension: 1})
			}
			if fact.RegexScan {
				reasons["regex engine cost remains pattern dependent"] = true
			}
			r.Assumptions = append(r.Assumptions, "source byte length bounds each modeled copy or Unicode scan; unrelated work remains unknown")
		}
		r.Time = join(terms)
		for reason := range reasons {
			r.Unknown = append(r.Unknown, reason)
		}
		sort.Strings(r.Unknown)
		if len(r.Unknown) > 0 {
			r.Time = "unknown (known work: " + r.Time + ")"
		}
		if spaceUnknown || len(reasons) > 0 {
			r.Unknown = append(r.Unknown, "auxiliary allocation lifetime not proven")
		} else {
			r.Space = join(spaceTerms)
		}
		for name, d := range dims {
			meaning := meanings[name]
			if meaning == "" {
				meaning = "unresolved input size of $" + name
			}
			r.Dimensions = append(r.Dimensions, Dimension{d, meaning})
		}
		sort.Slice(r.Dimensions, func(i, j int) bool { return r.Dimensions[i].Name < r.Dimensions[j].Name })
		v := summary{r, terms, len(reasons) > 0}
		cache[ci] = v
		return v
	}
	out := make([]Result, 0, len(all))
	for i := range all {
		out = append(out, summarize(i, 0).result)
	}
	return out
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
