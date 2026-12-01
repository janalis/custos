package complexity

import (
	"strings"

	"github.com/janalis/custos/internal/php/regexcost"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
)

const (
	RegexRestartBacktracking      ScanKind = "RegexRestartBacktracking"
	GeneratedRegexWildcardOverlap ScanKind = "GeneratedRegexWildcardOverlap"
)

type regexScope struct {
	call    *scanCallable
	node    syntax.Node
	appends []*syntax.Assign
	returns []syntax.Expr
	sinks   []syntax.Expr
}

// regexFacts returns restart-backtracking facts and, per file, the reasons an
// exhausted inspection budget left facts unproven.
func regexFacts(files []*syntax.File, ix *index.Index, php phpversion.Version, rec *queryLog) (map[string][]ScanFact, map[string][]string) {
	unknown := map[string][]string{}
	exhausted := func(path string) {
		if len(unknown[path]) == 0 {
			unknown[path] = []string{"regex declaration budget"}
		}
	}
	if ix == nil {
		ix = index.New(nil)
		for _, f := range files {
			ix.Add(index.Extract(f))
		}
	}
	model := scanModel{ix: ix, php: php, calls: map[string][]*scanCallable{}, rec: rec, global: true}
	var scopes []*regexScope
	for _, f := range files {
		resolver := names.New(f)
		scopes = append(scopes, &regexScope{call: &scanCallable{file: f, resolver: resolver}, node: f})
		budget := 32768
		syntax.Inspect(f, func(n syntax.Node) bool {
			budget--
			if budget < 0 {
				exhausted(f.Path)
				return false
			}
			switch x := n.(type) {
			case *syntax.Function, *syntax.Method, *syntax.Closure:
				c := &scanCallable{file: f, node: n, resolver: resolver, params: syntax.FuncLikeParams(n), body: syntax.FuncLikeBody(n)}
				switch x := x.(type) {
				case *syntax.Function:
					c.key, _ = resolver.Function(x.Name.Value, x.Span().Start)
				case *syntax.Method:
					if owner, ok := x.Parent().(*syntax.ClassLike); ok {
						c.class = resolver.DeclFQN(owner)
						c.key = c.class + "::" + x.Name.Value
					}
				}
				if c.key != "" {
					c.key = strings.ToLower(c.key)
					model.calls[c.key] = append(model.calls[c.key], c)
				}
				if c.body != nil {
					scopes = append(scopes, &regexScope{call: c, node: c.body})
				}
			}
			return true
		})
	}
	out := map[string][]ScanFact{}
	consumed := map[string]bool{}
	for _, scope := range scopes {
		budget := 32768
		syntax.Inspect(scope.node, func(n syntax.Node) bool {
			budget--
			if budget < 0 {
				exhausted(scope.call.file.Path)
				return false
			}
			if n != scope.node {
				switch n.(type) {
				case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
					return false
				}
			}
			switch x := n.(type) {
			case *syntax.Assign:
				scope.appends = append(scope.appends, x)
			case *syntax.Return:
				if x.Expr != nil {
					scope.returns = append(scope.returns, x.Expr)
				}
			case *syntax.FuncCall:
				arg, keys, ok := regexPatternArg(&model, scope.call, x)
				if !ok {
					return true
				}
				scope.sinks = append(scope.sinks, regexSinkExprs(arg, keys)...)
				for _, lit := range regexLiterals(arg, keys) {
					if value, ok := syntax.LiteralStringValue(lit); ok && regexcost.RestartOverlap(value) {
						out[scope.call.file.Path] = append(out[scope.call.file.Path], ScanFact{Kind: RegexRestartBacktracking, Span: lit.Span(), RegexScan: true, Unknown: []string{"restart and backtracking cost depends on rejecting subject and regex engine"}})
					}
				}
				for _, sink := range regexSinkExprs(arg, keys) {
					regexConsumed(&model, scope.call, sink, consumed)
				}
			}
			return true
		})
	}
	regexPropertyConsumers(&model, scopes, consumed)
	// Return wrappers can carry a uniquely resolved builder result into a
	// sink. The set only grows: repeat until it stops, so that it does not
	// depend on the order of the files.
	for grown := true; grown; {
		before := len(consumed)
		for _, scope := range scopes {
			if consumed[scope.call.key] {
				for _, ret := range scope.returns {
					regexConsumed(&model, scope.call, ret, consumed)
				}
			}
		}
		grown = len(consumed) > before
	}
	for _, scope := range scopes {
		for _, a := range scope.appends {
			root := scanRoot(a.Var)
			variable, ordinary := a.Var.(*syntax.Variable)
			if !ordinary || variable.NameExpr != nil || variable.Name == "this" || syntax.Superglobal(variable.Name) || root == "" || a.ByRef {
				continue
			}
			value := a.Value
			loop := regexLoop(a, scope.node)
			appendMode := a.Op.Kind == syntax.TConcatEqual
			if a.Op.Kind == syntax.TEqual {
				if dot, ok := value.(*syntax.Binary); ok && dot.Op.Kind == syntax.TDot && scanRoot(dot.Left) == root {
					value = dot.Right
					appendMode = true
				}
			}
			overlap := false
			if appendMode && loop != nil {
				overlap = !regexMandatorySeparator(scope, a, loop, root) && regexPossibleStar(&model, scope.call, a, value, root)
			} else if a.Op.Kind == syntax.TEqual {
				overlap = regexAdjacent(value)
			}
			if !overlap {
				continue
			}
			used := false
			for _, sink := range scope.sinks {
				if sink.Span().Start > a.Span().End && regexUses(sink, root) && !regexReset(&model, scope, a, sink, root) {
					used = true
				}
			}
			if consumed[scope.call.key] {
				for _, ret := range scope.returns {
					if ret.Span().Start > a.Span().End && regexUses(ret, root) && !regexReset(&model, scope, a, ret, root) {
						used = true
					}
				}
			}
			if used {
				out[scope.call.file.Path] = append(out[scope.call.file.Path], ScanFact{Kind: GeneratedRegexWildcardOverlap, Span: a.Span(), Source: root, Repeated: loop != nil, RegexScan: true, Unknown: []string{"adjacent wildcard generation and rejecting match cost are conditional"}})
			}
		}
	}
	return out, unknown
}

func regexPatternArg(m *scanModel, c *scanCallable, call *syntax.FuncCall) (syntax.Expr, bool, bool) {
	args := scanArgs(call.Args)
	if len(args) == 0 {
		return nil, false, false
	}
	for _, spec := range []struct {
		name     string
		min, max int
	}{{"preg_match", 2, 5}, {"preg_match_all", 2, 5}, {"preg_split", 2, 4}, {"preg_grep", 2, 3}, {"preg_replace", 3, 5}, {"preg_filter", 3, 5}, {"preg_replace_callback", 3, 6}, {"preg_replace_callback_array", 2, 5}} {
		if m.builtin(c, call, spec.name) {
			if len(args) < spec.min || len(args) > spec.max {
				return nil, false, false
			}
			return args[0], spec.name == "preg_replace_callback_array", true
		}
	}
	return nil, false, false
}

func regexLiterals(e syntax.Expr, keys bool) []*syntax.Literal {
	if lit, ok := e.(*syntax.Literal); ok && !keys {
		return []*syntax.Literal{lit}
	}
	var out []*syntax.Literal
	if array, ok := e.(*syntax.Array); ok && len(array.Items) <= 128 {
		for _, item := range array.Items {
			if item == nil || item.ByRef || item.Unpack {
				return nil
			}
			value := item.Value
			if keys {
				value = item.Key
			}
			lit, ok := value.(*syntax.Literal)
			if !ok {
				return nil
			}
			out = append(out, lit)
		}
	}
	return out
}

func regexConsumed(m *scanModel, c *scanCallable, e syntax.Expr, consumed map[string]bool) {
	regexConsumedDepth(m, c, e, consumed, 0)
}

func regexConsumedDepth(m *scanModel, c *scanCallable, e syntax.Expr, consumed map[string]bool, depth int) {
	if e == nil || depth > 8 {
		return
	}
	if target := m.target(c, e); target != nil {
		consumed[target.key] = true
		return
	}
	switch x := e.(type) {
	case *syntax.Binary:
		if x.Op.Kind == syntax.TDot {
			regexConsumedDepth(m, c, x.Left, consumed, depth+1)
			regexConsumedDepth(m, c, x.Right, consumed, depth+1)
		}
	case *syntax.Ternary:
		regexConsumedDepth(m, c, x.Then, consumed, depth+1)
		regexConsumedDepth(m, c, x.Else, consumed, depth+1)
	case *syntax.Array:
		if len(x.Items) <= 128 {
			for _, item := range x.Items {
				if item != nil && !item.ByRef && !item.Unpack {
					regexConsumedDepth(m, c, item.Value, consumed, depth+1)
				}
			}
		}
	}
}

func regexSinkExprs(e syntax.Expr, keys bool) []syntax.Expr {
	if !keys {
		return []syntax.Expr{e}
	}
	array, ok := e.(*syntax.Array)
	if !ok || len(array.Items) > 128 {
		return nil
	}
	var out []syntax.Expr
	for _, item := range array.Items {
		if item == nil || item.ByRef || item.Unpack {
			return nil
		}
		if item.Key != nil {
			out = append(out, item.Key)
		}
	}
	return out
}

func regexUses(e syntax.Expr, root string) bool {
	if e == nil {
		return false
	}
	if scanRoot(e) == root {
		return true
	}
	if binary, ok := e.(*syntax.Binary); ok && binary.Op.Kind == syntax.TDot {
		return regexUses(binary.Left, root) || regexUses(binary.Right, root)
	}
	if array, ok := e.(*syntax.Array); ok && len(array.Items) <= 128 {
		for _, item := range array.Items {
			if item != nil && !item.ByRef && !item.Unpack && (regexUses(item.Key, root) || regexUses(item.Value, root)) {
				return true
			}
		}
	}
	return false
}

func regexLoop(n, scope syntax.Node) syntax.Node {
	for p := n.Parent(); p != nil && p != scope; p = p.Parent() {
		switch p.(type) {
		case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
			return p
		}
	}
	return nil
}

func regexString(e syntax.Expr) (string, bool) {
	lit, ok := syntax.UnwrapParens(e).(*syntax.Literal)
	if !ok {
		return "", false
	}
	return syntax.LiteralStringValue(lit)
}

func regexAdjacent(e syntax.Expr) bool {
	dot, ok := e.(*syntax.Binary)
	if !ok || dot.Op.Kind != syntax.TDot {
		return false
	}
	left, lok := regexString(dot.Left)
	right, rok := regexString(dot.Right)
	return lok && rok && strings.Contains(left+right, ".*.*")
}

func regexReset(m *scanModel, scope *regexScope, a *syntax.Assign, sink syntax.Expr, root string) bool {
	for _, write := range scope.appends {
		if write.ByRef && (scanRoot(write.Var) == root || regexUses(write.Value, root)) {
			return true
		}
		if write.Span().Start > a.Span().End && write.Span().End < sink.Span().Start && scanRoot(write.Var) == root && write.Op.Kind == syntax.TEqual && !regexUses(write.Value, root) {
			if call, ok := write.Value.(*syntax.FuncCall); !ok || !m.builtin(scope.call, call, "substr_replace") || len(scanArgs(call.Args)) != 4 || !scanZero(scanArgs(call.Args)[3]) || regexLoop(a, scope.node) == nil || !regexUsesCallArg(call, root) {
				return true
			}
		}
	}
	return false
}

func regexUsesCallArg(call *syntax.FuncCall, root string) bool {
	for _, arg := range scanArgs(call.Args) {
		if regexUses(arg, root) {
			return true
		}
	}
	return false
}

func regexMandatorySeparator(scope *regexScope, a *syntax.Assign, loop syntax.Node, root string) bool {
	for _, write := range scope.appends {
		if write != a && scanRoot(write.Var) == root && write.Op.Kind == syntax.TEqual && regexContains(loop, write.Span()) {
			if dot, ok := write.Value.(*syntax.Binary); !ok || dot.Op.Kind != syntax.TDot || scanRoot(dot.Left) != root {
				return true
			}
		}
		if write == a || scanRoot(write.Var) != root || write.Op.Kind != syntax.TConcatEqual || !regexContains(loop, write.Span()) {
			continue
		}
		value, ok := regexString(write.Value)
		if !ok || value == "" || strings.Contains(value, ".*") {
			continue
		}
		conditional := false
		for parent := write.Parent(); parent != nil && parent != loop; parent = parent.Parent() {
			switch parent.(type) {
			case *syntax.If, *syntax.ElseIf, *syntax.Else:
				conditional = true
			}
		}
		if !conditional {
			return true
		}
	}
	return false
}
