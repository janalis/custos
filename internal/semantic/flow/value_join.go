package flow

import (
	"cmp"

	"github.com/janalis/custos/internal/php/syntax"
)

func merge(a, b Value) Value {
	v, x := merged(a, b)
	v.ext = derived(a.ext, x)
	return v
}

// merged returns the join of a and b without its extension, and the
// extension apart, for a caller to complete before installing it.
func merged(a, b Value) (Value, valueExt) {
	// A value without request data has nothing to escape: it is neutral for
	// the escaping proof of the other operand, whether or not it is known.
	sa, sb := a.Safe, b.Safe
	ua, ub := a.upload(), b.upload()
	ca, cb := a.scalars(), b.scalars()
	switch {
	case len(a.Sources) == 0 && len(b.Sources) == 0:
		sa, sb, ua, ub, ca, cb = allContexts, allContexts, 0, 0, false, false
	case len(a.Sources) == 0:
		sa, ua, ca = allContexts, ub, cb
	case len(b.Sources) == 0:
		sb, ub, cb = allContexts, ua, ca
	}
	v := Value{Complete: a.Complete && b.Complete, Safe: sa & sb, NonFalse: a.NonFalse && b.NonFalse, NonNull: a.NonNull && b.NonNull}
	x := valueExt{headerMask: a.headerMask() & b.headerMask()}
	if a.lengthKnown() && b.lengthKnown() && a.length() == b.length() {
		x.length, x.lengthKnown = a.length(), true
	}
	if ta, tb := truthOutcomes(a), truthOutcomes(b); ta != 0 && tb != 0 {
		x.truth = ta | tb
	}
	x.interval = joinInts(a, b)
	if sameScalar(a.literal(), b.literal()) {
		x.literal = a.literal()
	}
	if a.storedIdentity() == b.storedIdentity() {
		x.storedIdentity = a.storedIdentity()
	}
	if sameRecord(a.record(), b.record()) {
		x.record = a.record()
	}
	switch pa, pb := a.pinned(), b.pinned(); {
	case pa == pb:
		x.pinned = pa
	case pa != nil && pb != nil && sameProducer(*pa, *pb):
		// Two tests narrowed the same binding, seen at two points (two
		// branches, two turns of a loop): either path held one of them.
		held := merge(*pa, *pb)
		x.pinned = &held
	}
	x.elements = common(a.elements(), b.elements())
	x.targets = joinCallableValues(a, b)
	x.returned = joinReturned(a.returned(), b.returned())
	// Text of the program joined with a matched label is text of the program.
	x.matched = (a.matched() || b.matched()) && (a.matched() || a.written()) && (b.matched() || b.written())
	x.entry = a.entry() && b.entry()
	x.replaced = a.replaced() || b.replaced()
	x.scalars = ca && cb
	if ua == ub {
		x.upload = ua
	}
	v.plain, v.deep = a.plain && b.plain, a.deep && b.deep
	switch {
	case a.Expr == b.Expr:
		v.Expr = a.Expr
	case x.pinned != nil && sameLiteral(a.Expr, b.Expr):
		// Two tests of the same literal: the binding holds it on both.
		v.Expr = a.Expr
	}
	if a.Invalidated == b.Invalidated {
		v.Invalidated = a.Invalidated
	} else {
		v.Invalidated = ^uint32(0)
	}
	if a.Identity == b.Identity {
		v.Identity = a.Identity
	}
	var whole bool
	if v.Sources, whole = union(a.Sources, b.Sources); !whole {
		v.Complete = false
	}
	return v, x
}

// union joins two source lists, each in the order of before, without
// repeating a source. It returns a itself when b adds nothing, so that a
// value joined again with what it already holds stays recognizably the
// same; the result never shares spare capacity a later append could write
// to. Sources past MaxSources are dropped, which the second result reports.
func union(a, b []Source) ([]Source, bool) {
	switch {
	case len(b) == 0 || len(a) == len(b) && &a[0] == &b[0]:
		return a[:len(a):len(a)], true
	case len(a) == 0:
		return b[:len(b):len(b)], true
	}
	i, j := 0, 0
	for ; j < len(b); j++ {
		for i < len(a) && before(a[i], b[j]) {
			i++
		}
		if i == len(a) || a[i] != b[j] {
			break
		}
	}
	if j == len(b) {
		return a[:len(a):len(a)], true
	}
	out := make([]Source, 0, min(len(a)+len(b), MaxSources))
	i, j = 0, 0
	for i < len(a) || j < len(b) {
		var next Source
		switch {
		case j == len(b) || i < len(a) && before(a[i], b[j]):
			next = a[i]
			i++
		case i == len(a) || before(b[j], a[i]):
			next = b[j]
			j++
		default:
			next = a[i]
			next.ValuesOnly = a[i].ValuesOnly && b[j].ValuesOnly
			next.Keys = a[i].Keys || b[j].Keys
			next.htmlDecoded = a[i].htmlDecoded || b[j].htmlDecoded
			i++
			j++
		}
		if len(out) == MaxSources {
			return out, false
		}
		out = append(out, next)
	}
	return out, true
}

// before orders sources: by position, then by what distinguishes two sources
// at one position (a parameter, another file).
func before(a, b Source) bool {
	if a.Span.Start != b.Span.Start {
		return a.Span.Start < b.Span.Start
	}
	return cmp.Or(cmp.Compare(a.Span.End, b.Span.End), cmp.Compare(a.Parameter, b.Parameter), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Kind, b.Kind)) < 0
}

// equal reports two values that hold the same facts. Element sets are
// compared by identity, which merge keeps when nothing changes.
func equal(v, w Value) bool {
	if v.plain != w.plain || v.deep != w.deep || v.Complete != w.Complete || v.Safe != w.Safe || v.NonFalse != w.NonFalse || v.NonNull != w.NonNull || v.Expr != w.Expr || v.Identity != w.Identity || v.Invalidated != w.Invalidated || len(v.Sources) != len(w.Sources) {
		return false
	}
	if v.ext != w.ext && !sameExt(v.ext, w.ext) {
		return false
	}
	if len(v.Sources) > 0 && &v.Sources[0] == &w.Sources[0] {
		return true
	}
	for i, s := range v.Sources {
		if s != w.Sources[i] {
			return false
		}
	}
	return true
}

// sameExt reports two extensions that hold the same facts, as equal does.
func sameExt(a, b *valueExt) bool {
	var none valueExt
	if a == nil {
		a = &none
	}
	if b == nil {
		b = &none
	}
	if a.truth != b.truth || a.storedIdentity != b.storedIdentity || !sameRecord(a.record, b.record) || !sameScalar(a.literal, b.literal) || !sameReturned(a.returned, b.returned) || !sameCallableTargets(a.targets, b.targets) || !sameInts(a.interval, b.interval) || a.tested != b.tested || a.pinned != b.pinned || a.unless != b.unless || a.unlessFalse != b.unlessFalse || a.unlessNull != b.unlessNull || a.skippedFalse != b.skippedFalse || a.skippedNull != b.skippedNull || a.matched != b.matched || a.entry != b.entry || a.replaced != b.replaced {
		return false
	}
	return a.headerMask == b.headerMask && a.lengthKnown == b.lengthKnown && (!a.lengthKnown || a.length == b.length) && a.elements == b.elements && sameOrigins(a.origins, b.origins) && a.upload == b.upload && a.scalars == b.scalars
}

// sameLiteral reports whether a and b are literals of one kind and value:
// 1 and '1' differ for an identity test.
func sameLiteral(a, b syntax.Expr) bool {
	la, okA := syntax.UnwrapParens(a).(*syntax.Literal)
	lb, okB := syntax.UnwrapParens(b).(*syntax.Literal)
	if !okA || !okB || la.LitKind != lb.LitKind {
		return false
	}
	ta, knownA := literalText(la)
	tb, knownB := literalText(lb)
	return knownA && knownB && ta == tb
}

// unpinned replaces an operand pinned to a literal by the binding the test
// narrowed when the other operand still holds what that binding held: the
// join then keeps every fact of the binding, not only its producer. A pin
// is a narrowing, so replacing it is always sound; it is kept otherwise
// because the literal says more than the binding.
func unpinned(a, b Value) (Value, Value) {
	if held := a.pinned(); held != nil && held != b.pinned() && sameProducer(*held, b) {
		a = *held
	}
	if held := b.pinned(); held != nil && held != a.pinned() && sameProducer(*held, a) {
		b = *held
	}
	return a, b
}

// sameProducer reports whether v holds what held held: the same producing
// expression, or, when the paths disagreed on it, the same producers.
func sameProducer(held, v Value) bool {
	if held.Expr != nil {
		return held.Expr == v.Expr
	}
	return v.Expr == nil && held.origins() != nil && sameOrigins(held.origins(), v.origins())
}
