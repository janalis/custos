package complexity

import (
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// LoopInvariantStringSearch identifies direct searches of unchanged strings.
const LoopInvariantStringSearch ScanKind = "LoopInvariantStringSearch"

func (m *scanModel) searchInputs(c *scanCallable, call *syntax.FuncCall) ([]syntax.Expr, string, bool) {
	args := scanArgs(call.Args)
	if len(args) != 2 {
		return nil, "", false
	}
	for _, name := range []string{"strpos", "substr_count", "str_contains"} {
		if name == "str_contains" && !m.php.AtLeast(phpversion.PHP80) {
			continue
		}
		if m.builtin(c, call, name) {
			return args, name, true
		}
	}
	return nil, "", false
}

func (m *scanModel) invariantInputs(c *scanCallable, call *syntax.FuncCall) ([]syntax.Expr, string, ScanKind, bool) {
	if input, name, ok := m.splitInput(c, call); ok {
		return []syntax.Expr{input}, name, LoopInvariantStringSplit, true
	}
	if inputs, name, ok := m.searchInputs(c, call); ok {
		return inputs, name, LoopInvariantStringSearch, true
	}
	if inputs, name, ok := m.digestInputs(c, call); ok {
		return inputs, name, LoopInvariantStringDigest, true
	}
	inputs, name, ok := m.invariantReplacementInputs(c, call)
	if ok {
		return inputs, name, LoopInvariantStringReplacement, true
	}
	return m.arrayInvariantInputs(c, call)
}

func invariantNonempty(s *stringLoopSummary, e syntax.Expr, at syntax.Node, seen map[string]bool) bool {
	if !s.step() {
		return false
	}
	if literal, ok := syntax.UnwrapParens(e).(*syntax.Literal); ok {
		value, valid := syntax.LiteralStringValue(literal)
		return valid && value != ""
	}
	root := scanRoot(e)
	if root == "" || seen[root] {
		return false
	}
	seen[root] = true
	for parent := at.Parent(); parent != nil && parent != s.c.body; parent = parent.Parent() {
		if !s.step() {
			return false
		}
		branch, ok := parent.(*syntax.If)
		if !ok || !growthContains(branch.Body, at.Span()) || !growthExcludesEmpty(branch.Cond, root) {
			continue
		}
		stable := true
		for _, write := range s.writes {
			if !s.step() {
				return false
			}
			if write.root == root && write.node.Span().End > branch.Cond.Span().End && write.node.Span().Start < at.Span().Start {
				stable = false
			}
		}
		if stable {
			return true
		}
	}
	if loop := splitOwningLoop(at, s.c.node); loop != nil {
		at = loop
	}
	definition := splitDefinition(s, root, at)
	return definition != nil && invariantNonempty(s, definition.Value, definition, seen)
}
