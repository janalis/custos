package infer

import (
	"slices"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
)

// NarrowedMember narrows seed, a type assumed for the property, static
// property or element read x (named by a literal or a local key), by the conditions guarding x, as
// TypeOf narrows such a read whose declared type is known: what a guard
// proves of a value its declaration says nothing about (a result stored in
// an untyped property). Writes to x, its object or its array between a
// condition and x end what the condition proves; a write of an unknown
// value keeps the assumed type. Plain variables, whose
// narrowing starts after their reaching definitions, and other expressions
// return seed.
func (e *Env) NarrowedMember(x syntax.Expr, seed types.Type) types.Type {
	x = syntax.UnwrapParens(x)
	key := narrowKey(x)
	if !isPropKey(key) && !isDimKey(key) {
		return seed
	}
	e.seedUse = x
	defer func() { e.seedUse = nil }()
	return e.narrowExpr(seed, x, key, syntax.EnclosingVariableScopeIn(e.File, x))
}

// NarrowedMemberAt narrows seed, a type assumed for member or element x
// (named by a literal or a local key), by the conditions guarding at, a place of the same scope that
// need not read it (x only names the member: any read of it will do).
// Unknown for anything else.
func (e *Env) NarrowedMemberAt(x, at syntax.Expr, seed types.Type) types.Type {
	key := narrowKey(syntax.UnwrapParens(x))
	scope := syntax.EnclosingVariableScopeIn(e.File, at)
	if !isPropKey(key) && !isDimKey(key) || syntax.EnclosingVariableScopeIn(e.File, x) != scope {
		return types.Unknown
	}
	e.seedUse = at
	defer func() { e.seedUse = nil }()
	return e.narrowExpr(seed, at, key, scope)
}

// NarrowedFrom narrows seed, a type assumed for read x whatever its
// declaration says, by the conditions guarding x: for a plain local, the
// conditions written after the definitions reaching it (values carried
// around a loop are narrowed from the start of that loop); for a member or
// an element named by a literal or a local key, as NarrowedMember. A local that something else may
// rewrite (a reference, a dynamic write) is unknown; other expressions
// return seed.
func (e *Env) NarrowedFrom(x syntax.Expr, seed types.Type) types.Type {
	v, ok := syntax.UnwrapParens(x).(*syntax.Variable)
	if !ok {
		return e.NarrowedMember(x, seed)
	}
	if v.Name == "" || v.NameExpr != nil || v.Name == "this" {
		return seed
	}
	scope := syntax.EnclosingVariableScopeIn(e.File, v)
	t := e.narrowedVar(v.Name, v, scope, seed)
	if t.IsUnknown() {
		return t
	}
	// `$tag = $_POST['tag']; if (strlen($_POST['tag']) !== 16) { … }`: the
	// source, unchanged since the copy, was tested; so along a chain of
	// copies (`$t = $s; $u = $t;`).
	read := v
	for range maxHolderHops {
		src, a := e.copiedFrom(read, v, scope)
		if src == "" {
			break
		}
		st := e.narrowExprAfter(seed, v, src, scope, a.Span().End)
		t = e.assertIs(t, st).IntsAlso(st).LengthsAlso(st)
		next, ok := syntax.UnwrapParens(a.Value).(*syntax.Variable)
		if !ok {
			break
		}
		read = next
	}
	return t
}

// NarrowedVarAt narrows seed, a type assumed for local name, by the
// conditions guarding expression at, a place that need not read it: what
// the tests of the value reaching at prove (a parse offset compared with a
// length before the parsed value is used).
func (e *Env) NarrowedVarAt(name string, at syntax.Expr, seed types.Type) types.Type {
	if name == "" || name == "this" {
		return types.Unknown
	}
	return e.narrowedVar(name, at, syntax.EnclosingVariableScopeIn(e.File, at), seed)
}

// narrowedVar narrows seed for local name at use by the conditions after
// the definitions reaching use (from the loop start for values carried
// around a loop); unknown where a dynamic write may have replaced it.
func (e *Env) narrowedVar(name string, use syntax.Expr, scope syntax.Node, seed types.Type) types.Type {
	sv := e.scopeVars(scope)
	defs := sv.defs[name]
	if len(defs) > maxVarDefs {
		return types.Unknown
	}
	fwd, back, _ := e.reaching(defs, use, scope)
	if e.clobbered(sv, fwd, back, use, scope) {
		return types.Unknown
	}
	after, backAfter, forward, carried := uint32(0), uint32(0), len(fwd) == 0, false
	for _, d := range fwd {
		if e.forStep(d, use, scope) {
			backAfter, carried = max(backAfter, loopAround(d, use, scope)), true
			continue
		}
		after, forward = max(after, d.pos, d.end), true
	}
	for _, d := range back {
		backAfter, carried = max(backAfter, loopAround(d, use, scope)), true
	}
	var parts []types.Type
	if forward {
		parts = append(parts, e.narrowExprAfter(seed, use, name, scope, after))
	}
	if carried {
		parts = append(parts, e.narrowExprAfter(seed, use, name, scope, backAfter))
	}
	return types.Union(parts...)
}

// copiedFrom returns the narrowing key of what read copies (a local, a
// member or an element named by a literal or a local key), with the plain
// assignment making the copy, when that assignment is the only definition
// reaching read and the source cannot have changed between it and use:
// tests of the source made after the copy apply to use.
func (e *Env) copiedFrom(read *syntax.Variable, use syntax.Expr, scope syntax.Node) (string, *syntax.Assign) {
	a := e.onlyAssign(read.Name, read, scope)
	if a == nil {
		return "", nil
	}
	src := narrowKey(syntax.UnwrapParens(a.Value))
	from := a.Span().End
	if src == "" || src == read.Name || e.factBroken(scope, src, from, use) {
		return "", nil
	}
	if !isPropKey(src) && !isDimKey(src) && e.brokenBy(scope, from, use, e.mutations(scope, src)) {
		return "", nil // the local was written since
	}
	return src, a
}

// narrowKey identifies an expression whose type guards can refine: a
// variable by its name, `$this->prop` as "this->prop", and an element with
// a literal key of either (`$a['k']`, nested up to maxDimDepth levels:
// `$a['k']['l']`) as dimKey(base, key) ("" otherwise).
func narrowKey(x syntax.Expr) string {
	switch n := x.(type) {
	case *syntax.Variable:
		if n.NameExpr == nil {
			return n.Name
		}
	case *syntax.PropertyFetch:
		// `$this->p`, `$v->p` on a plain variable and chains of them
		// (`$param->var->name`); their facts also end when the variable or
		// a property along the chain changes (see propBase, condAt).
		id, ok := n.Name.(*syntax.Identifier)
		if !ok {
			return ""
		}
		switch b := syntax.UnwrapParens(n.Var).(type) {
		case *syntax.Variable:
			if b.Name != "" && b.NameExpr == nil {
				return b.Name + "->" + id.Value
			}
		case *syntax.PropertyFetch:
			if base := narrowKey(b); base != "" && !isDimKey(base) && !strings.Contains(base, "::") {
				return base + "->" + id.Value
			}
		}
	case *syntax.StaticPropertyFetch:
		// `self::$p`, `static::$p` (the same property in practice) and
		// `Name::$p`, by the class as written.
		nm, ok := n.Class.(*syntax.Name)
		v, ok2 := n.Name.(*syntax.Variable)
		if !ok || !ok2 || v.NameExpr != nil || v.Name == "" {
			return ""
		}
		cls := strings.ToLower(strings.TrimPrefix(nm.Value, `\`))
		if cls == "static" {
			cls = "self"
		}
		return cls + "::" + v.Name
	case *syntax.ArrayDimFetch:
		if n.Dim == nil {
			return ""
		}
		return elemKey(narrowKey(n.Var), n)
	}
	return ""
}

// elemKey is the narrowKey of element n, base the narrowKey of its array
// (n.Var), or "".
func elemKey(base string, n *syntax.ArrayDimFetch) string {
	if base == "" || n.Dim == nil || strings.Count(base, dimSep) >= maxDimDepth-1 {
		return ""
	}
	if k, ok := syntax.LiteralArrayKey(n.Dim); ok {
		return dimKey(base, k)
	}
	if v, ok := syntax.UnwrapParens(n.Dim).(*syntax.Variable); ok && v.Name != "" && v.NameExpr == nil && v.Name != "this" {
		// `$_FILES[$field]`: the element the local names, while neither
		// it nor any element of the array changes (see dimBroken).
		return dimKey(base, varSeg+v.Name)
	}
	return ""
}

// callKeyPrefix starts the narrowing key of one call or comparison node
// (see callKey): the result of that very node, not of the same text
// elsewhere.
const callKeyPrefix = "\x03call "

// callKey is the narrowing key of call (or comparison) c, by its span.
func callKey(c syntax.Expr) string {
	sp := c.Span()
	return callKeyPrefix + strconv.FormatUint(uint64(sp.Start), 10) + " " + strconv.FormatUint(uint64(sp.End), 10)
}

// callMatches reports whether x is the call or comparison whose key is
// name.
func callMatches(x syntax.Expr, name string) bool {
	rest, ok := strings.CutPrefix(name, callKeyPrefix)
	if !ok {
		return false
	}
	c := unsilenced(x) // `@f()` is f()'s result
	switch c.(type) {
	case *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall, *syntax.Binary:
	default:
		return false
	}
	start, end := callKeySpan(rest)
	sp := c.Span()
	return uint64(sp.Start) == start && uint64(sp.End) == end
}

// callKeySpan decodes the offsets of a call key stripped of its prefix.
func callKeySpan(rest string) (start, end uint64) {
	a, b, _ := strings.Cut(rest, " ")
	start, _ = strconv.ParseUint(a, 10, 32)
	end, _ = strconv.ParseUint(b, 10, 32)
	return start, end
}

// CallResultAt types the result of call (or comparison) c as known at
// expression at, a later place of its scope: c's type narrowed by the
// conditions on that very node guarding at, written directly
// (`if (flock($h, LOCK_EX))`, `flock($h, LOCK_EX) or exit;`,
// `if (!@f()) { return; }`), assigned in place (`if ($ok = f())`) or through
// the variable it was stored in, while that assignment is the only one
// reaching at (`$ok = f(); if (!$ok) { … }`). A call that may run again
// before at (inside a loop around both) still counts by its last result.
func (e *Env) CallResultAt(c, at syntax.Expr) types.Type {
	return e.CallResultAsAt(c, at, e.TypeOf(c))
}

// CallResultAsAt is CallResultAt narrowing seed, a type the caller assumes
// for the result (one modeling values the declared type cannot tell
// apart), instead of the call's type.
func (e *Env) CallResultAsAt(c, at syntax.Expr, seed types.Type) types.Type {
	scope := syntax.EnclosingVariableScopeIn(e.File, c)
	if syntax.EnclosingVariableScopeIn(e.File, at) != scope || at.Span().Start < c.Span().End {
		return types.Unknown
	}
	t := e.narrowExprAfter(seed, at, callKey(c), scope, c.Span().End)
	if t.IsUnknown() {
		return t
	}
	for _, a := range e.holdersAt(c, at, scope) {
		// `$ok = f(); if ($ok != true) { return; }`: the tests of a variable
		// holding the result, narrowing the same seed, prove as much of it.
		vt := e.narrowExprAfter(seed, at, a.Var.(*syntax.Variable).Name, scope, a.Span().End)
		if vt.IsUnknown() {
			return vt // an impossible path, or the analysis gave up
		}
		t = e.assertIs(t, vt).IntsAlso(vt)
	}
	return t
}

// maxHolderHops bounds the plain copies followed from a call result to a
// variable holding it (`$s = f(); $t = $s;` is two).
const maxHolderHops = 4

// holdersAt returns, for each local holding the result of call c at at, the
// plain assignment defining it there: its only reaching definition stores c
// (`$ok = f()`, `$ok = @f()`) or a copy of such a local (`$t = $ok`).
func (e *Env) holdersAt(c, at syntax.Expr, scope syntax.Node) []*syntax.Assign {
	sv := e.scopeVars(scope)
	// Candidates first: names assigned c, then names assigned a copy of a
	// candidate, before checking what reaches at.
	names := map[string]bool{}
	for hop := 0; hop <= maxHolderHops; hop++ {
		grew := false
		for name, defs := range sv.defs {
			if names[name] || len(defs) > maxVarDefs {
				continue
			}
			for _, d := range defs {
				if d.asg == nil {
					continue
				}
				v, copied := unsilenced(d.asg.Value).(*syntax.Variable)
				if unsilenced(d.asg.Value) == c || copied && hop > 0 && names[v.Name] {
					names[name], grew = true, true
					break
				}
			}
		}
		if !grew {
			break
		}
	}
	var out []*syntax.Assign
	for name := range names {
		if a := e.onlyAssign(name, at, scope); a != nil && e.holds(a.Value, c, scope, 0) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b *syntax.Assign) int { return int(a.Span().Start) - int(b.Span().Start) })
	return out
}

// unsilenced strips parentheses and `@` from x.
func unsilenced(x syntax.Expr) syntax.Expr {
	x = syntax.UnwrapParens(x)
	for {
		u, silenced := x.(*syntax.Unary)
		if !silenced || u.Op.Kind != syntax.TAt {
			return x
		}
		x = syntax.UnwrapParens(u.Expr)
	}
}

// unsilencedOperands returns the comparison c with the parentheses and `@`
// stripped from its operands: `@$x === null` compares the value of $x.
func unsilencedOperands(c *syntax.Binary) *syntax.Binary {
	l, r := unsilenced(c.Left), unsilenced(c.Right)
	if l == syntax.UnwrapParens(c.Left) && r == syntax.UnwrapParens(c.Right) {
		return c
	}
	copy := *c
	copy.Left, copy.Right = l, r
	return &copy
}

// onlyAssign returns the plain assignment that is the only definition of
// variable name reaching at (nil else).
func (e *Env) onlyAssign(name string, at, scope syntax.Node) *syntax.Assign {
	sv := e.scopeVars(scope)
	defs := sv.defs[name]
	if len(defs) > maxVarDefs {
		return nil
	}
	fwd, back, _ := e.reaching(e.changing(defs), at, scope)
	if len(fwd) != 1 || len(back) != 0 || fwd[0].asg == nil || e.clobbered(sv, fwd, back, at, scope) {
		return nil
	}
	return fwd[0].asg
}

// holds reports whether value is the result of call c: the call itself
// (parenthesised or silenced) or a local holding it where it is read.
func (e *Env) holds(value, c syntax.Expr, scope syntax.Node, hops int) bool {
	switch v := unsilenced(value).(type) {
	case *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall, *syntax.Binary:
		return v == c
	case *syntax.Variable:
		if hops >= maxHolderHops || v.Name == "" || v.NameExpr != nil {
			return false
		}
		a := e.onlyAssign(v.Name, v, scope)
		return a != nil && e.holds(a.Value, c, scope, hops+1)
	}
	return false
}

// isPropKey reports the narrowing key of a property (`$this->p`, a static
// property): any non-builtin call may change it.
func isPropKey(k string) bool { return strings.Contains(k, "->") || strings.Contains(k, "::") }

// propBase returns the variable holding the object of a `$v->p` key (also
// `this`, which never changes itself, for its chains); "" for other keys.
func propBase(k string) string {
	if isDimKey(k) {
		return ""
	}
	if b, _, ok := strings.Cut(k, "->"); ok {
		return b
	}
	return ""
}

// chainBroken reports whether the variable b holding the object of
// property key k, or one of the properties along the chain (`$a->b` for
// `$a->b->c`), was written between from and use.
func (e *Env) chainBroken(scope syntax.Node, k, b string, from uint32, use syntax.Node) bool {
	if e.nonEmptyBroken(scope, b, from, use) {
		return true
	}
	for i := strings.LastIndex(k, "->"); i > len(b); i = strings.LastIndex(k[:i], "->") {
		if e.brokenBy(scope, from, use, e.mutations(scope, k[:i])) {
			return true
		}
	}
	return false
}

// maxDimDepth bounds the literal keys of a narrowed element (`$a['k']['l']`
// is two).
const maxDimDepth = 4

// dimSep separates the base and the key of an element's narrowing key.
const dimSep = "\x01"

// dimKey is the narrowing key of element `key` of base (see narrowKey);
// dimKey(base, "*") collects the writes with a computed key.
func dimKey(base, key string) string { return base + dimSep + key }

// varSeg starts the key segment of an element named by a local variable
// (`$a[$k]`); anyElem collects every element write of an array.
const (
	varSeg  = "\x02"
	anyElem = "\x02*"
)

// dimVars returns the locals naming the elements along key path.
func dimVars(path string) []string {
	var out []string
	for seg := range strings.SplitSeq(path, dimSep) {
		if name, ok := strings.CutPrefix(seg, varSeg); ok {
			out = append(out, name)
		}
	}
	return out
}

func isDimKey(k string) bool { return strings.Contains(k, dimSep) }

// splitDimKey returns the base and key of an element's narrowing key: the
// variable or property, and the literal key path below it (still joined by
// dimSep for a nested element).
func splitDimKey(k string) (base, key string) {
	base, key, _ = strings.Cut(k, dimSep)
	return base, key
}

// narrowExpr refines the type t of occurrence x (identified by key, see
// narrowKey) by the conditions guarding it.
func (e *Env) narrowExpr(t types.Type, x syntax.Expr, key string, scope syntax.Node) types.Type {
	return e.narrowExprAfter(t, x, key, scope, 0)
}

// narrowExprAfter is narrowExpr ignoring the enclosing conditions that end
// before after (the end of the last definition reaching x): a value
// assigned inside `if (null === $x) { $x = f(); }` is not narrowed by that
// condition. scope is syntax.EnclosingVariableScopeIn(e.File, x) (every caller passes it),
// so the walk up to it never crosses another function boundary.
func (e *Env) narrowExprAfter(t types.Type, x syntax.Expr, key string, scope syntax.Node, after uint32) types.Type {
	if t.IsUnknown() {
		// An untyped value is narrowed from mixed; only a concrete result
		// says more than nothing (unknown inside the walk stays an
		// impossible path).
		if r := e.narrowGuarded(types.Mixed, x, key, scope, after); !r.IsUnknown() && !r.Has("mixed") {
			return r
		}
		return t
	}
	return e.narrowGuarded(t, x, key, scope, after)
}

func (e *Env) narrowGuarded(t types.Type, x syntax.Expr, key string, scope syntax.Node, after uint32) types.Type {
	cond := func(use syntax.Expr, scope syntax.Node, t types.Type, c syntax.Expr, key string, truthy bool) types.Type {
		if c.Span().End < after {
			return t
		}
		return e.cond(use, scope, t, c, key, truthy)
	}
	var child syntax.Node = x
	for p := x.Parent(); p != nil && p != scope; child, p = p, p.Parent() {
		if _, top := p.(*syntax.File); top {
			break // child is a top-level statement: see the file's guards below
		}
		switch n := p.(type) {
		case *syntax.Ternary:
			if n.Then != nil && child == syntax.Node(n.Then) {
				t = cond(x, scope, t, n.Cond, key, true)
			} else if child == syntax.Node(n.Else) {
				// Also `c ?: v`: v runs when c is falsy.
				t = cond(x, scope, t, n.Cond, key, false)
			}
		case *syntax.Binary:
			if child == syntax.Node(n.Right) {
				switch n.Op.Kind {
				case syntax.TBooleanAnd, syntax.TAnd:
					t = cond(x, scope, t, n.Left, key, true)
				case syntax.TBooleanOr, syntax.TOr:
					t = cond(x, scope, t, n.Left, key, false)
				}
			}
		case *syntax.If:
			if child == syntax.Node(n.Body) {
				t = cond(x, scope, t, n.Cond, key, true)
			} else if n.Else != nil && child == syntax.Node(n.Else) && len(n.ElseIfs) < maxBranchScan {
				// else: every condition of the chain was false.
				t = cond(x, scope, t, n.Cond, key, false)
				for _, ei := range n.ElseIfs {
					t = cond(x, scope, t, ei.Cond, key, false)
				}
			}
		case *syntax.While:
			if child == syntax.Node(n.Body) {
				t = cond(x, scope, t, n.Cond, key, true)
			}
		case *syntax.For:
			// The last condition expression decides each iteration.
			if child == syntax.Node(n.Body) && len(n.Cond) > 0 {
				t = cond(x, scope, t, n.Cond[len(n.Cond)-1], key, true)
			} else if len(n.Cond) > 0 && e.stepAfterCond(n, child, key, scope) {
				// A step runs after the body, which ran with the condition
				// true and left the variable alone.
				t = cond(x, scope, t, n.Cond[len(n.Cond)-1], key, true)
			}
		case *syntax.ElseIf:
			// Its condition, like its body, runs once the conditions before
			// it in the chain were false.
			ifn := n.Parent().(*syntax.If)
			if i := nodeIndex(ifn.ElseIfs, n); i < len(ifn.ElseIfs) && i < maxBranchScan {
				t = cond(x, scope, t, ifn.Cond, key, false)
				for _, ei := range ifn.ElseIfs[:i] {
					t = cond(x, scope, t, ei.Cond, key, false)
				}
			}
			if child == syntax.Node(n.Body) {
				t = cond(x, scope, t, n.Cond, key, true)
			}
		case *syntax.MatchArm:
			t = e.matchArm(x, scope, t, n, child, key, after)
		case *syntax.Block:
			t = e.guards(x, scope, t, n, n.Stmts, child, key, after)
		case *syntax.Case:
			t = e.guards(x, scope, t, n, n.Stmts, child, key, after)
			if child != syntax.Node(n.Cond) {
				t = e.switchCase(x, scope, t, n, key, after)
			}
		case *syntax.Namespace:
			t = e.guards(x, scope, t, n, n.Stmts, child, key, after)
		}
	}
	if scope == nil {
		t = e.guards(x, scope, t, nil, e.File.Stmts, child, key, after)
	}
	return t
}

// cond applies condition c (evaluated to truthy) to the type t of use. A
// non-empty-array fact it establishes is kept only when no mutation can have
// emptied the array between the condition and use (for `$this->prop`, no
// non-builtin call either).
func (e *Env) cond(use syntax.Expr, scope syntax.Node, t types.Type, c syntax.Expr, key string, truthy bool) types.Type {
	return e.condAt(use, scope, t, c, key, truthy, c.Span().End)
}

func (e *Env) condAt(use syntax.Expr, scope syntax.Node, t types.Type, c syntax.Expr, key string, truthy bool, from uint32) types.Type {
	// A local's write after the condition (an assignment inside assert()
	// too, which may not run) is a definition reaching use: callers skip the
	// conditions written before it (see narrowExprAfter's after).
	r := e.applyCond(t, c, key, truthy)
	if !truthy && !isPropKey(key) && !isDimKey(key) {
		r = e.correlated(r, use, scope, t, c, key, from)
	}
	// Different atoms render differently: only equal atoms need the
	// rendered facts compared.
	if (!slices.Equal(r.Atoms(), t.Atoms()) || r.ShapeString() != t.ShapeString()) && e.factBroken(scope, key, from, use) {
		return t
	}
	if isDimKey(key) {
		return r
	}
	if k, changed := e.applyKeyCond(r, c, key, truthy); changed && !e.nonEmptyBroken(scope, key, from, use) {
		r = k
	}
	if r.IsNonEmptyArray() && !t.IsNonEmptyArray() {
		if e.nonEmptyBroken(scope, key, from, use) {
			r = r.WithNonEmpty(false)
		}
	}
	return r
}

// correlated refines r, what condition c found false (ending at from)
// proves of local key at use, when c is a conjunction of tests all of which
// but one test another local on its own (see soleTest) that the conditions
// guarding use prove true: then the remaining test was false.
// `if ($a === null && $b === null) { return; }` followed by
// `if ($b === null) { … $a … }` leaves $a non-null there, and so does
// `if ($a === null && $b === null && $c === null) { return; }` followed by
// `if ($b === null && $c === null)`. The other locals must not have changed
// between c and use. At most maxCorrelatedTests tests; inside, no further
// correlation is followed. Past that bound the proven Env, whose types
// authorize findings, makes key unknown wherever the correlation could
// have refined it and something on the path tests the other locals (see
// overCorrelated).
func (e *Env) correlated(r types.Type, use syntax.Expr, scope syntax.Node, t types.Type, c syntax.Expr, key string, from uint32) types.Type {
	if e.correlating {
		return r
	}
	tests := conjuncts(c, nil)
	if len(tests) < 2 {
		return r
	}
	if len(tests) > maxCorrelatedTests {
		if e.proven && e.overCorrelated(r, t, use, scope, c, key) {
			return types.Unknown
		}
		return r
	}
	var left []syntax.Expr // the tests not proven true
	for _, x := range tests {
		if len(left) > 1 {
			break
		}
		if other := soleTest(x); other != nil && other.Name != key && e.provenTrueAt(x, other, use, scope, from) {
			continue
		}
		left = append(left, x)
	}
	// None left: every test held, so c was true and use is unreachable.
	if len(left) != 1 {
		return r
	}
	return e.applyCond(t, left[0], key, false)
}

// maxCorrelatedTests bounds the tests of a conjunction correlated follows:
// each costs a narrowing of another local, which walks the same guards
// again, so the work per use grows with the square of the tests
// (BenchmarkCorrelatedExit: a bound of 64 makes 16 tests cost 8 times the
// allocations, 64 tests 25 times). Past it the exit is not followed; no
// such exit of more than 8 tests was found in the benchmark corpora.
const maxCorrelatedTests = 8

// overCorrelated reports whether c, a conjunction of more than
// maxCorrelatedTests tests found false, could have refined
// local key at use (of type t, r once c is applied) had correlated
// followed it: every test but one tests another local on its own, that one
// narrows key, and something on the path to use tests each of the other
// locals (see testedOnPath). That cheap check stands for the proofs
// correlated would seek: with one of those locals tested nowhere on the
// path, the remaining test is never known to be false, and r holds.
func (e *Env) overCorrelated(r, t types.Type, use syntax.Expr, scope syntax.Node, c syntax.Expr, key string) bool {
	n, left := unsoleTests(c, key, 0, nil)
	if n != 1 {
		return false
	}
	if k := e.applyCond(t, left, key, false); slices.Equal(k.Atoms(), r.Atoms()) && k.ShapeString() == r.ShapeString() {
		return false
	}
	names := soleLocals(c, key, e.soleBuf[:0])
	e.soleBuf = nil
	slices.Sort(names)
	names = slices.Compact(names)
	tested := e.testedOnPath(names, use, scope, c.Span())
	e.soleBuf = names[:0]
	return tested
}

// soleLocals appends to names the locals other than key that the operands
// of conjunction c test on their own (see soleTest).
func soleLocals(c syntax.Expr, key string, names []string) []string {
	c = syntax.UnwrapParens(c)
	if b, ok := c.(*syntax.Binary); ok && (b.Op.Kind == syntax.TBooleanAnd || b.Op.Kind == syntax.TAnd) {
		return soleLocals(b.Right, key, soleLocals(b.Left, key, names))
	}
	if v := soleTest(c); v != nil && v.Name != key {
		names = append(names, v.Name)
	}
	return names
}

// testedOnPath reports whether each local of names (sorted, distinct;
// deleted from as they are found) occurs, outside exit condition c, in
// something that may narrow it at use: a condition guarding use (as
// narrowGuarded applies them) or a statement guards may scan for it in an
// enclosing statement list (see mayGuard). It over-approximates the
// guards provenTrueAt follows, at the cost of one walk up from use and a
// lookup per local in each statement list.
func (e *Env) testedOnPath(names []string, use syntax.Expr, scope syntax.Node, c syntax.Span) bool {
	mark := func(xs ...syntax.Expr) {
		for _, x := range xs {
			if x == nil {
				continue
			}
			syntax.Inspect(x, func(n syntax.Node) bool {
				if v, ok := n.(*syntax.Variable); ok && (v.Span().Start < c.Start || v.Span().End > c.End) {
					if i, found := slices.BinarySearch(names, v.Name); found {
						names = slices.Delete(names, i, i+1)
					}
				}
				return len(names) > 0
			})
		}
	}
	guarded := func(owner syntax.Node, stmts []syntax.Stmt, child syntax.Node) {
		gi := e.guardIndexOf(owner, stmts)
		end, ok := gi.pos[child]
		if !ok {
			return
		}
		names = slices.DeleteFunc(names, func(name string) bool {
			return gi.anyCandidate(name, gi.lastReset(name, end), end, func(i int) bool { return e.mayGuard(stmts[i], name, c) })
		})
	}
	var child syntax.Node = use
	for p := use.Parent(); p != nil && p != scope && len(names) > 0; child, p = p, p.Parent() {
		switch n := p.(type) {
		case *syntax.Ternary:
			if child != syntax.Node(n.Cond) {
				mark(n.Cond)
			}
		case *syntax.Binary:
			if child == syntax.Node(n.Right) {
				mark(n.Left)
			}
		case *syntax.If:
			if child != syntax.Node(n.Cond) {
				mark(n.Cond)
				for _, ei := range n.ElseIfs {
					mark(ei.Cond)
				}
			}
		case *syntax.ElseIf:
			if child == syntax.Node(n.Body) {
				mark(n.Cond)
			}
		case *syntax.While:
			if child == syntax.Node(n.Body) {
				mark(n.Cond)
			}
		case *syntax.For:
			mark(n.Cond...)
		case *syntax.MatchArm:
			m := n.Parent().(*syntax.Match)
			mark(m.Cond)
			for _, a := range m.Arms {
				mark(a.Conds...)
			}
		case *syntax.Block:
			guarded(n, n.Stmts, child)
		case *syntax.Case:
			guarded(n, n.Stmts, child)
			sw := n.Parent().(*syntax.Switch)
			mark(sw.Cond)
			for _, cs := range sw.Cases {
				mark(cs.Cond)
			}
		case *syntax.Namespace:
			guarded(n, n.Stmts, child)
		case *syntax.File:
			guarded(nil, e.File.Stmts, child)
		}
	}
	return len(names) == 0
}

// mayGuard reports whether statement s, which guards may scan for local
// name, can narrow it: not the statement of exit condition c, and for an
// else-less if, one whose body leaves or ends assigning name (see guards).
func (e *Env) mayGuard(s syntax.Stmt, name string, c syntax.Span) bool {
	if sp := s.Span(); sp.Start <= c.Start && sp.End >= c.End {
		return false
	}
	if g, ok := s.(*syntax.If); ok && g.Else == nil && len(g.ElseIfs) == 0 {
		return e.exits(g.Body) || e.overwrites(g.Body, name) != nil
	}
	return true
}

// unsoleTests adds to n the operands of conjunction c that do not test a
// local other than key on its own (see soleTest), stopping past one, and
// returns the last of them in left.
func unsoleTests(c syntax.Expr, key string, n int, left syntax.Expr) (int, syntax.Expr) {
	c = syntax.UnwrapParens(c)
	if b, ok := c.(*syntax.Binary); ok && (b.Op.Kind == syntax.TBooleanAnd || b.Op.Kind == syntax.TAnd) {
		if n, left = unsoleTests(b.Left, key, n, left); n > 1 {
			return n, left
		}
		return unsoleTests(b.Right, key, n, left)
	}
	if other := soleTest(c); other == nil || other.Name == key {
		return n + 1, c
	}
	return n, left
}

// conjuncts appends to out the operands of c, a chain of `&&` and `and`
// (parentheses aside), stopping once it holds more than
// maxCorrelatedTests.
func conjuncts(c syntax.Expr, out []syntax.Expr) []syntax.Expr {
	c = syntax.UnwrapParens(c)
	if b, ok := c.(*syntax.Binary); ok && (b.Op.Kind == syntax.TBooleanAnd || b.Op.Kind == syntax.TAnd) {
		if out = conjuncts(b.Left, out); len(out) > maxCorrelatedTests {
			return out
		}
		return conjuncts(b.Right, out)
	}
	return append(out, c)
}

// provenTrueAt reports whether test x of local v, evaluated at position
// from, was true: v has not changed since, and the conditions guarding use
// leave its value there nothing for which x is false. The value is not
// typed (typing it from here would re-enter the inference of the value
// being narrowed): it is taken as any value (anyValue), which only those
// guards narrow away that hold whatever the value's type.
func (e *Env) provenTrueAt(x syntax.Expr, v *syntax.Variable, use syntax.Expr, scope syntax.Node, from uint32) bool {
	if e.brokenBy(scope, from, use, e.mutations(scope, v.Name)) || e.factBroken(scope, v.Name, from, use) {
		return false
	}
	e.correlating = true
	at := e.NarrowedVarAt(v.Name, use, anyValue)
	e.correlating = false
	return e.applyCond(at, x, v.Name, false).IsBottom()
}

// anyValue seeds provenTrueAt: every kind of value, spelled out so that
// guards narrow it (mixed stays mixed).
var anyValue = types.Of("null", "bool", "int", "float", "string", "array", "object", "resource")

// soleTest returns the local that condition c tests on its own: compares
// with null (strictly or loosely), tests for truthiness, or negates such
// a test, any part of it silenced with `@` (nil otherwise). Its outcome depends on that local's value only.
func soleTest(c syntax.Expr) *syntax.Variable {
	switch x := unsilenced(c).(type) {
	case *syntax.Variable:
		return plainLocal(x)
	case *syntax.Unary:
		if x.Op.Kind == syntax.TExclaim {
			return soleTest(x.Expr)
		}
	case *syntax.Binary:
		switch x.Op.Kind {
		case syntax.TIsIdentical, syntax.TIsNotIdentical, syntax.TIsEqual, syntax.TIsNotEqual:
			l, r := unsilenced(x.Left), unsilenced(x.Right)
			if syntax.IsNullConst(l) {
				l = r
			} else if !syntax.IsNullConst(r) {
				return nil
			}
			return plainLocal(l)
		}
	}
	return nil
}

// plainLocal returns x when it is a local named statically other than
// $this (nil otherwise).
func plainLocal(x syntax.Expr) *syntax.Variable {
	v, ok := x.(*syntax.Variable)
	if !ok || v.NameExpr != nil || v.Name == "" || v.Name == "this" {
		return nil
	}
	return v
}

// factBroken reports whether what a condition ending at from established
// about key may no longer hold at use: for a property, a write to it or
// along its chain, or a call that may run project code (where facts are
// proofs, also a write through another receiver); for an element, a change of it or of its
// array (see dimBroken); for a local, a write the definitions do not show
// (through a reference, a global or static alias, a by-reference callee).
func (e *Env) factBroken(scope syntax.Node, key string, from uint32, use syntax.Expr) bool {
	if b := propBase(key); b != "" && e.chainBroken(scope, key, b, from, use) {
		return true // `$v` (or a property along the chain) changed since
	}
	switch {
	case isDimKey(key):
		// An element is narrowed only while neither it nor its array can
		// have changed since the condition.
		return e.dimBroken(scope, key, from, use)
	case isPropKey(key):
		// The property itself was written since, or a call may have run
		// code that writes it (a builtin function does not reach it),
		// unless the options keep property facts across calls.
		var calls []mutation
		if !e.options.PropertyFactsSurviveCalls {
			calls = e.mutations(scope, anyCall)
		}
		return e.brokenBy(scope, from, use, e.mutations(scope, key), calls) || e.native && e.memberBroken(scope, key, from, use)
	}
	sv := e.scopeVars(scope)
	if e.native && sv.refs[key] && e.brokenBy(scope, from, use, e.mutations(scope, anyWrite), e.mutations(scope, anyCall)) {
		return true // a write through another name may have changed it
	}
	if (sv.statics[key] || e.native && sv.shared[key]) && e.brokenBy(scope, from, use, e.mutations(scope, anyCall)) {
		// A call may enter the function again and assign its static local,
		// or write the variable a reference or global aliases.
		return true
	}
	return e.native && e.brokenBy(scope, from, use, e.mutations(scope, argKey(key))) // passed to a callee that may take it by reference
}

// dimBroken reports whether element key (a dimKey) may have changed
// between from and use: a mutation of its array (assignment, reference,
// unset, by-reference argument; for `$this->prop` any call), or a write to
// the same first-level literal key (anywhere below it, for a nested
// element) or to a computed key.
func (e *Env) dimBroken(scope syntax.Node, key string, from uint32, use syntax.Node) bool {
	base, path := splitDimKey(key)
	if first, _, nested := strings.Cut(path, dimSep); nested {
		key = dimKey(base, first) // element writes are recorded there
	}
	if e.nonEmptyBroken(scope, base, from, use) {
		return true
	}
	if b := propBase(base); b != "" && e.nonEmptyBroken(scope, b, from, use) {
		return true
	}
	if e.native && superglobals[base] && e.brokenBy(scope, from, use, e.mutations(scope, anyCall)) {
		return true // where facts are proofs, any call of the project may write it
	}
	if vars := dimVars(path); vars != nil {
		// A local key may now name another element, and any element write
		// may have been to the one it names.
		lists := [][]mutation{e.mutations(scope, dimKey(base, anyElem))}
		for _, v := range vars {
			lists = append(lists, e.mutations(scope, v))
		}
		if e.brokenBy(scope, from, use, lists...) {
			return true
		}
	}
	return e.brokenBy(scope, from, use, e.mutations(scope, key), e.mutations(scope, dimKey(base, "*")))
}

// superglobals are the variables every function can write.
var superglobals = map[string]bool{
	"GLOBALS": true, "_SERVER": true, "_GET": true, "_POST": true, "_FILES": true,
	"_COOKIE": true, "_SESSION": true, "_REQUEST": true, "_ENV": true,
}

// applyKeyCond narrows the array t of variable (or `$this->prop`) name by
// conditions on its elements: `isset($a['k'])`, `$a['k'] !== null`,
// `!empty($a['k'])`, `$a['k']` (truthy) make key k present with a non-null
// (non-false for the last two) value; `array_key_exists('k', $a)` makes it
// present. The array then is neither null nor false, and non-empty.
// changed reports whether a condition applied.
func (e *Env) applyKeyCond(t types.Type, cond syntax.Expr, name string, truthy bool) (types.Type, bool) {
	elem := func(x syntax.Expr) (string, bool) {
		d, ok := syntax.UnwrapParens(x).(*syntax.ArrayDimFetch)
		if !ok || d.Dim == nil || narrowKey(d.Var) != name {
			return "", false
		}
		return syntax.LiteralArrayKey(d.Dim)
	}
	switch c := syntax.UnwrapParens(cond).(type) {
	case *syntax.Unary:
		if c.Op.Kind == syntax.TExclaim {
			return e.applyKeyCond(t, c.Expr, name, !truthy)
		}
	case *syntax.Binary:
		switch c.Op.Kind {
		case syntax.TBooleanAnd, syntax.TAnd:
			if truthy {
				l, cl := e.applyKeyCond(t, c.Left, name, true)
				r, cr := e.applyKeyCond(l, c.Right, name, true)
				return r, cl || cr
			}
		case syntax.TBooleanOr, syntax.TOr:
			if !truthy {
				l, cl := e.applyKeyCond(t, c.Left, name, false)
				r, cr := e.applyKeyCond(l, c.Right, name, false)
				return r, cl || cr
			}
		case syntax.TIsIdentical, syntax.TIsNotIdentical, syntax.TIsEqual, syntax.TIsNotEqual:
			notNull := c.Op.Kind == syntax.TIsNotIdentical || c.Op.Kind == syntax.TIsNotEqual
			if notNull != truthy {
				break
			}
			k, ok := elem(c.Left)
			other := c.Right
			if !ok {
				k, ok = elem(c.Right)
				other = c.Left
			}
			if ok && syntax.IsNullConst(syntax.UnwrapParens(other)) {
				return keyPresent(t, k, "null"), true
			}
		}
	case *syntax.Isset:
		if !truthy {
			break
		}
		changed := false
		for _, x := range c.Vars {
			if k, ok := elem(x); ok {
				t, changed = keyPresent(t, k, "null"), true
			}
		}
		return t, changed
	case *syntax.Empty:
		if k, ok := elem(c.Expr); ok && !truthy {
			return keyPresent(t, k, "null", "false"), true
		}
	case *syntax.ArrayDimFetch:
		if k, ok := elem(c); ok && truthy {
			return keyPresent(t, k, "null", "false"), true
		}
	case *syntax.FuncCall:
		nm, ok := c.Name.(*syntax.Name)
		if !ok || !truthy || c.Args == nil || len(c.Args.Args) != 2 {
			break
		}
		switch strings.ToLower(strings.TrimPrefix(nm.Value, `\`)) {
		case "array_key_exists", "key_exists":
		default:
			return t, false
		}
		a0, ok0 := c.Args.Args[0].(*syntax.Arg)
		a1, ok1 := c.Args.Args[1].(*syntax.Arg)
		if !ok0 || !ok1 || a0.Name != nil || a1.Name != nil || a0.Unpack || a1.Unpack || narrowKey(syntax.UnwrapParens(a1.Value)) != name {
			break
		}
		if k, ok := syntax.LiteralArrayKey(a0.Value); ok {
			return keyPresent(t, k), true
		}
	}
	return t, false
}

// keyPresent marks key k of the array members of t as present (a shape
// key becomes required, its value loses the drop atoms), the array as
// non-empty, and drops null and false from t.
func keyPresent(t types.Type, k string, drop ...string) types.Type {
	if nt := t.Without("null", "false"); len(nt.Atoms()) > 0 {
		t = nt
	}
	t = admitKey(t, k)
	if t.HasShape() {
		t = t.MapShape(func(sk types.ShapeKey) types.ShapeKey {
			if sk.Name != k {
				return sk
			}
			sk.Optional = false
			if nv := sk.Type.Without(drop...); len(drop) > 0 && len(nv.Atoms()) > 0 {
				sk.Type = nv
			}
			return sk
		})
	}
	return t.WithNonEmpty(true)
}

// admitKey returns t, whose arrays hold key k, without a documented key type
// that k contradicts: the array is not what its declaration says (`isset($m[0])`
// on an `array<string, …>` guards against a list passed instead).
func admitKey(t types.Type, k string) types.Type {
	key := t.ArrayKey()
	if k == "" || key.IsUnknown() {
		return t
	}
	if kind := keyKind(k); !key.Has(kind) {
		return t.WithArrayKey(types.Unknown)
	}
	return t
}

// keyKind is the type of array key k as PHP stores it: an integer-like
// string is an int key.
func keyKind(k string) string {
	if types.IsIntKey(k) {
		return "int"
	}
	return "string"
}

// aliasCond returns the condition a boolean variable v stands for when it
// narrows variable name: v's only reaching definition is `$v = cond;` with
// cond a boolean expression, and name (a local, a property or an element)
// is not written between that assignment and v, nor otherwise changed (see
// factBroken). Only direct aliases (an alias of an alias is not followed);
// nil otherwise.
func (e *Env) aliasCond(v *syntax.Variable, name string) syntax.Expr {
	if v.NameExpr != nil || v.Name == "" || v.Name == "this" {
		return nil
	}
	scope := syntax.EnclosingVariableScopeIn(e.File, v)
	defs := e.scopeVars(scope).defs[v.Name]
	if len(defs) == 0 || len(defs) > maxVarDefs {
		return nil
	}
	fwd, back, _ := e.reaching(defs, v, scope)
	if len(fwd) != 1 || len(back) != 0 || fwd[0].asg == nil {
		return nil
	}
	a := fwd[0].asg
	cond := syntax.UnwrapParens(a.Value)
	if !isBoolExpr(cond) {
		return nil
	}
	end, at := a.Span().End, v.Span().Start
	for _, m := range e.mutations(scope, name) {
		if m.span.Start >= end && m.span.Start < at {
			return nil // name changed since the alias was computed
		}
	}
	if (isPropKey(name) || isDimKey(name)) && e.factBroken(scope, name, end, v) {
		return nil // the member may have changed since
	}
	return cond
}

// assertCall returns the condition of a call statement `assert(cond)` to
// the global assert() (nil otherwise).
func (e *Env) assertCall(x syntax.Expr) syntax.Expr {
	if !e.options.Assertions {
		return nil
	}
	if call, ok := syntax.UnwrapParens(x).(*syntax.FuncCall); ok {
		return e.AssertGuard(call)
	}
	return nil
}

// memberBroken reports, for the native environment, which proves rather
// than assumes, whether a fact a condition established at from about
// property key may no longer hold at use beyond the calls factBroken
// checks: a property of that name is written through another receiver
// (which may hold the same object), or reading use may run code itself
// (see plainMember).
func (e *Env) memberBroken(scope syntax.Node, key string, from uint32, use syntax.Expr) bool {
	pf, ok := syntax.UnwrapParens(use).(*syntax.PropertyFetch)
	if !ok {
		return false // a static property: no other receiver, no hook
	}
	id := pf.Name.(*syntax.Identifier) // a narrowing key names the property
	return e.brokenBy(scope, from, use, e.mutations(scope, propNameKey(id.Value)), e.mutations(scope, propNameKey("*"))) || !e.plainMember(pf, id.Value)
}

// plainMember reports a property read that runs no code: every class its
// receiver may be of declares the property, without a hook, and has no
// __get method. A class extending it that declares the property again with
// a hook is not considered.
func (e *Env) plainMember(pf *syntax.PropertyFetch, name string) bool {
	cs := e.TypeOf(pf.Var).Classes()
	for _, c := range cs {
		c = strings.TrimPrefix(c, `\`)
		p := e.Index.FindProperty(c, name, e.PHP)
		if p == nil || p.Magic || p.Static || p.Hooked || p.ReadsRunCode || e.Index.FindMethod(c, "__get", e.PHP) != nil {
			return false
		}
	}
	return len(cs) > 0
}

// nativeProp reports whether property fetch x names a property with a
// native type on every class of its receiver (PHP enforces it on write).
func (e *Env) nativeProp(x syntax.Expr) bool {
	pf, ok := x.(*syntax.PropertyFetch)
	if !ok {
		return false
	}
	id := pf.Name.(*syntax.Identifier) // a narrowing key names the property
	cs := e.TypeOf(pf.Var).Classes()
	for _, c := range cs {
		p := e.Index.FindProperty(strings.TrimPrefix(c, `\`), id.Value, e.PHP)
		if p == nil || p.Type == "" {
			return false
		}
	}
	return len(cs) > 0
}

// stepAfterCond reports whether child is a step expression of for loop n
// that only runs with n's condition still true for variable key: neither
// the body (a continue reaches the steps without testing the condition
// again) nor an earlier step assigns it.
func (e *Env) stepAfterCond(n *syntax.For, child syntax.Node, key string, scope syntax.Node) bool {
	i := slices.IndexFunc(n.Loop, func(x syntax.Expr) bool { return syntax.Node(x) == child })
	if i < 0 || isPropKey(key) || isDimKey(key) || n.Body == nil {
		return false
	}
	body := n.Body.Span()
	for _, d := range e.scopeVars(scope).defs[key] {
		if body.Contains(syntax.Span{Start: d.pos, End: d.pos}) || d.pos >= n.Loop[0].Span().Start && d.pos < n.Loop[i].Span().Start {
			return false
		}
	}
	for _, m := range e.mutations(scope, key) {
		if body.Contains(m.span) {
			return false
		}
	}
	return true
}
