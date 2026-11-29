package complexity

import (
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// consumerNonempty certifies byte growth without treating arbitrary casts or
// arrays as native string fragments.
func (g *growthModel) consumerNonempty(c *scanCallable, a *syntax.Assign) bool {
	if growNonempty(a) {
		return true
	}
	if a.ByRef || a.Op.Kind != syntax.TConcatEqual {
		return false
	}
	if g.consumerByte(c, a.Value, a) {
		return true
	}
	root := scanRoot(a.Value)
	return root != "" && g.fragmentString(c, a.Value, a) && growthNonemptyGuard(c, a, root)
}

func (g *growthModel) fragmentString(c *scanCallable, e syntax.Expr, at syntax.Node) bool {
	if _, ok := growthLiteralString(e); ok {
		return true
	}
	root := scanRoot(e)
	if variable, ok := e.(*syntax.Variable); !ok || variable.NameExpr != nil || root == "" {
		return false
	}
	known := false
	for _, param := range c.params {
		if param.Var != nil && !param.ByRef && "$"+param.Var.Name == root {
			if typ, ok := param.Type.(*syntax.Name); ok && typ.Value == "string" {
				known = true
			}
		}
	}
	var latest *syntax.Assign
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		g.budget--
		if g.budget < 0 {
			return false
		}
		if n != c.body {
			switch n.(type) {
			case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction:
				return false
			}
		}
		if a, ok := n.(*syntax.Assign); ok && scanRoot(a.Var) == root && a.Span().End < at.Span().Start {
			if latest == nil || a.Span().End > latest.Span().End {
				latest = a
			}
		}
		return true
	})
	if latest != nil {
		_, known = growthLiteralString(latest.Value)
		known = known && !latest.ByRef && latest.Op.Kind == syntax.TEqual && growthDominates(latest, at, nil)
	}
	if !known {
		for parent := at.Parent(); parent != nil && parent != c.body; parent = parent.Parent() {
			if branch, ok := parent.(*syntax.If); ok && growthContains(branch.Body, at.Span()) && g.fragmentTypeGuard(c, branch.Cond, root) {
				known = true
			}
		}
	}
	return known && g.budget >= 0 && g.fragmentBindingStable(c, root, at, latest)
}

func (g *growthModel) fragmentTypeGuard(c *scanCallable, e syntax.Expr, root string) bool {
	e = syntax.UnwrapParens(e)
	if binary, ok := e.(*syntax.Binary); ok && binary.Op.Kind == syntax.TBooleanAnd {
		return g.fragmentTypeGuard(c, binary.Left, root) || g.fragmentTypeGuard(c, binary.Right, root)
	}
	call, ok := e.(*syntax.FuncCall)
	if !ok || !g.scan.builtin(c, call, "is_string") {
		return false
	}
	args := scanArgs(call.Args)
	return len(args) == 1 && scanRoot(args[0]) == root
}

func (g *growthModel) consumerByte(c *scanCallable, e syntax.Expr, at syntax.Node) bool {
	for parent := at.Parent(); parent != nil && parent != c.body; parent = parent.Parent() {
		switch loop := parent.(type) {
		case *syntax.Foreach:
			if loop.ByRef || scanRoot(loop.Value) != scanRoot(e) || scanRoot(e) == "" {
				continue
			}
			call, ok := loop.Expr.(*syntax.FuncCall)
			if !ok || !g.scan.php.AtLeast(phpversion.PHP82) || !g.scan.builtin(c, call, "str_split") {
				continue
			}
			args := scanArgs(call.Args)
			if len(args) == 1 && g.fragmentString(c, args[0], at) && g.fragmentBindingStable(c, scanRoot(e), at, nil) {
				return true
			}
		case *syntax.For:
			dim, ok := e.(*syntax.ArrayDimFetch)
			if !ok || dim.Curly || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
				continue
			}
			root := scanRoot(dim.Var)
			counter := scanRoot(dim.Dim)
			if root == "" || counter == "" || !g.fragmentString(c, dim.Var, at) {
				continue
			}
			init, ok := loop.Init[0].(*syntax.Assign)
			if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || scanRoot(init.Var) != counter || !scanZero(init.Value) {
				continue
			}
			cond, ok := loop.Cond[0].(*syntax.Binary)
			if !ok || cond.Op.Kind != syntax.TLess || scanRoot(cond.Left) != counter {
				continue
			}
			call, ok := cond.Right.(*syntax.FuncCall)
			if !ok || !g.scan.builtin(c, call, "strlen") {
				continue
			}
			args := scanArgs(call.Args)
			if len(args) != 1 || scanRoot(args[0]) != root {
				continue
			}
			step, ok := loop.Loop[0].(*syntax.IncDec)
			if !ok || step.Op.Kind != syntax.TInc || scanRoot(step.Var) != counter {
				continue
			}
			stable := true
			syntax.Inspect(loop.Body, func(node syntax.Node) bool {
				g.budget--
				if g.budget < 0 {
					stable = false
					return false
				}
				switch x := node.(type) {
				case *syntax.Assign:
					if scanRoot(x.Var) == root || scanRoot(x.Var) == counter || x.ByRef {
						stable = false
					}
				case *syntax.IncDec:
					if scanRoot(x.Var) == root || scanRoot(x.Var) == counter {
						stable = false
					}
				}
				return stable
			})
			if stable {
				return true
			}
		}
	}
	return false
}

func (g *growthModel) fragmentBindingStable(c *scanCallable, root string, at syntax.Node, definition *syntax.Assign) bool {
	loop := regexLoop(at, c.body)
	stable := true
	syntax.Inspect(c.body, func(n syntax.Node) bool {
		g.budget--
		if g.budget < 0 {
			stable = false
			return false
		}
		if n != c.body {
			switch nested := n.(type) {
			case *syntax.Closure:
				for _, capture := range nested.Uses {
					if capture.ByRef && capture.Var != nil && "$"+capture.Var.Name == root {
						stable = false
					}
				}
				return false
			case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
				return false
			}
		}
		relevant := n.Span().Start < at.Span().Start || (loop != nil && growthContains(loop, n.Span()))
		if !relevant {
			return false
		}
		switch x := n.(type) {
		case *syntax.Assign:
			if x.ByRef && (growBase(x.Var) == root || growBase(x.Value) == root) {
				stable = false
			}
			if scanRoot(x.Var) == root && (x != definition || (loop != nil && growthContains(loop, x.Span()))) {
				if (loop != nil && growthContains(loop, x.Span())) || definition == nil || x.Span().End > definition.Span().End {
					stable = false
				}
			}
		case *syntax.IncDec:
			if scanRoot(x.Var) == root {
				stable = false
			}
		case *syntax.Unset:
			for _, v := range x.Vars {
				if growBase(v) == root {
					stable = false
				}
			}
		case *syntax.Global, *syntax.Eval, *syntax.Include:
			stable = false
		}
		if e, ok := n.(syntax.Expr); ok {
			if call, ok := e.(*syntax.FuncCall); ok && g.scan.builtin(c, call, "extract") {
				stable = false
			}
			args := scanCallArgs(e)
			for i, arg := range args {
				if growBase(arg) != root {
					continue
				}
				safe := false
				if target := g.target(c, e); target != nil && i < len(target.params) && !target.params[i].ByRef {
					safe = true
				}
				if call, ok := e.(*syntax.FuncCall); ok {
					for _, name := range []string{"strlen", "is_string", "is_int", "str_contains", "strpos", "stripos", "substr_count", "str_split"} {
						safe = safe || g.scan.builtin(c, call, name)
					}
				}
				if !safe {
					stable = false
				}
			}
		}
		return stable
	})
	return stable && g.budget >= 0
}
