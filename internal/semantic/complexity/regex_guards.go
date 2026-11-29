package complexity

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

type (
	regexBool struct {
		op          byte
		left, right *regexBool
		atom        int
	}
	regexLogic struct {
		model   *scanModel
		call    *scanCallable
		root    string
		atoms   map[string]int
		unknown bool
	}
)

func (l *regexLogic) atom(key string) *regexBool {
	at, ok := l.atoms[key]
	if !ok {
		at = len(l.atoms)
		l.atoms[key] = at
	}
	if at >= 8 {
		l.unknown = true
	}
	return &regexBool{op: 'a', atom: at}
}

func (l *regexLogic) condition(e syntax.Expr) *regexBool {
	e = syntax.UnwrapParens(e)
	if constant, ok := e.(*syntax.ConstFetch); ok && constant.Name != nil {
		name := constant.Name
		if strings.EqualFold(name.Value, "true") {
			return &regexBool{op: '1'}
		}
		if strings.EqualFold(name.Value, "false") {
			return &regexBool{op: '0'}
		}
	}
	if unary, ok := e.(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		return &regexBool{op: '!', left: l.condition(unary.Expr)}
	}
	if binary, ok := e.(*syntax.Binary); ok {
		switch binary.Op.Kind {
		case syntax.TBooleanAnd:
			return &regexBool{op: '&', left: l.condition(binary.Left), right: l.condition(binary.Right)}
		case syntax.TBooleanOr:
			return &regexBool{op: '|', left: l.condition(binary.Left), right: l.condition(binary.Right)}
		}
	}
	if call, ok := e.(*syntax.FuncCall); ok && l.model.builtin(l.call, call, "str_ends_with") {
		args := scanArgs(call.Args)
		if len(args) == 2 && scanRoot(args[0]) == l.root {
			if value, ok := regexString(args[1]); ok && value == ".*" {
				return l.atom("ends")
			}
		}
	}
	if root := scanRoot(e); root != "" {
		return l.atom(root)
	}
	span := e.Span()
	return l.atom(strings.Join(strings.Fields(string(l.call.file.Src[span.Start:span.End])), ""))
}

func (l *regexLogic) emits(e syntax.Expr) *regexBool {
	e = syntax.UnwrapParens(e)
	if value, ok := regexString(e); ok {
		if value == ".*" {
			return &regexBool{op: '1'}
		}
		return &regexBool{op: '0'}
	}
	if ternary, ok := e.(*syntax.Ternary); ok && ternary.Then != nil {
		cond := l.condition(ternary.Cond)
		return &regexBool{op: '|', left: &regexBool{op: '&', left: cond, right: l.emits(ternary.Then)}, right: &regexBool{op: '&', left: &regexBool{op: '!', left: cond}, right: l.emits(ternary.Else)}}
	}
	return &regexBool{op: '0'}
}

func regexEval(e *regexBool, bits int) bool {
	switch e.op {
	case '1':
		return true
	case '0':
		return false
	case '!':
		return !regexEval(e.left, bits)
	case '&':
		return regexEval(e.left, bits) && regexEval(e.right, bits)
	case '|':
		return regexEval(e.left, bits) || regexEval(e.right, bits)
	}
	return bits&(1<<e.atom) != 0
}

func regexContains(node syntax.Node, span syntax.Span) bool {
	return node != nil && node.Span().Start <= span.Start && node.Span().End >= span.End
}

func regexPossibleStar(m *scanModel, c *scanCallable, a *syntax.Assign, value syntax.Expr, root string) bool {
	logic := regexLogic{model: m, call: c, root: root, atoms: map[string]int{}}
	condition := logic.emits(value)
	// On an overlapping iteration, the existing destination ends in .*.
	condition = &regexBool{op: '&', left: logic.atom("ends"), right: condition}
	for parent := a.Parent(); parent != nil && parent != c.body; parent = parent.Parent() {
		switch branch := parent.(type) {
		case *syntax.If:
			if regexContains(branch.Body, a.Span()) {
				condition = &regexBool{op: '&', left: condition, right: logic.condition(branch.Cond)}
			}
			if branch.Else != nil && regexContains(branch.Else.Body, a.Span()) {
				condition = &regexBool{op: '&', left: condition, right: &regexBool{op: '!', left: logic.condition(branch.Cond)}}
			}
		case *syntax.ElseIf:
			if regexContains(branch.Body, a.Span()) {
				condition = &regexBool{op: '&', left: condition, right: logic.condition(branch.Cond)}
			}
		}
	}
	if logic.unknown {
		return false
	}
	for bits := 0; bits < (1 << len(logic.atoms)); bits++ {
		if regexEval(condition, bits) {
			return true
		}
	}
	return false
}
