package complexity

import (
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const (
	GrowingStringRescan         ScanKind = "GrowingStringRescan"
	GrowingCollectionProjection ScanKind = "GrowingCollectionProjection"
)

func (g *growthModel) checkStringProjection(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) {
	if call, ok := n.(*syntax.FuncCall); ok {
		args := scanArgs(call.Args)
		for _, name := range []string{"str_contains", "strpos", "stripos", "substr_count"} {
			if name == "str_contains" && !g.scan.php.AtLeast(phpversion.PHP80) {
				continue
			}
			if len(args) == 2 && g.scan.builtin(c, call, name) && g.stableConsumerNeedle(c, args[1], s, loop, n) {
				g.processConsumer(c, n, g.value(c, args[0], s), loop, publish, GrowingStringRescan, name)
			}
		}
		if len(args) == 1 && g.scan.builtin(c, call, "count") {
			if projection, ok := args[0].(*syntax.FuncCall); ok {
				g.checkProjection(c, n, projection, s, loop, publish, false)
			}
		}
	}
	if access, ok := n.(*syntax.ArrayDimFetch); ok && !access.Curly && scanZero(access.Dim) {
		if projection, ok := access.Var.(*syntax.FuncCall); ok {
			g.checkProjection(c, n, projection, s, loop, publish, true)
		}
	}
}

func (g *growthModel) checkProjection(c *scanCallable, n syntax.Node, call *syntax.FuncCall, s growthState, loop syntax.Node, publish, indexed bool) {
	args := scanArgs(call.Args)
	if len(args) != 1 {
		return
	}
	for _, name := range []string{"array_keys", "array_values", "array_reverse"} {
		if name == "array_reverse" && !indexed {
			continue
		}
		if g.scan.builtin(c, call, name) {
			g.processConsumer(c, n, g.value(c, args[0], s), loop, publish, GrowingCollectionProjection, name)
		}
	}
}

func (g *growthModel) stableConsumerNeedle(c *scanCallable, e syntax.Expr, s growthState, loop, n syntax.Node) bool {
	if lit, ok := syntax.UnwrapParens(e).(*syntax.Literal); ok {
		value, ok := syntax.LiteralStringValue(lit)
		return ok && value != ""
	}
	root := scanRoot(e)
	if variable, ok := e.(*syntax.Variable); !ok || variable.NameExpr != nil || root == "" {
		return false
	}
	parts := g.value(c, e, s)
	native := false
	for _, part := range parts {
		native = native || part.stringOnly && !part.conditional && part.location == ""
	}
	if !native {
		return false
	}
	stable := true
	if loop != nil {
		syntax.Inspect(loop, func(node syntax.Node) bool {
			g.budget--
			if g.budget < 0 {
				return false
			}
			switch x := node.(type) {
			case *syntax.Assign:
				if scanRoot(x.Var) == root || x.ByRef {
					stable = false
				}
			case *syntax.IncDec:
				if scanRoot(x.Var) == root {
					stable = false
				}
			case *syntax.Unset:
				for _, v := range x.Vars {
					if scanRoot(v) == root {
						stable = false
					}
				}
			}
			return stable
		})
	}
	if !stable || g.budget < 0 {
		return false
	}
	// A literal dominating definition establishes both byte type and nonemptiness.
	var definition *syntax.Assign
	syntax.Inspect(c.body, func(node syntax.Node) bool {
		g.budget--
		if g.budget < 0 {
			return false
		}
		if node != c.body {
			switch node.(type) {
			case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
				return false
			}
		}
		if a, ok := node.(*syntax.Assign); ok && a.Span().End < n.Span().Start && scanRoot(a.Var) == root {
			if definition == nil || a.Span().End > definition.Span().End {
				definition = a
			}
		}
		return true
	})
	if g.budget < 0 || !g.fragmentBindingStable(c, root, n, definition) {
		return false
	}
	if definition != nil && !definition.ByRef && definition.Op.Kind == syntax.TEqual {
		if value, ok := growthLiteralString(definition.Value); ok && value != "" && growthDominates(definition, n, loop) {
			return true
		}
	}
	if loop == nil {
		return false
	}
	return growthNonemptyGuard(c, n, root)
}

func growthDominates(definition, n, loop syntax.Node) bool {
	for p := definition.Parent(); p != nil; p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
			if !growthContains(p, n.Span()) {
				return false
			}
		}
		if p == loop {
			return false
		}
	}
	return true
}

func growthNonemptyGuard(c *scanCallable, n syntax.Node, root string) bool {
	for parent := n.Parent(); parent != nil && parent != c.body; parent = parent.Parent() {
		if branch, ok := parent.(*syntax.If); ok && growthContains(branch.Body, n.Span()) && growthExcludesEmpty(branch.Cond, root) {
			return true
		}
	}
	return false
}

func growthExcludesEmpty(e syntax.Expr, root string) bool {
	e = syntax.UnwrapParens(e)
	binary, ok := e.(*syntax.Binary)
	if !ok {
		return false
	}
	if binary.Op.Kind == syntax.TBooleanAnd {
		return growthExcludesEmpty(binary.Left, root) || growthExcludesEmpty(binary.Right, root)
	}
	if binary.Op.Kind != syntax.TIsNotIdentical {
		return false
	}
	left, right := binary.Left, binary.Right
	if scanRoot(right) == root {
		left, right = right, left
	}
	value, ok := growthLiteralString(right)
	return scanRoot(left) == root && ok && value == ""
}

func growthLiteralString(e syntax.Expr) (string, bool) {
	literal, ok := syntax.UnwrapParens(e).(*syntax.Literal)
	if !ok {
		return "", false
	}
	return syntax.LiteralStringValue(literal)
}

func growthContains(n syntax.Node, span syntax.Span) bool {
	return n != nil && n.Span().Start <= span.Start && n.Span().End >= span.End
}

// readOnlyConsumer preserves facts only when native argument types prevent
// user-defined conversion effects.
func (g *growthModel) readOnlyConsumer(c *scanCallable, e syntax.Expr, s growthState) bool {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return false
	}
	args := scanArgs(call.Args)
	if len(args) == 1 && g.scan.builtin(c, call, "is_string") {
		return true
	}
	arrays := false
	stringsOnly := false
	for _, name := range []string{"array_keys", "array_values", "array_reverse"} {
		arrays = arrays || (len(args) == 1 && g.scan.builtin(c, call, name))
	}
	for _, name := range []string{"str_contains", "strpos", "stripos", "substr_count"} {
		if name == "str_contains" && !g.scan.php.AtLeast(phpversion.PHP80) {
			continue
		}
		stringsOnly = stringsOnly || (len(args) == 2 && g.scan.builtin(c, call, name))
	}
	stringsOnly = stringsOnly || (len(args) == 1 && g.scan.builtin(c, call, "str_split"))
	if !arrays && !stringsOnly {
		return false
	}
	for _, arg := range args {
		parts := g.value(c, arg, s)
		if len(parts) == 0 {
			return false
		}
		for _, part := range parts {
			if part.conditional || part.location != "" || (arrays && !part.arrayOnly) || (stringsOnly && !part.stringOnly) {
				return false
			}
		}
	}
	return true
}
