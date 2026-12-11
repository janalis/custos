package flow

import "sync/atomic"

// agree keeps an operation every path performed; its success must hold on each.
func agree(a, b State) (State, bool) {
	if a.Operation != b.Operation || a.Span != b.Span {
		return State{}, false
	}
	a.Successful = a.Successful && b.Successful
	a.closeChecked = a.closeChecked && b.closeChecked
	return a, true
}

// rejoin joins a path that split off inside an expression into the first
// one, charging the frame copied for it and the join to the scope's budget.
func rejoin(first, second frame, r *scopeResult) frame {
	_, work := first.absorb(second)
	r.copies += work + len(second.vars) + len(second.states)
	return first
}

// rejoinSeen is rejoin for a frame that absorbs path after path, as the
// paths that leave a chain early are: seen remembers, for a binding a join
// left as it was, what it was offered then. A binding that still holds
// that, offered the same again, is left as it is: such a join depends on
// the two values only, and gives the same again.
func rejoinSeen(first, second frame, r *scopeResult, seen *joinSeen) frame {
	if len(first.vars) < seenJoinsFrom {
		// Few bindings cost less to join again than to remember. What
		// is remembered stays true meanwhile (see above).
		return rejoin(first, second, r)
	}
	if *seen == nil {
		*seen = joinSeen{}
	}
	_, work := first.absorbSeen(second, false, *seen)
	r.copies += work + len(second.vars) + len(second.states)
	return first
}

// seenJoinsFrom is the number of bindings from which rejoinSeen remembers
// what each absorbed.
const seenJoinsFrom = 64

// checkSeenJoins makes rejoinSeen join again what it would leave as it is,
// counting those joins in seenChecked, and panic when one changes the
// binding. Only tests set it.
var (
	checkSeenJoins atomic.Bool
	seenChecked    atomic.Int64
)

// joinSeen maps a binding to what a join that left it as it was offered,
// and what it held.
type joinSeen map[string]seenJoin

type seenJoin struct{ absorbed, result Value }

// absorb joins another path into the frame in place. It reports whether the
// frame changed and the work done, in bindings visited and sources compared.
func (f *frame) absorb(b frame) (bool, int) {
	return f.absorbAt(b, false)
}

func (f *frame) absorbAt(b frame, head bool) (bool, int) {
	return f.absorbSeen(b, head, nil)
}

func (f *frame) absorbSeen(b frame, head bool, seen joinSeen) (bool, int) {
	changed, work, shared := false, len(f.vars)+len(f.states), 0
	// What relates two variables is joined from what each path holds of
	// them, before their values are.
	if len(f.related)+len(b.related) > 0 && f.correlated(b) {
		changed = true
	}
	check := checkSeenJoins.Load()
	for k, vCell := range f.vars {
		v := vCell.Value
		w, ok := b.vars.lookup(k)
		if ok {
			shared++
		}
		if ok && equal(v, w) && (len(v.Sources) > 0 || v.Safe == allContexts && v.upload() == 0 && !v.scalars()) {
			// Joining a value with itself leaves it as it is, once a value
			// without request data has the form a join gives it.
			continue
		}
		if len(v.Sources) > 0 && len(w.Sources) > 0 && &v.Sources[0] != &w.Sources[0] {
			work += (len(v.Sources) + len(w.Sources)) / 2
		}
		s, known := seen[k]
		again := known && ok && equal(v, s.result) && equal(w, s.absorbed)
		if again && !check {
			continue
		}
		if again {
			seenChecked.Add(1)
		}
		held, offered := v, w
		v, w = unpinned(v, w)
		m, x := merged(v, w)
		if head {
			x.interval = widenInterval(v, x.interval, m.Expr)
		}
		x.correlate(v, w)
		if !ok && b.definite && !reserved(k) {
			// The other path never assigned the variable: it is null there.
			m.NonFalse, m.plain, m.deep = v.NonFalse, v.plain, v.deep
		}
		x.origins = origins(v, w, f.owner)
		// The join rebuilds the interval, targets and elements it holds:
		// when they hold what v did, and the rest of the join too, v stays
		// as it is, without an extension equal to its own being allocated.
		// Otherwise the join differs from v in its extension or elsewhere.
		if m.ext = held.ext; sameExt(held.ext, &x) && equal(m, held) {
			if seen != nil && ok && x.origins == held.origins() {
				// The producers v held were kept as they were: the
				// join read nothing of the scope's origin budget,
				// which may compact a set it builds anew.
				seen[k] = seenJoin{offered, held}
			}
			continue
		}
		if again {
			panic("flow: joining " + k + " again with what it absorbed changed it")
		}
		m.ext = derived(held.ext, x)
		f.setVar(k, m)
		changed = true
	}
	if shared < len(b.vars) {
		work += len(b.vars)
		for k, vCell := range b.vars {
			v := vCell.Value
			if _, ok := f.vars[k]; ok {
				continue
			}
			m := merge(Value{}, v)
			m.setOrigins(origins(Value{}, v, f.owner))
			if f.definite && !reserved(k) {
				m.NonFalse, m.plain, m.deep = v.NonFalse, v.plain, v.deep
			}
			f.setVar(k, m)
			changed = true
		}
	}
	for k, v := range f.states {
		if common, ok := agree(v, b.states[k]); !ok {
			delete(f.states, k)
			changed = true
		} else if common != v {
			f.states[k] = common
			changed = true
		}
	}
	if f.definite && !b.definite || !f.wild && b.wild {
		f.definite, f.wild = f.definite && b.definite, true && (f.wild || b.wild)
		changed = true
	}
	// A definite binding one path lacks, or holds otherwise, may not hold.
	for k, group := range f.aliased {
		if other, both := b.aliased[k]; group >= aliasGroup && (!both || other == aliasHeld) {
			f.alias(k, aliasAny)
			changed = true
		}
	}
	for k, group := range b.aliased {
		mine, both := f.aliased[k]
		if group >= aliasGroup && (!both || mine == aliasHeld) {
			// The names it is bound with on the other path may not be either.
			f.alias(k, group)
			group = aliasAny
		}
		f.alias(k, group)
		changed = changed || !both || f.aliased[k] != mine
	}
	return changed, work
}

// correlate gives the join of two paths what both know of a binding through
// a short-circuit operation: that its left operand read the binding last,
// and what holds of the binding unless its right operand was skipped.
func (x *valueExt) correlate(a, b Value) {
	if a.tested() == b.tested() {
		x.tested = a.tested()
	}
	if a.unless() == b.unless() {
		x.unless = a.unless()
		x.unlessFalse, x.unlessNull = a.unlessFalse() && b.unlessFalse(), a.unlessNull() && b.unlessNull()
		x.skippedFalse, x.skippedNull = a.skippedFalse() && b.skippedFalse(), a.skippedNull() && b.skippedNull()
	}
}
