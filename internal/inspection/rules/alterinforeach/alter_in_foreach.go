package alterinforeach

import (
	"slices"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// alterInForeach reports by-reference foreach values left alive after the
// loop, pointless unsets of non-reference values and (opt-in) write-backs
// through the key.
type alterInForeach struct{}

func (alterInForeach) ID() string { return "AlterInForeach" }
func (alterInForeach) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KForeach, syntax.KAssign}
}

func (r alterInForeach) Check(ctx *analysis.Context, n syntax.Node) {
	switch n := n.(type) {
	case *syntax.Foreach:
		name, ok := astquery.PlainVariableName(n.Value)
		if !ok {
			return // destructuring value (spec Divergences)
		}
		if n.ByRef {
			r.checkByRef(ctx, n, name)
		} else {
			r.checkUnset(ctx, n, name)
		}
	case *syntax.Assign:
		if ctx.Bool("SUGGEST_USING_VALUE_BY_REF") {
			r.checkWriteBack(ctx, n)
		}
	}
}

// checkByRef implements part A (D1-D3).
func (alterInForeach) checkByRef(ctx *analysis.Context, f *syntax.Foreach, name string) {
	if b, ok := f.Body.(*syntax.Block); ok && len(b.Stmts) == 0 && !touchedLater(ctx.File, f, name) { // E8
		return
	}
	// D3a: an outer loop that leaves the variable to the inner one may
	// release it instead.
	for loop := syntax.Node(f); loop != nil; loop = outerLoopLeaving(loop, name) {
		if releasedAfter(ctx.File, loop, name) {
			return
		}
	}
	ctx.ReportNode(f.Value, "Unset '$"+name+"' right after the loop: it is still a reference to the last element.")
}

// touchedLater reports whether name (or a variable-variable) appears after
// loop in its function, or before it inside a loop that encloses it and may
// come back to it (E8).
func touchedLater(file *syntax.File, loop *syntax.Foreach, name string) bool {
	var scope syntax.Node = file
	from := loop.Span()
	for a := loop.Parent(); a != nil; a = a.Parent() {
		if syntax.IsFuncLike(a) {
			scope = a
			break
		}
		switch a.(type) {
		case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
			from.Start = a.Span().Start
		}
	}
	found := false
	syntax.Inspect(scope, func(x syntax.Node) bool {
		s := x.Span()
		if v, ok := x.(*syntax.Variable); ok && (v.NameExpr != nil || v.Name == name) &&
			(s.Start >= from.Start && s.Start < loop.Span().Start || s.Start >= from.End) {
			found = true
		}
		return !found
	})
	return found
}

// releasedAfter reports whether the follower of loop ends the reference
// held in name (D3).
func releasedAfter(f *syntax.File, loop syntax.Node, name string) bool {
	switch nx := byRefFollower(f, loop).(type) { // D2
	case nil, *syntax.Return:
		return true
	case *syntax.ExprStmt:
		_, ok := nx.Expr.(*syntax.Throw)
		return ok || takesReference(nx, name)
	case *syntax.Unset:
		for _, v := range nx.Vars {
			if vn, ok := astquery.PlainVariableName(v); ok && vn == name {
				return true
			}
		}
	}
	return false
}

// takesReference reports whether the statement binds a new reference to
// the variable (`$list[] = &$v;`, `$all = [&$v];`): it uses the reference
// the loop left on purpose (custos).
func takesReference(st syntax.Stmt, name string) bool {
	found := false
	syntax.Inspect(st, func(n syntax.Node) bool {
		var target syntax.Expr
		switch x := n.(type) {
		case *syntax.Closure, *syntax.ArrowFunction:
			return false
		case *syntax.Assign:
			if x.ByRef {
				target = x.Value
			}
		case *syntax.ArrayItem:
			if x.ByRef {
				target = x.Value
			}
		}
		if vn, ok := astquery.PlainVariableName(target); ok && vn == name {
			found = true
		}
		return !found
	})
	return found
}

// outerLoopLeaving returns the loop enclosing loop when it mentions name
// nowhere outside loop, nil otherwise.
func outerLoopLeaving(loop syntax.Node, name string) syntax.Node {
	outer := enclosingBreakable(loop, false)
	if outer == nil {
		return nil
	}
	mentioned := false
	syntax.Inspect(outer, func(n syntax.Node) bool {
		if n == loop || mentioned {
			return false
		}
		if v, ok := n.(*syntax.Variable); ok && v.Name == name {
			mentioned = true
		}
		return true
	})
	if mentioned {
		return nil
	}
	return outer
}

// checkUnset implements part B (D4-D6).
func (alterInForeach) checkUnset(ctx *analysis.Context, f *syntax.Foreach, name string) {
	if syntax.EnclosingVariableScopeIn(ctx.File, f) == nil { // E5: at file scope the unset keeps the global scope clean
		return
	}
	cur := f
	next := followerKeepingDocs(ctx.File, cur) // D5
	for {
		if _, isUnset := next.(*syntax.Unset); isUnset {
			break
		}
		blk, ok := cur.Parent().(*syntax.Block)
		if !ok {
			return
		}
		outer, ok := blk.Parent().(*syntax.Foreach)
		if !ok || outer.Body != syntax.Stmt(blk) {
			return
		}
		cur = outer
		next = followerKeepingDocs(ctx.File, cur)
	}
	u := next.(*syntax.Unset) // D6
	for _, v := range u.Vars {
		if vn, ok := astquery.PlainVariableName(v); ok && vn == name {
			if boundByReference(syntax.EnclosingVariableScopeIn(ctx.File, f), name, u) {
				return // E6: the unset releases a reference made elsewhere
			}
			ctx.ReportSeverity(v.Span(), diagnostic.SeverityInfo, "'$"+name+"' is not a reference here; unsetting it is unnecessary.")
		}
	}
}

// checkWriteBack implements part C (D7-D8).
func (alterInForeach) checkWriteBack(ctx *analysis.Context, a *syntax.Assign) {
	dim, ok := a.Var.(*syntax.ArrayDimFetch)
	if !ok || dim.Dim == nil {
		return
	}
	key, ok := astquery.PlainVariableName(dim.Dim)
	if !ok {
		return
	}
	for p := a.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		f, ok := p.(*syntax.Foreach)
		if !ok || f.Key == nil || f.Expr == nil {
			continue
		}
		value, ok := astquery.PlainVariableName(f.Value)
		if !ok {
			continue
		}
		if k, ok := astquery.PlainVariableName(f.Key); ok && k == key && astquery.EquivalentFoldNames(ctx.File, f.Expr, dim.Var) {
			if f.ByRef {
				return // already by reference (D8)
			}
			ctx.ReportSeverity(dim.Span(), diagnostic.SeverityInfo, "Iterate '$"+value+"' by reference and assign to it directly instead of writing through the key.")
			return
		}
	}
}

// nextSibling returns the child of n's parent (or the file's top-level
// statement) following n, in source order.
func nextSibling(f *syntax.File, n syntax.Node) syntax.Node {
	if _, root := n.(*syntax.File); root {
		return nil
	}
	parent := n.Parent()
	list, isList := f.Stmts, parent == nil
	if !isList {
		list, isList = syntax.StmtListOf(parent)
	}
	if isList {
		// Statements close a block's children: index lookup instead of a
		// scan (quadratic on long statement lists). n is always one of the
		// list's statements here (callers pass statements and clauses).
		i := syntax.StmtIndex(list, n)
		for _, s := range list[i+1:] {
			if s != nil {
				return s
			}
		}
		return nil
	}
	var next syntax.Node
	found := false
	syntax.Children(parent, func(c syntax.Node) {
		if next != nil {
			return
		}
		if found {
			next = c
		} else if c == n {
			found = true
		}
	})
	return next
}

// statementFollower is nextSibling for part A, where empty statements are
// skipped and an elseif/else clause following a branch body is not a
// follower: control continues after the whole if statement, so the climb
// goes on from there (D2).
func statementFollower(f *syntax.File, n syntax.Node) syntax.Node {
	next := nextSibling(f, n)
	for {
		if _, empty := next.(*syntax.Nop); !empty {
			break
		}
		next = nextSibling(f, next)
	}
	switch next.(type) {
	case *syntax.ElseIf, *syntax.Else:
		return nil
	}
	return next
}

// byRefFollower returns the statement control reaches after the by-reference
// loop n (D2): the next statement, climbing out of enclosing constructs up
// to the function boundary, and looking through a plain `break;` to what
// follows the loop or switch it leaves.
func byRefFollower(f *syntax.File, n syntax.Node) syntax.Node {
	for {
		next := statementFollower(f, n)
		for p := n.Parent(); next == nil && p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
			if _, isBlock := p.(*syntax.Block); !isBlock {
				next = statementFollower(f, p)
			}
		}
		br, ok := next.(*syntax.Break)
		if !ok || br.Num != nil {
			return next
		}
		left := enclosingBreakable(br, true)
		if left == nil {
			return next // stray break outside any loop or switch
		}
		n = left
	}
}

// enclosingBreakable returns the nearest loop (or, with switches set, loop
// or switch) around n within its function, nil when there is none.
func enclosingBreakable(n syntax.Node, switches bool) syntax.Node {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
			return p
		case *syntax.Switch:
			if switches {
				return p
			}
		}
	}
	return nil
}

// boundByReference reports whether the variable name can be a reference
// when the unset u runs, for a reason other than the loop under inspection
// (E6): a by-reference parameter or closure use, `global`/`static`, a
// reference assignment, a by-reference array item or another foreach
// binding it by reference. Only bindings written before u count, unless u
// sits in a loop (a later binding then precedes it on the next iteration).
func boundByReference(fn syntax.Node, name string, u *syntax.Unset) bool {
	limit := u.Span().Start
	if enclosingBreakable(u, false) != nil {
		limit = fn.Span().End
	}
	named := func(e syntax.Node) bool {
		vn, ok := astquery.PlainVariableName(e)
		return ok && vn == name
	}
	namedVar := func(v *syntax.Variable) bool { return v != nil && v.Name == name }
	found := false
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if found || n.Span().Start >= limit {
			return false
		}
		switch x := n.(type) {
		case *syntax.Param:
			found = x.ByRef && namedVar(x.Var)
		case *syntax.ClosureUse:
			found = x.ByRef && namedVar(x.Var)
		case *syntax.Global:
			found = slices.ContainsFunc(x.Vars, func(e syntax.Expr) bool { return named(e) })
		case *syntax.StaticVar:
			found = namedVar(x.Var)
		case *syntax.Assign:
			found = x.ByRef && (named(x.Var) || named(x.Value))
		case *syntax.ArrayItem:
			found = x.ByRef && named(x.Value)
		case *syntax.Foreach:
			found = x.ByRef && named(x.Value)
		case *syntax.Closure:
			if n != fn { // nested closure: only its by-reference uses touch this scope
				found = slices.ContainsFunc(x.Uses, func(c *syntax.ClosureUse) bool { return c.ByRef && namedVar(c.Var) })
				return false
			}
		case *syntax.Function, *syntax.Method, *syntax.ArrowFunction:
			return n == fn
		}
		return true
	})
	return found
}

// followerKeepingDocs is nextSibling for part B, where a doc comment between
// the loop and the next node is itself the follower; it is then represented
// by n (any non-unset node will do).
func followerKeepingDocs(f *syntax.File, n syntax.Node) syntax.Node {
	next := nextSibling(f, n)
	if next == nil {
		return nil
	}
	gap := syntax.Span{Start: n.Span().End, End: next.Span().Start}
	if _, ok := astquery.FindToken(f, gap, syntax.TDocComment); ok {
		return n
	}
	return next
}
