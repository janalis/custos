package infer

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// reaching returns the definitions among defs (one variable's, in source
// order) that reach use: fwd are the definitions before use that no later
// kill hides (an unconditional assignment in an enclosing block, an
// if/else chain assigning in every branch, an inline @var), back the
// definitions later in the loop around use that reach it through the back
// edge (only when no kill inside that loop precedes use). from is the
// position of the earliest forward definition. Element writes (defs with a
// non-nil w) take part like definitions but never kill.
func (e *Env) reaching(defs []varDef, use, scope syntax.Node) (fwd, back []varDef, from uint32) {
	pos := use.Span().Start
	var lastKill uint32 // position of the last definition that reset fwd
	for i := 0; i < len(defs); i++ {
		d := defs[i]
		if d.pos > pos {
			break
		}
		if d.end > pos {
			// The use is inside the defining assignment itself (e.g. the
			// right-hand side of `$x = $x ?? null`): it sees earlier definitions only.
			continue
		}
		if d.barrier {
			if d.kill.Start <= pos && pos < d.kill.End {
				fwd = fwd[:0]
				lastKill = d.pos
			}
			continue
		}
		if d.doc && len(fwd) > 0 && !(i+1 < len(defs) && !defs[i+1].doc && defs[i+1].w == nil && defs[i+1].pos <= pos &&
			!e.semicolonBetween(d.docEnd, defs[i+1].pos)) && !e.docFits(d, fwd) {
			// A standalone `/** @var T $x */` contradicting what $x holds
			// (`@var Widget $class` on a class-name string) is a hint about
			// something else: the definitions keep their type.
			continue
		}
		if d.doc || (d.kill.Len() > 0 && d.kill.Start <= pos && pos < d.kill.End) {
			// An inline annotation states the type from here on; so does an
			// unconditional assignment earlier in an enclosing block.
			fwd = fwd[:0]
			lastKill = d.pos
		}
		if d.w == nil && !d.doc && d.kill.Len() > 0 && len(fwd) > 0 {
			// d runs unconditionally in its block: earlier definitions made
			// inside that block are overwritten for every later use, even
			// one after the block (`if (…) { $x = a(); $x = b($x); } use($x)`).
			// fwd is in source order, so those definitions are a suffix
			// of it: popping them keeps the walk linear in the
			// definitions (a filter over fwd per definition was
			// quadratic: 400 definitions read 20k times took 10 s).
			for len(fwd) > 0 {
				f := fwd[len(fwd)-1]
				if f.pos < d.kill.Start || f.pos >= d.pos || max(f.pos, f.end) > d.kill.End {
					break
				}
				fwd = fwd[:len(fwd)-1]
			}
		}
		if len(fwd) == 0 {
			from = max(d.pos, d.end)
		}
		fwd = append(fwd, d)
		// `/** @var T $x */ $x = ...;` — the annotation replaces the
		// assigned value's type. Only the statement the annotation is
		// attached to: no `;` between the comment and that definition.
		if d.doc && i+1 < len(defs) && !defs[i+1].doc && defs[i+1].w == nil && defs[i+1].pos <= pos && !e.semicolonBetween(d.docEnd, defs[i+1].pos) {
			i++
			if len(fwd) == 1 {
				// The annotated assignment is where the value is defined:
				// it is no mutation of the annotated type (non-empty facts).
				from = max(defs[i].pos, defs[i].end)
			}
		}
	}
	fwd = e.dropDominated(fwd, use, scope)
	fwd = dropOtherCases(fwd, use, scope)
	fwd = dropExclusive(fwd, use, scope)
	fwd, via, loops := e.dropExited(fwd, use, scope, false)
	// Definitions followed by continue come back through their loop's
	// head, unless a definition after that head hides them.
	for i, d := range via {
		if lastKill < loops[i] {
			back = append(back, d)
		}
	}
	if len(fwd) == 0 && len(back) == 0 {
		return nil, nil, 0
	}
	// Inside a loop, definitions later in the loop reach the use through
	// the back edge (`$prev = null; foreach (…) { f($prev); $prev = $x; }`).
	// Not when an unconditional definition inside the loop precedes the
	// use: every path from the back edge passes through it. A loop nested
	// after that definition still carries its own.
	if loop := outermostLoopAfter(use, scope, lastKill); loop != nil {
		end := loop.Span().End
		for _, d := range defs {
			if d.pos > pos && d.pos < end && !d.doc && !d.barrier {
				back = append(back, d)
			}
		}
		back, _, _ = e.dropExited(back, use, scope, true)
	}
	return fwd, back, from
}

// elemWrite is a write into an element of a variable: `$x[k] = v`,
// `$x[] = v`, `$x[k] ??= v` (a set, dim non-nil unless appending), a
// destructuring target `[$x[k]] = …` (no source: unknown value), an
// increment/decrement, or a nested write `$x[k][…] = v` (key = k).
type elemWrite struct {
	a      *syntax.Assign
	inc    *syntax.IncDec
	nested bool
	key    syntax.Expr // nested writes: the first-level key (nil: `$x[][…]`)
	// stmt is the whole write: the assignment (enclosing a destructuring
	// target) or the increment/decrement; nil for a loop target (see loop)
	// and the unknown write standing for too many writes.
	stmt syntax.Expr
	// loop is the foreach loop whose key or value target the write is
	// (an unknown write, made before each iteration).
	loop *syntax.Foreach
}

// dim returns the key expression of a direct write (nil for appends and
// unknown writes).
func (w *elemWrite) dim() syntax.Expr {
	if !w.known() || w.nested {
		return nil
	}
	if w.inc != nil {
		return syntax.UnwrapParens(w.inc.Var).(*syntax.ArrayDimFetch).Dim
	}
	return syntax.UnwrapParens(w.a.Var).(*syntax.ArrayDimFetch).Dim
}

// known distinguishes writes with a stored value from destructuring and
// other writes whose value cannot be tracked.
func (w *elemWrite) known() bool { return w.a != nil || w.inc != nil }

// reachingWrites returns the element writes into variable v that can reach
// the read at v: those after the last whole-variable definition hiding them
// (same kill rules as variables), plus the writes later in an enclosing loop
// (back edge). back flags the latter.
func (e *Env) reachingWrites(v *syntax.Variable) (ws []*elemWrite, back []bool) {
	scope := syntax.EnclosingVariableScopeIn(e.File, v)
	return e.reachingWritesAt(v.Name, v, scope)
}

func (e *Env) reachingWritesAt(name string, use, scope syntax.Node) (ws []*elemWrite, back []bool) {
	sv := e.scopeVars(scope)
	defs := sv.elemDefs(name)
	if defs == nil {
		return nil, nil
	}
	if len(defs) > maxVarDefs {
		// Too many to walk per read (see maxVarDefs): one unknown write.
		return []*elemWrite{{}}, []bool{false}
	}
	fwd, bk, _ := e.reaching(defs, use, scope)
	for _, d := range fwd {
		if d.w != nil {
			ws = append(ws, d.w)
			back = append(back, false)
		}
	}
	for _, d := range bk {
		if d.w != nil {
			ws = append(ws, d.w)
			back = append(back, true)
		}
	}
	return ws, back
}

// elemDefs merges the definitions of variable name with the writes into its
// elements, in source order (nil when the variable has no element writes).
func (sv *scopeVars) elemDefs(name string) []varDef {
	if d, ok := sv.edefs[name]; ok {
		return d
	}
	ws := sv.elemWrites[name]
	var out []varDef
	if len(ws) > 0 {
		out = make([]varDef, 0, len(sv.defs[name])+len(ws))
		out = append(out, sv.defs[name]...)
		out = append(out, ws...)
		sortDefs(out)
	}
	if sv.edefs == nil {
		sv.edefs = map[string][]varDef{}
	}
	sv.edefs[name] = out
	return out
}

// writeDominates reports whether an element write into variable v runs on
// every path to the read v after the variable's last definition: a
// `$v[k] = x;`, `[$v[k]] = …;` or `$v[k]++;` statement after every
// definition reaching v, directly in a
// block enclosing v, with no mutation of the variable (assignment,
// reference, by-reference argument) in between.
func (e *Env) writeDominatesAt(name string, use, scope syntax.Node) bool {
	sv := e.scopeVars(scope)
	defs := sv.elemDefs(name)
	if len(defs) > maxVarDefs {
		return false
	}
	fwd, _, _ := e.reaching(defs, use, scope)
	last := uint32(0)
	for _, d := range fwd {
		if d.w == nil {
			last = max(last, d.pos, d.end)
		}
	}
	at := use.Span().Start
	for _, d := range fwd {
		if d.w == nil || d.pos < last {
			continue
		}
		if d.w.loop != nil {
			if e.loopWriteDominates(d.w.loop, name, at, use, scope) {
				return true
			}
			continue
		}
		es, ok := d.w.stmt.Parent().(*syntax.ExprStmt)
		if !ok {
			continue
		}
		blk, ok := es.Parent().(*syntax.Block)
		if !ok || at < blk.Span().Start || at >= blk.Span().End {
			continue
		}
		if !e.nonEmptyBroken(scope, name, d.w.stmt.Span().End, use) {
			return true
		}
	}
	return false
}

// loopWriteDominates reports whether a write into an element of name
// made by a target of loop fe runs on every path to use, at position at:
// use is in the loop's body, which runs after the targets are written, or
// follows the loop in a block holding both and the loop runs at least once
// (it iterates over an array literal with an item that is not unpacked,
// or over a value whose type is a non-empty array). Nothing may change the
// variable between the write and use.
func (e *Env) loopWriteDominates(fe *syntax.Foreach, name string, at uint32, use, scope syntax.Node) bool {
	inBody := fe.Body != nil && at >= fe.Body.Span().Start && at < fe.Body.Span().End
	if !inBody {
		blk, ok := fe.Parent().(*syntax.Block)
		if !ok || at < fe.Span().End || at >= blk.Span().End || !e.loopRuns(fe) {
			return false
		}
	}
	return !e.nonEmptyBroken(scope, name, fe.Value.Span().End, use)
}

// loopRuns reports whether loop fe iterates at least once: over an array
// literal with an item that is not unpacked, or over a value typed as a
// non-empty array.
func (e *Env) loopRuns(fe *syntax.Foreach) bool {
	if a, ok := syntax.UnwrapParens(fe.Expr).(*syntax.Array); ok {
		for _, it := range a.Items {
			if it != nil && !it.Unpack {
				return true
			}
		}
	}
	return e.TypeOf(fe.Expr).IsNonEmptyArray()
}

// dropOtherCases removes from fwd the definitions made in an earlier case
// of a switch enclosing use that cannot fall through to use's case: a
// case between them (the defining one included) ends by leaving the
// switch (`case 1: $d = []; break; case 2: use($d);`). An enclosing loop
// still brings them back through the back edge (see reaching).
func dropOtherCases(fwd []varDef, use, scope syntax.Node) []varDef {
	child := use
	for p := use.Parent(); p != nil && p != scope && len(fwd) > 0; child, p = p, p.Parent() {
		c, ok := p.(*syntax.Case)
		if !ok || child == syntax.Node(c.Cond) {
			continue
		}
		sw := c.Parent().(*syntax.Switch)
		if inLoop(sw, scope) {
			continue // the next iteration enters any case again
		}
		j := nodeIndex(sw.Cases, c)
		last := -1 // last case before j that leaves the switch
		for k := j - 1; k >= 0 && k >= j-maxBranchScan; k-- {
			if caseExits(sw.Cases[k]) {
				last = k
				break
			}
		}
		if last < 0 {
			continue
		}
		lo, hi := sw.Cases[0].Span().Start, sw.Cases[last].Span().End
		kept := fwd[:0]
		for _, d := range fwd {
			if d.pos >= lo && d.pos < hi {
				continue
			}
			kept = append(kept, d)
		}
		fwd = kept
	}
	return fwd
}

// caseExits reports whether case c ends with break, continue, return,
// throw or exit (not goto, which may jump into a later case).
func caseExits(c *syntax.Case) bool {
	if len(c.Stmts) == 0 {
		return false
	}
	s := c.Stmts[len(c.Stmts)-1]
	for {
		b, ok := s.(*syntax.Block)
		if !ok || len(b.Stmts) == 0 {
			break
		}
		s = b.Stmts[len(b.Stmts)-1]
	}
	if _, ok := s.(*syntax.Goto); ok {
		return false
	}
	return terminates(s)
}

// dropExclusive removes from fwd the definitions made in a branch that
// excludes the one holding use (`if (is_int($c)) { $c = []; } else {
// use($c); }`): another if/elseif/else body, the other ternary branch,
// another match arm. Only for branchings outside every loop around use:
// inside a loop the other branch runs on an earlier iteration.
func dropExclusive(fwd []varDef, use, scope syntax.Node) []varDef {
	var excl []syntax.Span
	child := use
	for p := use.Parent(); p != nil && p != scope && len(fwd) > 0; child, p = p, p.Parent() {
		switch n := p.(type) {
		case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
			excl = excl[:0] // branchings below a loop do not exclude
		case *syntax.If:
			if child == syntax.Node(n.Cond) {
				continue
			}
			add := func(b syntax.Node) {
				if b != nil && b != child {
					excl = append(excl, b.Span())
				}
			}
			if len(n.ElseIfs) >= maxBranchScan {
				continue // hostile chains: keep the definitions (sound)
			}
			add(n.Body)
			for _, ei := range n.ElseIfs {
				if syntax.Node(ei) != child {
					add(ei.Body)
				}
			}
			if n.Else != nil {
				add(n.Else)
			}
		case *syntax.Ternary:
			switch {
			case n.Then != nil && child == syntax.Node(n.Then):
				excl = append(excl, n.Else.Span())
			case n.Then != nil && child == syntax.Node(n.Else):
				excl = append(excl, n.Then.Span())
			}
		case *syntax.MatchArm:
			if m := n.Parent().(*syntax.Match); child == syntax.Node(n.Body) && len(m.Arms) <= maxBranchScan {
				for _, a := range m.Arms {
					if a != n {
						excl = append(excl, a.Body.Span())
					}
				}
			}
		}
	}
	if len(excl) == 0 {
		return fwd
	}
	kept := fwd[:0]
	for _, d := range fwd {
		in := false
		for _, sp := range excl {
			if d.pos >= sp.Start && d.pos < sp.End {
				in = true
				break
			}
		}
		if !in {
			kept = append(kept, d)
		}
	}
	return kept
}

// exitRegion is a statement list prefix that always ends by leaving: from
// the list's start to the end of its first statement that always exits
// (return, throw, exit; a break or an if/else whose branches all exit).
// A definition inside it reaches no read outside it within limit (the
// function, or the loop/switch a break leaves).
type exitRegion struct {
	span, limit syntax.Span
	list        syntax.Span // the whole statement list (code after the exit is dead)
	kind        int         // exitContinue, exitBreak or exitFunc
	parent      int         // index of the innermost enclosing region, -1 when none
}

const (
	exitNone = iota
	exitContinue
	exitBreak
	exitFunc
)

// exitKind classifies a statement that always leaves: exitFunc (return,
// throw, exit), exitBreak (a plain break, or a mix with exitFunc).
// continueLevel returns the level of a `continue` statement s written with a
// literal level (1 for a plain continue; 0 for a computed or invalid level
// and for any other statement).
func continueLevel(s syntax.Stmt) int {
	c, ok := s.(*syntax.Continue)
	if !ok {
		return 0
	}
	if c.Num == nil {
		return 1
	}
	l, ok := syntax.UnwrapParens(c.Num).(*syntax.Literal)
	if !ok || l.LitKind != syntax.LitInt {
		return 0
	}
	n, err := strconv.Atoi(strings.ReplaceAll(l.Raw, "_", ""))
	if err != nil || n < 1 {
		return 0
	}
	return n
}

func exitKind(s syntax.Stmt) int {
	switch n := s.(type) {
	case *syntax.Return:
		return exitFunc
	case *syntax.Break:
		if n.Num == nil {
			return exitBreak
		}
	case *syntax.Continue:
		if continueLevel(n) == 1 {
			return exitContinue
		}
	case *syntax.ExprStmt:
		if _, ok := syntax.UnwrapParens(n.Expr).(*syntax.Throw); ok {
			return exitFunc
		}
		if syntax.ExitInvocation(n.Expr) {
			return exitFunc
		}
	case *syntax.Block:
		for _, st := range n.Stmts {
			if k := exitKind(st); k != exitNone || jumps(st) || continueLevel(st) > 1 {
				return k
			}
		}
	case *syntax.If:
		if n.Else == nil {
			return exitNone
		}
		k := exitKind(n.Body)
		for _, ei := range n.ElseIfs {
			k = min(k, exitKind(ei.Body))
		}
		return min(k, exitKind(n.Else.Body))
	}
	return exitNone
}

// jumps reports a statement that leaves to another point of the function
// (goto, a multi-level break or continue): what follows it in its list is
// unreachable, but definitions before it still reach code elsewhere.
func jumps(s syntax.Stmt) bool {
	switch n := s.(type) {
	case *syntax.Goto:
		return true
	case *syntax.Break:
		return n.Num != nil
	case *syntax.Continue:
		return continueLevel(n) == 0
	}
	return false
}

// exitRegions returns the exit regions of scope, sorted by start (outer
// first among equal starts), each with its parent region.
func (e *Env) exitRegions(scope syntax.Node) []exitRegion {
	sv := e.scopeVars(scope)
	if sv.exitsDone {
		return sv.exits
	}
	sv.exitsDone = true
	whole := syntax.Span{Start: 0, End: uint32(len(e.File.Src))}
	if scope != nil {
		whole = scope.Span()
	}
	var out []exitRegion
	list := func(ls syntax.Span, stmts []syntax.Stmt) {
		start := ls.Start
		for _, st := range stmts {
			k := exitKind(st)
			if continueLevel(st) > 1 {
				k = exitContinue // only written directly: its level is known
			}
			if jumps(st) {
				return // the rest of the list never runs
			}
			if k == exitNone {
				continue
			}
			limit := whole
			// `continue N`: the loops and switches it leaves before the one
			// whose next iteration it starts.
			skip := continueLevel(st) - 1
		walk:
			for p := st.Parent(); p != nil && p != scope; p = p.Parent() {
				switch t := p.(type) {
				case *syntax.Try:
					// A return, throw or exit in the try block leaves it
					// for good, or for a catch or finally block: the rest
					// of the try block is out of reach. Other exits, and
					// those in a catch or finally block: no region.
					if k != exitFunc || limit != whole || !t.Body.Span().Contains(st.Span()) {
						return
					}
					limit = t.Body.Span()
					break walk
				case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile, *syntax.Switch:
					if skip > 0 {
						skip--
						continue
					}
					if k == exitContinue && limit == whole {
						if _, sw := p.(*syntax.Switch); sw {
							k = exitBreak // continue in a switch acts as break
						} else {
							limit = p.Span() // later iterations: see dropExited
							continue
						}
					}
					if k != exitBreak {
						break
					}
					if limit != whole {
						// A loop around the construct the break leaves
						// comes back to it: no region.
						if _, sw := p.(*syntax.Switch); !sw {
							return
						}
						break
					}
					limit = p.Span()
				}
			}
			out = append(out, exitRegion{span: syntax.Span{Start: start, End: st.Span().End}, limit: limit, list: ls, parent: -1, kind: k})
			return
		}
	}
	visit := func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Closure, *syntax.ArrowFunction, *syntax.Function, *syntax.Method, *syntax.PropertyHook, *syntax.ClassLike:
			return false
		case *syntax.Block:
			list(n.Span(), n.Stmts)
		case *syntax.Case:
			list(n.Span(), n.Stmts)
		}
		return true
	}
	if scope == nil {
		list(whole, e.File.Stmts)
		for _, st := range e.File.Stmts {
			syntax.Inspect(st, visit)
		}
	} else if body := syntax.VariableScopeBody(scope); body != nil {
		syntax.Inspect(body, visit)
	}
	// Statement lists start at distinct positions (their `{` or `case`).
	slices.SortFunc(out, func(a, b exitRegion) int { return cmp.Compare(a.span.Start, b.span.Start) })
	// Regions nest or are disjoint: a stack sweep finds each parent.
	var stack []int
	for i := range out {
		for len(stack) > 0 && out[stack[len(stack)-1]].span.End <= out[i].span.Start {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			out[i].parent = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
	sv.exits = out
	return out
}

// dropExited removes from defs those that cannot reach use because every
// path from them leaves first (`$x = 5; if ($c) { $x = 'a'; return; }
// use($x)`: only 5 reaches): the innermost exit region holding the
// definition must not hold use, use being within its limit (else the
// enclosing regions are tried). A definition followed by continue reaches
// the reads of its loop only through the loop's head: for forward
// definitions (back false) it is returned in via with that loop's start,
// for the caller to treat as a back-edge definition; back-edge definitions
// (back true) are kept.
func (e *Env) dropExited(defs []varDef, use, scope syntax.Node, back bool) (kept, via []varDef, loops []uint32) {
	if len(defs) == 0 {
		return defs, nil, nil
	}
	rs := e.exitRegions(scope)
	if len(rs) == 0 {
		return defs, nil, nil
	}
	at := use.Span().Start
	kept = defs[:0]
	for _, d := range defs {
		switch kind := exitedKind(rs, d.pos, at); {
		case kind == exitNone && back && returnsFirst(rs, d.pos, at, loopAround(d, use, scope)):
		case kind == exitNone:
			kept = append(kept, d)
		case kind != exitContinue:
		case !back:
			via, loops = append(via, d), append(loops, continueLoop(rs, d.pos, at))
		default:
			kept = append(kept, d)
		}
	}
	return kept, via, loops
}

// returnsFirst reports whether a definition at p, later than at in a
// statement list that then returns, throws or breaks, cannot come back to
// at: the innermost loop holding both (starting at loop) encloses that list,
// so its back edge is never taken from p.
func returnsFirst(rs []exitRegion, p, at, loop uint32) bool {
	i := innermostRegion(rs, p)
	for i >= 0 && !(rs[i].list.Start <= at && at < rs[i].list.End) {
		i = rs[i].parent
	}
	return i >= 0 && rs[i].kind != exitContinue && loop < rs[i].list.Start
}

// exitedKind returns the kind of the exit region that keeps a definition
// at p from reaching at (exitNone when none does): the innermost region
// holding p whose statement list does not hold at, at being within its
// limit (else the enclosing regions are tried).
func exitedKind(rs []exitRegion, p, at uint32) int {
	if i := deadRegion(rs, p, at); i >= 0 {
		return rs[i].kind
	}
	return exitNone
}

// continueLoop returns the start of the loop a continue region keeping p
// from at leaves to.
func continueLoop(rs []exitRegion, p, at uint32) uint32 {
	return rs[deadRegion(rs, p, at)].limit.Start
}

// deadRegion is the index of the region exitedKind finds, -1 when none.
func deadRegion(rs []exitRegion, p, at uint32) int {
	in := func(sp syntax.Span, p uint32) bool { return p >= sp.Start && p < sp.End }
	for i := innermostRegion(rs, p); i >= 0; i = rs[i].parent {
		if in(rs[i].list, at) {
			return -1
		}
		if in(rs[i].limit, at) {
			return i
		}
	}
	return -1
}

// innermostRegion is the index of the innermost region holding p, -1 when
// none does.
func innermostRegion(rs []exitRegion, p uint32) int {
	i, _ := slices.BinarySearchFunc(rs, p, func(r exitRegion, p uint32) int {
		if r.span.Start <= p {
			return -1
		}
		return 1
	})
	i--
	for i >= 0 && !(rs[i].span.Start <= p && p < rs[i].span.End) {
		i = rs[i].parent
	}
	return i
}

// exited reports whether a definition at p cannot reach use because every
// path from it leaves first (return, throw, exit, break; not continue,
// which comes back through the loop head). The SpecOnly T-rules typer,
// which ignores reaching definitions otherwise, applies it.
func (e *Env) exited(p uint32, use, scope syntax.Node) bool {
	k := exitedKind(e.exitRegions(scope), p, use.Span().Start)
	return k != exitNone && k != exitContinue
}

// inLoop reports whether a loop of scope encloses n.
func inLoop(n, scope syntax.Node) bool {
	for p := n.Parent(); p != nil && p != scope; p = p.Parent() {
		switch p.(type) {
		case *syntax.For, *syntax.Foreach, *syntax.While, *syntax.DoWhile:
			return true
		}
	}
	return false
}

// docFits reports whether inline annotation d may override the
// definitions fwd reaching it. It may, except in the class-name idiom: a
// standalone `/** @var Widget $class */` over a variable holding strings
// (a class name used for `$class::widget()`) describes the class, not the
// value, so the strings stay (PhpStorm uses such hints for completion;
// typing the string as an instance would be wrong).
func (e *Env) docFits(d varDef, fwd []varDef) bool {
	dt := d.typ()
	if dt.IsUnknown() || len(dt.Classes()) != len(dt.Atoms()) {
		return true
	}
	for _, f := range fwd {
		if ft := f.typ(); f.w != nil || !ft.OnlyOf("string") {
			return true
		}
	}
	return false
}

// dropDominated keeps, of fwd, only the definitions from the last one that
// always runs right before use within an enclosing condition: a definition
// in the left operand of && / || (or in the condition of the if/while
// whose body holds use) outside any conditional part of it (`preg_match(…,
// $m) && $m[1]`, `while ($row = f()) { … $row … }`) hides the definitions
// made before that condition.
func (e *Env) dropDominated(fwd []varDef, use, scope syntax.Node) []varDef {
	if len(fwd) < 2 {
		return fwd
	}
	child := use
	for p := use.Parent(); p != nil && p != scope; child, p = p, p.Parent() {
		var cond syntax.Expr
		switch n := p.(type) {
		case *syntax.Binary:
			switch n.Op.Kind {
			case syntax.TBooleanAnd, syntax.TBooleanOr, syntax.TAnd, syntax.TOr:
				if child == syntax.Node(n.Right) {
					cond = n.Left
				}
			}
		case *syntax.If:
			if child == syntax.Node(n.Body) {
				cond = n.Cond
			}
		case *syntax.While:
			if child == syntax.Node(n.Body) {
				cond = n.Cond
			}
		}
		if cond == nil {
			continue
		}
		sp := cond.Span()
		known := 1 // the condition is true where use runs
		if b, ok := p.(*syntax.Binary); ok && (b.Op.Kind == syntax.TBooleanOr || b.Op.Kind == syntax.TOr) {
			known = -1
		}
		for i := len(fwd) - 1; i > 0; i-- {
			d := fwd[i]
			if d.w == nil && !d.doc && d.pos >= sp.Start && d.pos < sp.End && !e.condPart(cond, d.pos, known) {
				return fwd[i:]
			}
		}
	}
	return fwd
}

// condPart reports whether position p of condition x lies in a part
// evaluated only sometimes, x's value being known (k: 1 true, -1 false,
// 0 unknown): when x is true all operands of its && run, when false all
// of its ||; a ?? right side, a ternary branch, a match arm or a nested
// function may not run.
func (e *Env) condPart(x syntax.Expr, p uint32, k int) bool {
	in := func(n syntax.Node) bool {
		sp := n.Span()
		return p >= sp.Start && p < sp.End
	}
	switch n := syntax.UnwrapParens(x).(type) {
	case *syntax.Binary:
		switch n.Op.Kind {
		case syntax.TBooleanAnd, syntax.TAnd:
			if in(n.Left) {
				return e.condPart(n.Left, p, max(k, 0))
			}
			return k != 1 || e.condPart(n.Right, p, 1)
		case syntax.TBooleanOr, syntax.TOr:
			if in(n.Left) {
				return e.condPart(n.Left, p, min(k, 0))
			}
			return k != -1 || e.condPart(n.Right, p, -1)
		}
	case *syntax.Unary:
		if n.Op.Kind == syntax.TExclaim {
			return e.condPart(n.Expr, p, -k)
		}
	}
	// Elsewhere: any conditional construct around p.
	found := false
	syntax.Inspect(x, func(n syntax.Node) bool {
		if found || !in(n) {
			return false
		}
		if e.skippedExpressionAt(n, p) {
			found = true
			return false
		}
		switch n := n.(type) {
		case *syntax.Binary:
			switch n.Op.Kind {
			case syntax.TBooleanAnd, syntax.TBooleanOr, syntax.TAnd, syntax.TOr, syntax.TCoalesce:
				found = in(n.Right)
			}
		case *syntax.Ternary:
			found = (n.Then != nil && in(n.Then)) || in(n.Else)
		case *syntax.Match, *syntax.Closure, *syntax.ArrowFunction:
			found = true
		}
		return !found
	})
	return found
}
