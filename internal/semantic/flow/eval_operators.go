package flow

import (
	"slices"

	"github.com/janalis/custos/internal/php/syntax"
)

// evalBinary evaluates a binary operator, logical, null-coalescing or other.
func (e *Env) evalBinary(n *syntax.Binary, f *frame, r *scopeResult, depth int) Value {
	// A chain of operators nests one level per operand, to the left, or
	// to the right for `??` and `**`: its length is bounded by the operations, not
	// by the depth.
	leftDepth, rightDepth := depth+1, depth+1
	if _, chained := n.Left.(*syntax.Binary); chained {
		leftDepth = depth
	}
	if right, chained := n.Right.(*syntax.Binary); chained && (n.Op.Kind == syntax.TCoalesce || n.Op.Kind == syntax.TPow) && right.Op.Kind == n.Op.Kind {
		rightDepth = depth
	}
	switch n.Op.Kind {
	case syntax.TBooleanAnd, syntax.TAnd, syntax.TBooleanOr, syntax.TOr:
		return e.evalLogical(n, f, r, depth)
	}
	left := e.eval(n.Left, f, r, leftDepth)
	var right Value
	switch n.Op.Kind {
	case syntax.TCoalesce:
		before := clone(f)
		right = e.eval(n.Right, f, r, rightDepth)
		*f = rejoin(before, *f, r)
	default:
		right = e.eval(n.Right, f, r, rightDepth)
	}
	return e.combine(n, left, right, f, r)
}

// combine yields the value of the operation n gave left and right.
func (e *Env) combine(n *syntax.Binary, left, right Value, f *frame, r *scopeResult) Value {
	if converted(n, left, right) {
		e.implicit(n, f, r)
	}
	v := merge(left, right)
	if n.Op.Kind != syntax.TCoalesce {
		v.setInterval(arithmetic(n.Op.Kind, left, right))
	}
	v.Expr = n
	v.Identity = 0
	// Only a concatenation, or a choice, yields the text it is given.
	v.setMatched(v.matched() && (n.Op.Kind == syntax.TDot || n.Op.Kind == syntax.TCoalesce))
	switch n.Op.Kind {
	case syntax.TIsEqual, syntax.TIsNotEqual, syntax.TIsIdentical, syntax.TIsNotIdentical,
		syntax.TIsSmallerOrEqual, syntax.TIsGreaterOrEqual, syntax.TLess, syntax.TGreater,
		syntax.TSpaceship, syntax.TBooleanAnd, syntax.TBooleanOr, syntax.TAnd, syntax.TOr, syntax.TXor,
		// These operators yield a number or throw; `+` may also unite arrays.
		syntax.TMinus, syntax.TMul, syntax.TDiv, syntax.TMod, syntax.TPow, syntax.TSl, syntax.TSr:
		v.Safe |= everyContext
	}
	return v
}

// evalLogical evaluates a chain of one logical operator, `a && b && c`,
// operand after operand. The path that runs every operand carries what
// each one decided: refining the whole prefix again at each operand, once
// the paths that left the chain were joined back, would cost the square
// of the chain. Those paths are joined once the chain ends.
func (e *Env) evalLogical(top *syntax.Binary, f *frame, r *scopeResult, depth int) Value {
	// Most chains are short: their levels need no allocation.
	var short [8]*syntax.Binary
	levels := append(short[:0], top)
	for {
		inner, ok := levels[len(levels)-1].Left.(*syntax.Binary)
		if !ok || inner.Op.Kind != top.Op.Kind {
			break
		}
		levels = append(levels, inner)
	}
	slices.Reverse(levels)
	// The operations inside the outermost one are entered and settled as
	// evaluating each would: the outermost one is, by eval. One that spends
	// the budget leaves the scope incomplete, which ends what follows.
	inner := len(levels) - 1
	for i := inner - 1; i >= 0; i-- {
		e.enter(levels[i], f, r, depth)
	}
	first := levels[0].Left
	firstDepth := depth + 1
	if _, chained := first.(*syntax.Binary); chained {
		firstDepth = depth
	}
	c := chainState{goesOn: top.Op.Kind == syntax.TBooleanAnd || top.Op.Kind == syntax.TAnd}
	v := e.evalOperand(first, f, &c, r, firstDepth)
	for i, n := range levels {
		c.last = i == inner
		right := e.shortCircuit(n, f, &c, r, depth)
		v = e.combine(n, v, right, f, r)
		if i < inner {
			e.settle(n, &v, r)
		}
	}
	if c.anyLeft {
		e.keepRun(top, f, &c, &c.left, r)
		*f = rejoin(c.left, *f, r)
	}
	return v
}

// evalOperand evaluates an operand of the chain c is about. One that is
// itself a chain, `$a && $b` in `$a && $b and $c` or in `$c and $a && $b`,
// where every operand of it running goes on with this chain, leaves that
// path in c.start: this chain runs on from it, not from the paths of the
// operand joined back. Where every operand of it running stops this chain,
// `$a && $b` in `$a && $b || $c`, it leaves that path in c.exit: this chain
// leaves from it. The paths where an operand of it stopped it, when it
// keeps them apart, do the other.
func (e *Env) evalOperand(x syntax.Expr, f *frame, c *chainState, r *scopeResult, depth int) Value {
	var v Value
	eval := func() { v = e.eval(x, f, r, depth) }
	if inner, _ := chainOf(x); inner != nil {
		if paths, ran := e.evalCondition(x, f, r, eval); ran {
			// Every operand of x running goes on with this chain, or
			// stops it; an operand of x stopping x does the other.
			if goesOn := paths.from(c.goesOn); goesOn != nil {
				c.start, c.started = *goesOn, true
			}
			if stops := paths.from(!c.goesOn); stops != nil {
				c.exit, c.exited, c.exits = *stops, true, true
			}
		}
		return v
	}
	eval()
	return v
}

// keepRun keeps, for the condition branching on the chain that ends with
// the operation n, the path that ran every operand: f, or the path its
// last operand ran on with (see evalOperand), refined with the outcome of
// that operand that goes on (see evalCondition); and the paths that left
// the chain, those before its last operand (left) joined with the one
// its last operand stopped.
func (e *Env) keepRun(n *syntax.Binary, f *frame, c *chainState, left *frame, r *scopeResult) {
	if n != r.chained {
		return
	}
	var run frame
	if c.started {
		run = c.start
	} else {
		run = clone(f)
	}
	e.refine(n.Right, &run, c.goesOn)
	r.chainRan, r.chainRun, r.chainLeft, r.chainLeaves = n, run, frame{}, c.exits
	if !c.exits {
		return
	}
	// The paths that left the chain: those that left before its last
	// operand, and the one its last operand stopped.
	var exit frame
	if c.exited {
		exit = c.exit
	} else {
		exit = clone(f)
	}
	e.refine(n.Right, &exit, !c.goesOn)
	// left is joined into the working frame next: clone marks it shared.
	r.chainLeft = rejoin(clone(left), exit, r)
}

// chainOf names the logical chain a condition tests, through parentheses,
// negations and silencing `@`, and the truth of the condition where every
// operand of the chain ran: true for `&&`, false for `||`, the other way
// under a negation.
func chainOf(cond syntax.Expr) (*syntax.Binary, bool) {
	truth := true
	for {
		switch n := cond.(type) {
		case *syntax.Paren:
			cond = n.Expr
			continue
		case *syntax.Unary:
			switch n.Op.Kind {
			case syntax.TExclaim:
				cond, truth = n.Expr, !truth
				continue
			case syntax.TAt:
				cond = n.Expr
				continue
			}
		case *syntax.Binary:
			switch n.Op.Kind {
			case syntax.TBooleanAnd, syntax.TAnd:
				return n, truth
			case syntax.TBooleanOr, syntax.TOr:
				return n, !truth
			}
		}
		return nil, false
	}
}

// evalCondition evaluates a condition a branch is taken on. When the
// logical chain the condition tests records them, it returns the paths
// each branch starts from (see chainPaths): refining the frame that joined
// the paths back cannot tell them apart.
func (e *Env) evalCondition(cond syntax.Expr, f *frame, r *scopeResult, eval func()) (chainPaths, bool) {
	chain, truth := chainOf(cond)
	if chain == nil {
		eval()
		return chainPaths{}, false
	}
	outer := r.chained
	r.chained, r.chainRan = chain, nil
	eval()
	r.chained = outer
	if r.chainRan != chain {
		return chainPaths{}, false
	}
	paths := chainPaths{run: r.chainRun, left: r.chainLeft, truth: truth, leaves: r.chainLeaves}
	r.chainRan, r.chainRun, r.chainLeft, r.chainLeaves = nil, frame{}, frame{}, false
	return paths, true
}

// chainPaths are the paths a condition testing a logical chain branches
// from: run, where every operand ran and the condition is truth, and,
// once leaves is set, left, where an operand stopped the chain and the
// condition is the other way.
type chainPaths struct {
	run, left     frame
	truth, leaves bool
}

// from is the path the branch of the condition being truth starts from,
// or nil for the paths joined back.
func (p *chainPaths) from(truth bool) *frame {
	switch {
	case truth == p.truth:
		return &p.run
	case p.leaves:
		return &p.left
	}
	return nil
}

// chainState is what evaluating a chain of one logical operator carries
// from an operand to the next.
type chainState struct {
	// left joins the paths that left the chain before the operand, once
	// any did (anyLeft).
	left    frame
	anyLeft bool
	// seen is what each binding of left absorbed last (see rejoinSeen).
	seen joinSeen
	// last marks the operation that ends the chain.
	last bool
	// goesOn is the outcome of an operand that goes on with the chain.
	goesOn bool
	// start, once started, is where the operand last evaluated goes on with
	// the chain, when it is not the frame the paths of that operand joined
	// in (see evalOperand).
	start   frame
	started bool
	// exit, once exited, is where the operand last evaluated stops the
	// chain, when it is not the frame the paths of that operand joined in
	// (see evalOperand).
	exit   frame
	exited bool
	// exits tells that an operand left an exit: only then do the paths
	// that left the chain differ from those a branch refines.
	exits bool
}

// shortCircuit evaluates the right operand of a logical operator, which
// runs only on the left operand's deciding outcome. The path that skips it
// saw the left operand decide the other way.
func (e *Env) shortCircuit(n *syntax.Binary, f *frame, c *chainState, r *scopeResult, depth int) Value {
	deciding := n.Op.Kind == syntax.TBooleanAnd || n.Op.Kind == syntax.TAnd
	// The operand that decided last: the frame already holds what those
	// before it decided.
	tested := n.Left
	if inner, ok := n.Left.(*syntax.Binary); ok && inner.Op.Kind == n.Op.Kind {
		tested = inner.Right
	}
	// The path the operand that decided last stopped: f, or the one that
	// operand left by (see evalOperand).
	// clone marks the frame it copies as shared: f must be the one cloned.
	var base, skipped frame
	if c.exited {
		base, c.exit, c.exited = c.exit, frame{}, false
		skipped = clone(&base)
	} else {
		skipped = clone(f)
		base = *f
	}
	skipped.skipping = true
	e.refine(tested, &skipped, !deciding)
	skipped.skipping = false
	for name, refinedCell := range skipped.vars {
		refined := refinedCell.Value
		// Only what the outcome excludes is kept: a value pinned
		// or cleared by the test is another value to later reads.
		if held := base.vars.value(name); refined.Expr != held.Expr || len(refined.Sources) != len(held.Sources) {
			skipped.setVar(name, held)
		}
	}
	if c.anyLeft {
		skipped = rejoinSeen(c.left, skipped, r, &c.seen)
	} else {
		c.seen = nil
	}
	if c.started {
		*f, c.start, c.started = c.start, frame{}, false
	}
	e.refine(tested, f, deciding)
	stored := assignedInPlace(n.Right)
	if stored == nil {
		c.left, c.anyLeft = skipped, true
		return e.evalOperand(n.Right, f, c, r, depth+1)
	}
	// A later test of what the left operand read tells which path was
	// taken, while the values it read are in place.
	e.witness(n, &skipped)
	e.witness(n, f)
	right := e.eval(n.Right, f, r, depth+1)
	// A value the same assignment produced earlier may arrive on
	// the path that skips it: its test then says nothing of it.
	reached := skipped.vars.value(stored.Var.(*syntax.Variable).Name)
	produced := Value{Expr: syntax.UnwrapParens(stored.Value)}
	if reached.Expr == produced.Expr || reached.Expr == nil && reached.origins() != nil && (reached.origins().full || reached.origins().holds(&Value{Expr: produced.Expr, NonFalse: true, NonNull: true})) {
		if r.stale == nil {
			r.stale = map[*syntax.Assign]bool{}
		}
		r.stale[stored] = true
	}
	// Where this operand is skipped the variable keeps what it
	// held: a value that is not false or null there, joined with
	// one this operand's test vouches for, is neither (see
	// refineAssigned). A variable nothing assigned is null.
	// Nor is one that passed this test on an earlier turn, where
	// the left operand skips it since (see relation).
	name := stored.Var.(*syntax.Variable).Name
	kept, tracked := skipped.vars.lookup(name)
	held := skipped.relates(n)
	notFalse, notNull := kept.NonFalse || !tracked && skipped.definite || held&relatedFalse != 0, kept.NonNull || held&relatedNull != 0
	ran, left := uint8(0), uint8(0)
	if cmp, decides := compares(n.Left); decides && (cmp.right != nil || len(e.types.TypeOf(cmp.left).Classes()) == 0) {
		// Where the operand ran, the left operand does not skip
		// it while what it read stays in place.
		if !e.rebinds(n.Right, n.Left, f) {
			ran = relatedFalse | relatedNull
		}
		if notFalse {
			left |= relatedFalse
		}
		if notNull {
			left |= relatedNull
		}
	}
	skipped.relate(n, left)
	f.relate(n, ran)
	if !c.last {
		// The chain goes on: the paths that left it before this operand
		// stay apart. What holds of the variable unless this operand was
		// skipped is not recorded: only the outermost operation is refined
		// as a whole (see refineAssigned), and a later test finds the
		// operation that tested last only at the first operand (see ran).
		c.left, c.anyLeft = skipped, true
		return right
	}
	e.keepRun(n, f, c, &skipped, r)
	*f, c.left, c.anyLeft = rejoin(skipped, *f, r), frame{}, false
	if notFalse || notNull {
		joined := f.vars.value(name)
		joined.setUnlessFacts(n, false, false, notFalse, notNull)
		f.setVar(name, joined)
		if r.chainRan == n && r.chainLeaves {
			// What holds of every path holds of those that left.
			left := r.chainLeft.vars.value(name)
			left.setUnlessFacts(n, false, false, notFalse, notNull)
			r.chainLeft.setVar(name, left)
		}
	}
	return right
}

// evalUnary evaluates a unary operator or a cast.
func (e *Env) evalUnary(n *syntax.Unary, f *frame, r *scopeResult, depth int) Value {
	v := e.eval(n.Expr, f, r, depth+1)
	v.setInterval(unaryInts(n.Op.Kind, v))
	if n.Op.Kind == syntax.TStringCast && !v.plain {
		e.implicit(n, f, r)
	}
	v.Expr = n
	v.Identity = 0
	if n.Op.Kind != syntax.TArrayCast {
		v.edit(func(x valueExt) valueExt { x.upload, x.scalars = 0, false; return x })
	}
	switch n.Op.Kind {
	case syntax.TExclaim, syntax.TIntCast, syntax.TDoubleCast, syntax.TBoolCast, syntax.TMinus, syntax.TPlus:
		v.Safe |= everyContext
	}
	return v
}
