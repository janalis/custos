package complexity

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/names"
)

// LoopInvariantStringSplit identifies direct splitting of loop-invariant strings.
const LoopInvariantStringSplit ScanKind = "LoopInvariantStringSplit"

type stringProofKey struct {
	root string
	at   syntax.Node
}
type stringWrite struct {
	root string
	node syntax.Node
}
type stringLoopSummary struct {
	types       map[stringProofKey]bool
	invariants  map[stringProofKey]bool
	c           *scanCallable
	definitions map[string][]*syntax.Assign
	shared      map[string]bool
	writes      []stringWrite
	calls       []*syntax.FuncCall
	opaque      []syntax.Node
	blocked     bool
	complete    bool
	remaining   int
}

// invariantString is shared by native string operations: it proves both native
// string type at the site and absence of every loop-local write or escape.
func (m *scanModel) invariantString(s *stringLoopSummary, loop syntax.Node, input syntax.Expr, at syntax.Node) bool {
	if !s.complete || s.blocked {
		return false
	}
	root := scanRoot(input)
	key := stringProofKey{root: root, at: loop}
	if root != "" {
		if old, known := s.invariants[key]; known {
			return old
		}
	}
	proven := false
	defer func() {
		if root != "" {
			s.invariants[key] = proven
		}
	}()
	if !m.splitNativeString(s, input, at, map[string]bool{}) {
		return false
	}

	for _, n := range s.opaque {
		if !s.step() {
			return false
		}
		if loop.Span().Contains(n.Span()) {
			return false
		}
	}
	proven = true
	return true
}

func (s *stringLoopSummary) step() bool {
	s.remaining--
	if s.remaining < 0 {
		s.complete = false
	}
	return s.complete
}

func splitInt(e syntax.Expr) (int64, bool) {
	e = syntax.UnwrapParens(e)
	sign := ""
	if unary, ok := e.(*syntax.Unary); ok {
		if unary.Op.Kind != syntax.TMinus && unary.Op.Kind != syntax.TPlus {
			return 0, false
		}
		if unary.Op.Kind == syntax.TMinus {
			sign = "-"
		}
		e = unary.Expr
	}
	literal, ok := e.(*syntax.Literal)
	if !ok || literal.LitKind != syntax.LitInt {
		return 0, false
	}
	value, err := strconv.ParseInt(sign+strings.ReplaceAll(literal.Raw, "_", ""), 0, 64)
	return value, err == nil
}

func (m *scanModel) splitInput(c *scanCallable, call *syntax.FuncCall) (syntax.Expr, string, bool) {
	args := scanArgs(call.Args)
	if m.builtin(c, call, "explode") && len(args) >= 2 && len(args) <= 3 {
		separator, ok := syntax.UnwrapParens(args[0]).(*syntax.Literal)
		if !ok {
			return nil, "", false
		}
		value, ok := syntax.LiteralStringValue(separator)
		if !ok || value == "" {
			return nil, "", false
		}
		if len(args) == 3 {
			if _, ok := splitInt(args[2]); !ok {
				return nil, "", false
			}
		}
		return args[1], "explode", true
	}
	if m.builtin(c, call, "str_split") && len(args) >= 1 && len(args) <= 2 {
		if len(args) == 2 {
			chunk, ok := splitInt(args[1])
			if !ok || chunk <= 0 {
				return nil, "", false
			}
		}
		return args[0], "str_split", true
	}
	return nil, "", false
}

func splitDefinition(s *stringLoopSummary, root string, at syntax.Node) *syntax.Assign {
	var definition *syntax.Assign
	for _, candidate := range s.definitions[root] {
		if !s.step() {
			return nil
		}
		if candidate.Span().End >= at.Span().Start {
			continue
		}
		if definition != nil {
			return nil
		}
		if candidate.ByRef || candidate.Op.Kind != syntax.TEqual || !growthDominates(candidate, at, nil) {
			return nil
		}
		definition = candidate
	}
	return definition
}

func (m *scanModel) splitNativeString(s *stringLoopSummary, e syntax.Expr, at syntax.Node, seen map[string]bool) (result bool) {
	if e == nil {
		return false
	}
	if literal, ok := syntax.UnwrapParens(e).(*syntax.Literal); ok {
		_, valid := syntax.LiteralStringValue(literal)
		return valid
	}
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok || variable.NameExpr != nil || variable.Name == "" || variable.Name == "this" || syntax.Superglobal(variable.Name) {
		return false
	}
	root := "$" + variable.Name
	anchor := at
	loop := splitOwningLoop(at, s.c.node)
	if loop != nil {
		anchor = loop
	}
	key := stringProofKey{root: root, at: anchor}
	if old, known := s.types[key]; known {
		return old
	}
	defer func() { s.types[key] = result }()
	if loop != nil {
		for _, write := range s.writes {
			if !s.step() {
				return false
			}
			if write.root == root && loop.Span().Contains(write.node.Span()) {
				return false
			}
		}
	}
	at = anchor
	if s.shared[root] || seen[root] {
		return false
	}
	seen[root] = true
	before := 0
	for _, definition := range s.definitions[root] {
		if !s.step() {
			return false
		}
		if definition.Span().End < at.Span().Start {
			before++
		}
	}
	if before > 0 {
		definition := splitDefinition(s, root, at)
		return definition != nil && m.splitNativeString(s, definition.Value, definition, seen)
	}
	for _, param := range s.c.params {
		if !s.step() {
			return false
		}
		if param.Var != nil && "$"+param.Var.Name == root && !param.ByRef && !param.Variadic {
			if typ, ok := param.Type.(*syntax.Name); ok && strings.EqualFold(typ.Value, "string") && m.php.AtLeast(phpversion.PHP70) {
				return true
			}
		}
	}
	return false
}

func (m *scanModel) splitNativeArray(s *stringLoopSummary, e syntax.Expr, at syntax.Node) bool {
	if _, ok := e.(*syntax.Array); ok {
		return true
	}
	if call, ok := e.(*syntax.FuncCall); ok {
		args := scanArgs(call.Args)
		if len(args) == 1 && m.builtin(s.c, call, "array_filter") {
			return arrayDomainMatches(m.arrayNativeDomain(s, args[0], call, map[string]bool{}), LoopInvariantCollectionFilter)
		}
		input, _, valid := m.splitInput(s.c, call)
		return valid && m.splitNativeString(s, input, call, map[string]bool{})
	}
	root := scanRoot(e)
	if root == "" || s.shared[root] {
		return false
	}
	if definition := splitDefinition(s, root, at); definition != nil {
		if call, ok := definition.Value.(*syntax.FuncCall); ok {
			input, _, valid := m.splitInput(s.c, call)
			return valid && m.splitNativeString(s, input, call, map[string]bool{})
		}
		_, ok := definition.Value.(*syntax.Array)
		return ok
	}
	for _, param := range s.c.params {
		if param.Var != nil && "$"+param.Var.Name == root && !param.ByRef && !param.Variadic {
			if typ, ok := param.Type.(*syntax.Name); ok && strings.EqualFold(typ.Value, "array") {
				return true
			}
		}
	}
	return false
}

func (m *scanModel) splitPureCall(s *stringLoopSummary, call *syntax.FuncCall) bool {
	args := scanArgs(call.Args)
	if len(args) == 1 && (m.builtin(s.c, call, "is_string") || m.builtin(s.c, call, "is_int")) {
		return true
	}
	if len(args) == 1 && m.builtin(s.c, call, "strlen") {
		return m.splitNativeString(s, args[0], call, map[string]bool{})
	}
	if len(args) == 1 && m.builtin(s.c, call, "count") {
		return m.splitNativeArray(s, args[0], call)
	}
	if inputs, _, kind, valid := m.arrayInvariantInputs(s.c, call); valid {
		return arrayDomainMatches(m.arrayNativeDomain(s, inputs[0], call, map[string]bool{}), kind)
	}
	inputs, _, _, valid := m.invariantInputs(s.c, call)
	if !valid {
		return false
	}
	for _, input := range inputs {
		if !m.splitNativeString(s, input, call, map[string]bool{}) {
			return false
		}
	}
	return true
}

func (m *scanModel) stringLoopSummary(c *scanCallable) *stringLoopSummary {
	s := &stringLoopSummary{c: c, definitions: map[string][]*syntax.Assign{}, shared: map[string]bool{}, remaining: 8192, complete: true, types: map[stringProofKey]bool{}, invariants: map[stringProofKey]bool{}}
	switch fn := c.node.(type) {
	case *syntax.Function:
		s.blocked = fn.ByRef
	case *syntax.Method:
		s.blocked = fn.ByRef
	case *syntax.Closure:
		s.blocked = fn.ByRef
		for _, capture := range fn.Uses {
			if capture.ByRef && capture.Var != nil {
				s.shared["$"+capture.Var.Name] = true
			}
		}
	}
	for _, param := range c.params {
		if param.ByRef && param.Var != nil {
			s.shared["$"+param.Var.Name] = true
		}
	}
	write := func(n syntax.Node, e syntax.Expr) {
		if e == nil {
			return
		}
		root := growBase(e)
		if root == "" {
			s.blocked = true
			return
		}
		s.writes = append(s.writes, stringWrite{root, n})
	}
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		s.remaining--
		if s.remaining < 0 {
			s.complete = false
			return false
		}
		if n != c.body {
			switch nested := n.(type) {
			case *syntax.Closure:
				for _, capture := range nested.Uses {
					if capture.ByRef && capture.Var != nil {
						s.shared["$"+capture.Var.Name] = true
					}
				}
				return false
			case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
				return false
			}
		}
		switch x := n.(type) {
		case *syntax.Assign:
			write(n, x.Var)
			root := scanRoot(x.Var)
			if root != "" {
				s.definitions[root] = append(s.definitions[root], x)
			}
			if x.ByRef {
				s.shared[growBase(x.Var)] = true
				s.shared[growBase(x.Value)] = true
				if growBase(x.Value) == "" {
					s.blocked = true
				}
			}
		case *syntax.IncDec:
			write(n, x.Var)
		case *syntax.Foreach:
			write(n, x.Value)
			write(n, x.Key)
			if x.ByRef {
				s.shared[growBase(x.Value)] = true
				s.shared[growBase(x.Expr)] = true
			}
		case *syntax.Unset:
			for _, e := range x.Vars {
				write(n, e)
			}
		case *syntax.Catch:
			if x.Var != nil {
				write(n, x.Var)
			}
		case *syntax.Global, *syntax.Eval, *syntax.Include, *syntax.Goto:
			s.blocked = true
		case *syntax.Variable:
			if x.NameExpr != nil {
				s.blocked = true
			}
		case *syntax.FuncCall:
			s.calls = append(s.calls, x)
		case *syntax.MethodCall, *syntax.StaticCall, *syntax.New:
			s.opaque = append(s.opaque, n)
		}
		return true
	})
	for _, call := range s.calls {
		wild := false
		for _, name := range []string{"extract", "get_defined_vars", "compact", "parse_str", "mb_parse_str"} {
			wild = wild || m.builtin(c, call, name)
		}
		s.blocked = s.blocked || wild
		if !m.splitPureCall(s, call) {
			s.opaque = append(s.opaque, call)
			for _, arg := range scanArgs(call.Args) {
				if root := growBase(arg); root != "" {
					s.shared[root] = true
				}
			}
		}
	}
	delete(m.arrayProofs, s)
	return s
}

func splitOwningLoop(n, scope syntax.Node) syntax.Node {
	for parent := n.Parent(); parent != nil && parent != scope; parent = parent.Parent() {
		switch loop := parent.(type) {
		case *syntax.For:
			inside := loop.Body != nil && loop.Body.Span().Contains(n.Span())
			for _, expr := range loop.Cond {
				inside = inside || expr.Span().Contains(n.Span())
			}
			for _, expr := range loop.Loop {
				inside = inside || expr.Span().Contains(n.Span())
			}
			if inside {
				return parent
			}
		case *syntax.Foreach:
			if loop.Body != nil && loop.Body.Span().Contains(n.Span()) {
				return parent
			}
		case *syntax.While, *syntax.DoWhile:
			return parent
		case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
			return nil
		}
	}
	return nil
}

func stringSplitFacts(m *scanModel, files []*syntax.File) map[string][]ScanFact {
	scopes := []*scanCallable{}
	for _, calls := range m.calls {
		if len(calls) == 1 && calls[0].body != nil {
			scopes = append(scopes, calls[0])
		}
	}
	for _, file := range files {
		resolver := names.New(file)
		budget := 16384
		syntax.Inspect(file, func(n syntax.Node) bool {
			budget--
			if budget < 0 {
				return false
			}
			if closure, ok := n.(*syntax.Closure); ok && closure.Body != nil {
				scopes = append(scopes, &scanCallable{file: file, node: n, resolver: resolver, key: fmt.Sprintf("{closure}@%d", n.Span().Start), params: closure.Params, body: closure.Body})
			}
			return true
		})
	}
	sort.Slice(scopes, func(i, j int) bool {
		if scopes[i].file.Path == scopes[j].file.Path {
			return scopes[i].node.Span().Start < scopes[j].node.Span().Start
		}
		return scopes[i].file.Path < scopes[j].file.Path
	})
	out := map[string][]ScanFact{}
	for _, c := range scopes {
		// Native call names are indexed before requesting any effect proof. Bodies
		// without an eligible direct string operation do not spend the analysis budget.
		candidate := false
		budget := 8192
		syntax.Inspect(c.body, func(n syntax.Node) bool {
			budget--
			if budget < 0 {
				return false
			}
			if n != c.body {
				switch n.(type) {
				case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
					return false
				}
			}
			if call, ok := n.(*syntax.FuncCall); ok {
				_, _, _, valid := m.invariantInputs(c, call)
				candidate = candidate || valid
			}
			return true
		})
		if !candidate {
			continue
		}
		s := m.stringLoopSummary(c)
		facts := []ScanFact{}
		flow := &growthModel{}
		if budget < 0 {
			s.complete = false
		}
		for _, call := range s.calls {
			inputs, name, kind, valid := m.invariantInputs(c, call)
			if !valid {
				continue
			}
			loop := splitOwningLoop(call, c.node)
			if loop == nil {
				continue
			}
			flow.budget = s.remaining
			repeated := flow.consumerRepeats(loop)
			reachable := flow.consumerOperationReachable(call, c.node)
			s.remaining = flow.budget
			if s.remaining < 0 {
				s.complete = false
			}
			if !repeated || !reachable {
				continue
			}
			stable := true
			if kind == LoopInvariantCollectionJoin || kind == LoopInvariantCollectionFilter {
				stable = m.invariantArray(s, loop, inputs[0], call, kind)
			} else {
				for _, input := range inputs {
					stable = m.invariantString(s, loop, input, call) && stable
				}
			}
			if kind == LoopInvariantStringSearch {
				stable = invariantNonempty(s, inputs[1], call, map[string]bool{}) && stable
			}
			if !stable {
				continue
			}
			source := scanRoot(inputs[0])
			if source == "" {
				source = "literal string"
			}
			work := "region work counts processed bytes and materialized entries within the owning loop; limits and input size affect work"
			if kind == LoopInvariantCollectionJoin {
				work = "region work counts unchanged collection entry visits, joined string bytes, and output construction; native fast paths can reduce work"
			}
			if kind == LoopInvariantCollectionFilter {
				work = "region work counts unchanged native scalar entry visits and filtered output construction; native fast paths can reduce work"
			}
			if kind == LoopInvariantStringReplacement {
				work = "region work counts subject bytes examined and output bytes produced by repeated unchanged string replacement; matches and native fast paths affect work"
			}
			if kind == LoopInvariantStringDigest {
				work = "region work counts input bytes processed by repeated unchanged string digest computation"
			}
			if kind == LoopInvariantStringSearch {
				work = "region work counts bytes examined by repeated unchanged string searches; early matches and native search behavior affect work"
			}
			facts = append(facts, ScanFact{Kind: kind, Span: call.Span(), Source: source, Offset: fmt.Sprint(loop.Span().Start), Via: name, Repeated: true, Unknown: []string{work}})
		}
		if !s.complete {
			m.unknown[c.file.Path] = append(m.unknown[c.file.Path], "invariant string analysis budget")
			continue
		}
		out[c.file.Path] = append(out[c.file.Path], facts...)
	}
	return out
}
