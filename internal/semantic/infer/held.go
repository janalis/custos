package infer

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/types"
)

// HeldType is the type expr holds where it stands. The target of an
// assignment holds what it is assigned rather than what it held before:
// a variable, and an element of an array or of what the write makes one
// (nothing yet, null, or mixed). A property declared with a native type
// holds its declared type, which PHP converts the value to; an element of
// an object or a string keeps the type reading it gives.
func (e *Env) HeldType(expr syntax.Expr) types.Type {
	a := syntax.AssignmentOf(e.File, expr)
	if a == nil {
		return e.TypeOf(expr)
	}
	switch n := expr.(type) {
	case *syntax.Variable:
		return e.TypeOf(a)
	case *syntax.ArrayDimFetch:
		if base := e.TypeOf(n.Var).Without("null", "mixed"); base.IsUnknown() || base.IsArrayLike() {
			return e.TypeOf(a)
		}
	case *syntax.PropertyFetch, *syntax.StaticPropertyFetch:
		if t := e.declaredPropertyType(expr); !t.IsUnknown() {
			return t
		}
		return e.TypeOf(a)
	}
	return e.TypeOf(expr)
}

// declaredPropertyType is the type the property fetch expr is declared
// with, unnarrowed (its PHPDoc refining it outside the native
// environment); unknown when a class it may read declares no native type.
func (e *Env) declaredPropertyType(expr syntax.Expr) types.Type {
	type owner struct {
		p   *index.Property
		cls string
	}
	var owners []owner
	switch n := expr.(type) {
	case *syntax.PropertyFetch:
		id, ok := n.Name.(*syntax.Identifier)
		if !ok {
			return types.Unknown
		}
		has := func(c string) bool { return e.Index.FindProperty(c, id.Value, e.PHP) != nil }
		var classes []string
		switch trait := e.traitThis(n.Var); {
		case trait != "" && has(trait):
			classes = []string{trait} // a trait's own property, whatever class it requires
		case trait != "" && e.native:
			// The classes a trait requires are PHPDoc, which PHP never
			// enforces.
			return types.Unknown
		default:
			classes = e.memberClasses(e.chainReceiver(n.Var, n.NullSafe), has)
		}
		for _, cls := range classes {
			c := strings.TrimPrefix(cls, `\`)
			owners = append(owners, owner{e.Index.FindProperty(c, id.Value, e.PHP), c})
		}
	case *syntax.StaticPropertyFetch:
		cls := e.classRef(n.Class)
		if cls == "" {
			cls = e.traitSelf(n.Class)
		}
		if v, ok := n.Name.(*syntax.Variable); ok && cls != "" {
			owners = append(owners, owner{e.Index.FindProperty(cls, v.Name, e.PHP), cls})
		}
	}
	ts := make([]types.Type, 0, len(owners))
	for _, o := range owners {
		if o.p == nil || o.p.Type == "" {
			return types.Unknown
		}
		t := e.propType(o.p, o.cls)
		// PHPDoc refining a nullable declaration may leave its null out.
		if declared := e.parsedType(o.p.Type); declared.IsNullable() && !t.IsNullable() {
			t = types.Union(t, types.Null)
		}
		ts = append(ts, t)
	}
	if len(ts) == 0 {
		return types.Unknown
	}
	return types.Union(ts...)
}
