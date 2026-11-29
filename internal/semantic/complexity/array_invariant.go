package complexity

import (
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const (
	LoopInvariantCollectionJoin   ScanKind = "LoopInvariantCollectionJoin"
	LoopInvariantCollectionFilter ScanKind = "LoopInvariantCollectionFilter"
)

type arrayInvariantKey struct {
	root string
	at   syntax.Node
	kind ScanKind
}
type arrayInvariantState struct {
	domains map[stringProofKey]uint8
	stable  map[arrayInvariantKey]bool
}

func (m *scanModel) arrayProofState(s *stringLoopSummary) *arrayInvariantState {
	if m.arrayProofs == nil {
		m.arrayProofs = map[*stringLoopSummary]*arrayInvariantState{}
	}
	if m.arrayProofs[s] == nil {
		m.arrayProofs[s] = &arrayInvariantState{domains: map[stringProofKey]uint8{}, stable: map[arrayInvariantKey]bool{}}
	}
	return m.arrayProofs[s]
}

func (m *scanModel) arrayInvariantInputs(c *scanCallable, call *syntax.FuncCall) ([]syntax.Expr, string, ScanKind, bool) {
	args := scanArgs(call.Args)
	if m.builtin(c, call, "implode") {
		if len(args) == 1 {
			return args, "implode", LoopInvariantCollectionJoin, true
		}
		if len(args) == 2 {
			if _, ok := growthLiteralString(args[0]); ok {
				return args[1:], "implode", LoopInvariantCollectionJoin, true
			}
		}
	}
	if len(args) == 1 && m.builtin(c, call, "array_filter") {
		return args, "array_filter", LoopInvariantCollectionFilter, true
	}
	return nil, "", "", false
}

func arrayDomainMatches(domain uint8, kind ScanKind) bool {
	return domain&elementScalarProof != 0 && (kind != LoopInvariantCollectionJoin || domain&elementInt == 0)
}

func (m *scanModel) arrayWritesClear(s *stringLoopSummary, root string, after, before uint32, loop syntax.Node) bool {
	for _, write := range s.writes {
		if !s.step() {
			return false
		}
		if write.root == root && (write.node.Span().Start >= after && write.node.Span().Start < before || loop != nil && loop.Span().Contains(write.node.Span())) {
			return false
		}
	}
	return true
}

func (m *scanModel) arrayScalarDomain(s *stringLoopSummary, e syntax.Expr, at syntax.Node, seen map[string]bool) uint8 {
	if !s.step() {
		return 0
	}
	if kind := (&growthModel{}).collectionLiteralKind(e); kind != 0 {
		return kind
	}
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok || variable.NameExpr != nil || syntax.Superglobal(variable.Name) || variable.Name == "this" {
		return 0
	}
	root := "$" + variable.Name
	if loop := splitOwningLoop(at, s.c.node); loop != nil && !m.arrayWritesClear(s, root, 0, 0, loop) {
		return 0
	}
	if s.shared[root] || seen[root] {
		return 0
	}
	seen[root] = true
	if definition := splitDefinition(s, root, at); definition != nil {
		if !m.arrayWritesClear(s, root, definition.Span().End, at.Span().Start, nil) {
			return 0
		}
		return m.arrayScalarDomain(s, definition.Value, definition, seen)
	}
	if !m.arrayWritesClear(s, root, 0, at.Span().Start, nil) {
		return 0
	}
	if !m.php.AtLeast(phpversion.PHP70) {
		return 0
	}
	for _, param := range s.c.params {
		if !s.step() {
			return 0
		}
		if param.Var != nil && "$"+param.Var.Name == root && !param.ByRef && !param.Variadic {
			if name, ok := param.Type.(*syntax.Name); ok {
				if name.Value == "int" {
					return elementInt
				}
				if name.Value == "string" {
					return elementString
				}
			}
		}
	}
	return 0
}

func (m *scanModel) arrayNativeDomain(s *stringLoopSummary, e syntax.Expr, at syntax.Node, seen map[string]bool) uint8 {
	if !s.step() {
		return 0
	}
	if array, ok := syntax.UnwrapParens(e).(*syntax.Array); ok {
		domain := elementScalarProof
		for _, item := range array.Items {
			if !s.step() {
				return 0
			}
			if item == nil || item.ByRef || item.Unpack {
				return 0
			}
			if item.Key != nil && (&growthModel{}).collectionLiteralKind(item.Key) == 0 {
				return 0
			}
			kind := m.arrayScalarDomain(s, item.Value, item, map[string]bool{})
			if kind == 0 {
				return 0
			}
			domain |= kind
		}
		return domain
	}
	variable, ok := syntax.UnwrapParens(e).(*syntax.Variable)
	if !ok || variable.NameExpr != nil || syntax.Superglobal(variable.Name) || variable.Name == "this" {
		return 0
	}
	root := "$" + variable.Name
	if s.shared[root] || seen[root] {
		return 0
	}
	seen[root] = true
	anchor := at
	loop := splitOwningLoop(at, s.c.node)
	if loop != nil {
		anchor = loop
	}
	key := stringProofKey{root: root, at: anchor}
	state := m.arrayProofState(s)
	if old, ok := state.domains[key]; ok {
		return old
	}
	domain := uint8(0)
	defer func() { state.domains[key] = domain }()
	definition := splitDefinition(s, root, anchor)
	if definition == nil || !m.arrayWritesClear(s, root, definition.Span().End, anchor.Span().Start, loop) {
		return 0
	}
	domain = m.arrayNativeDomain(s, definition.Value, definition, seen)
	return domain
}

func (m *scanModel) invariantArray(s *stringLoopSummary, loop syntax.Node, input syntax.Expr, at syntax.Node, kind ScanKind) bool {
	if !s.complete || s.blocked {
		return false
	}
	root := scanRoot(input)
	state := m.arrayProofState(s)
	key := arrayInvariantKey{root: root, at: loop, kind: kind}
	if root != "" {
		if old, ok := state.stable[key]; ok {
			return old
		}
	}
	stable := false
	defer func() {
		if root != "" {
			state.stable[key] = stable
		}
	}()
	if !arrayDomainMatches(m.arrayNativeDomain(s, input, at, map[string]bool{}), kind) {
		return false
	}
	for _, opaque := range s.opaque {
		if !s.step() || loop.Span().Contains(opaque.Span()) {
			return false
		}
	}
	stable = true
	return true
}
