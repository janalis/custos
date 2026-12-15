package infer

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/types"
)

// HeldType is the type expr holds where it stands. The target of an
// assignment holds what it is assigned rather than what it held before:
// a variable, and an element of an array (or of nothing yet, which the
// write makes an array). A property declared with a native type holds that
// type, which PHP converts the value to; an element of an object or a
// string keeps the type reading it gives.
func (e *Env) HeldType(expr syntax.Expr) types.Type {
	a := syntax.AssignmentOf(e.File, expr)
	if a == nil {
		return e.TypeOf(expr)
	}
	switch n := expr.(type) {
	case *syntax.Variable:
		return e.TypeOf(a)
	case *syntax.ArrayDimFetch:
		if base := e.TypeOf(n.Var); base.IsUnknown() || base.IsArrayLike() {
			return e.TypeOf(a)
		}
	case *syntax.PropertyFetch, *syntax.StaticPropertyFetch:
		if t := e.nativePropertyType(expr); !t.IsUnknown() {
			return t
		}
		return e.TypeOf(a)
	}
	return e.TypeOf(expr)
}

// nativePropertyType is the native type the property fetch expr is
// declared with, unnarrowed; unknown when any class it may read lacks one.
func (e *Env) nativePropertyType(expr syntax.Expr) types.Type {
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
		classes := e.memberClasses(e.chainReceiver(n.Var, n.NullSafe), has)
		if trait := e.traitThis(n.Var); trait != "" {
			classes = []string{trait}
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
		ts = append(ts, e.bindMember(e.parsedType(o.p.Type), o.p.Class, o.p.TypeClass, o.cls))
	}
	if len(ts) == 0 {
		return types.Unknown
	}
	return types.Union(ts...)
}
