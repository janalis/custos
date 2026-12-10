package flow

import (
	"slices"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// rebinds reports that evaluating x may write a variable tested reads: the
// target of an assignment or a step, or an argument a callee may take by
// reference. An earlier fact about that variable then describes a value that
// may be gone.
//
// A call written in x may also run code that writes a variable tested reads
// when that variable is bound to storage such code reaches: a static
// variable the function assigns, a global, a reference.
func (e *Env) rebinds(x, tested syntax.Expr, f *frame) bool {
	found := false
	calls := false
	syntax.Inspect(x, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall, *syntax.New:
			calls = true
		}
		return !calls
	})
	// Only then may a variable tested reads be written by other code:
	// one bound to a reference, or a static variable the function assigns.
	r := e.scopes[e.enclosingScope(tested)]
	if calls && r != nil {
		for name := range f.aliased {
			found = found || e.reads(r, tested, name)
		}
		for name, known := range r.statics {
			found = found || known.state != staticKept && e.reads(r, tested, name)
		}
	}
	mentions := func(written syntax.Expr) {
		if name := rootVariable(written); name != "" {
			found = found || e.reads(r, tested, name)
		}
	}
	syntax.Inspect(x, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Assign:
			mentions(n.Var)
		case *syntax.IncDec:
			mentions(n.Var)
		case *syntax.ArgList:
			params, _, known := e.declaration(n.Parent())
			position := 0
			for _, x := range n.Args {
				a, ok := x.(*syntax.Arg)
				if !ok {
					continue
				}
				// Only a resolved by-value parameter proves a read.
				read := false
				for i, param := range params {
					if a.Name == nil && i == position || a.Name != nil && param.Name == a.Name.Value {
						read = known && !param.ByRef && !a.Unpack && !a.ByRef
					}
				}
				if a.Name == nil {
					position++
				}
				if !read {
					mentions(a.Value)
				}
			}
		}
		return !found
	})
	return found
}

// refineAssigned applies what a condition with a known outcome says about a
// value it assigns in place (`($u = f()) !== false`) to that producer alone:
// other producers of the variable reached the read without this test.
//
// Whatever reaches the read, the fact holds of it unless the operand was
// skipped: the binding keeps it for a later test of the left operand to
// settle (see ran).
func (e *Env) refineAssigned(operation *syntax.Binary, f *frame, truth bool) {
	cond := operation.Right
	stored := assignedInPlace(cond)
	if stored == nil {
		return
	}
	name := stored.Var.(*syntax.Variable).Name
	produced := syntax.UnwrapParens(stored.Value)
	alone := frame{owner: f.owner}
	alone.resetVars()
	alone.setVar(name, Value{Complete: true, Expr: produced})
	e.refine(cond, &alone, truth)
	fact := alone.vars.value(name)
	v, tracked := f.vars.lookup(name)
	if !(fact.NonFalse || fact.NonNull) || !tracked {
		return
	}
	if v.unless() == operation && (fact.NonFalse && v.skippedFalse() || fact.NonNull && v.skippedNull()) {
		// The value the skipped operand left in place passed the same test.
		f.excluding(name, v, fact.NonFalse && v.skippedFalse(), fact.NonNull && v.skippedNull())
		v = f.vars.value(name)
	}
	v.setUnlessFacts(operation, fact.NonFalse, fact.NonNull, false, false)
	f.setVar(name, v)
	if e.scopes[syntax.EnclosingVariableScopeIn(e.file, stored)].stale[stored] || v.Expr != nil || v.origins() == nil {
		return
	}
	n := &originSet{items: append([]Origin(nil), v.origins().items...), full: v.origins().full, compressed: v.origins().compressed, other: v.origins().other}
	for i, o := range n.items {
		if syntax.UnwrapParens(o.Expr) == produced {
			n.items[i] = Origin{o.Expr, o.NonFalse || fact.NonFalse, o.NonNull || fact.NonNull}
		}
	}
	v.setOrigins(finishOrigins(n, f.owner, v.origins()))
	f.setVar(name, v)
}

// assignedInPlace finds the plain assignment a condition tests directly:
// the condition itself, under negations, an operand of a comparison, or the
// first argument of a type predicate.
func assignedInPlace(cond syntax.Expr) *syntax.Assign {
	switch n := syntax.UnwrapParens(cond).(type) {
	case *syntax.Assign:
		if guarded(n) != nil {
			return n
		}
	case *syntax.Unary:
		if n.Op.Kind == syntax.TExclaim {
			return assignedInPlace(n.Expr)
		}
	case *syntax.Binary:
		switch n.Op.Kind {
		case syntax.TIsIdentical, syntax.TIsNotIdentical, syntax.TIsEqual, syntax.TIsNotEqual:
			if stored := assignedInPlace(n.Left); stored != nil {
				return stored
			}
			return assignedInPlace(n.Right)
		}
	case *syntax.FuncCall:
		name, named := n.Name.(*syntax.Name)
		if !named || n.Args == nil || len(n.Args.Args) != 1 {
			return nil
		}
		switch strings.ToLower(strings.TrimPrefix(name.Value, `\`)) {
		case "is_string", "is_array", "is_int", "is_integer", "is_long", "is_float", "is_double", "is_numeric",
			"is_object", "is_resource", "is_iterable", "is_countable", "is_callable", "is_bool", "is_null":
			if arg, ok := n.Args.Args[0].(*syntax.Arg); ok && arg.Name == nil && !arg.Unpack && !arg.ByRef {
				if stored, ok := syntax.UnwrapParens(arg.Value).(*syntax.Assign); ok && guarded(stored) != nil {
					return stored
				}
			}
		}
	}
	return nil
}

// reads reports that tested, an expression of the scope r follows (nil
// when none is), reads the plain variable name. Spans nest, so that is a read of name starting
// within tested: an index of the scope answers it in logarithmic time,
// where a chain of conditions asks it of each of its left sides.
func (e *Env) reads(r *scopeResult, tested syntax.Expr, name string) bool {
	span := tested.Span()
	if r == nil || r.readIndex == nil && span.Len() < 1024 {
		// An ordinary condition is read faster than the scope is indexed.
		found := false
		syntax.Inspect(tested, func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok && v.NameExpr == nil && v.Name == name {
				found = true
			}
			return !found
		})
		return found
	}
	if r.readIndex == nil {
		r.readIndex = map[string][]uint32{}
		index := func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok && v.NameExpr == nil {
				r.readIndex[v.Name] = append(r.readIndex[v.Name], v.Span().Start)
			}
			return true
		}
		if r.scope != nil {
			syntax.Inspect(r.scope, index)
		} else {
			syntax.InspectFile(e.file, index)
		}
		for _, offsets := range r.readIndex {
			slices.Sort(offsets)
		}
	}
	offsets := r.readIndex[name]
	i, _ := slices.BinarySearch(offsets, span.Start)
	return i < len(offsets) && offsets[i] < span.End
}

// enclosingScope returns the variable scope of n, as
// syntax.EnclosingVariableScope does, remembering it for each node it
// climbs through: the left sides of a chain of conditions, asked about one
// after another, would each climb the whole chain again.
func (e *Env) enclosingScope(n syntax.Node) syntax.Node {
	if e.enclosing == nil {
		e.enclosing = map[syntax.Node]syntax.Node{}
	}
	var climbed []syntax.Node
	var scope syntax.Node
	for at := n; ; {
		if known, ok := e.enclosing[at]; ok {
			scope = known
			break
		}
		climbed = append(climbed, at)
		parent := at.Parent()
		if parent == nil || syntax.IsVariableScope(parent) {
			scope = parent
			break
		}
		at = parent
	}
	for _, at := range climbed {
		e.enclosing[at] = scope
	}
	return scope
}
