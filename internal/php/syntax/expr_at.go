package syntax

// PathAt returns the nodes of f whose span holds offset (start included,
// end excluded), outermost first: each one holds the next.
func PathAt(f *File, offset uint32) []Node {
	var path []Node
	InspectFile(f, func(n Node) bool {
		span := n.Span()
		if offset < span.Start || offset >= span.End {
			return false
		}
		path = append(path, n)
		return true
	})
	return path
}

// ExprAt returns the narrowest expression of f whose span holds offset,
// leaving out names, identifiers and arguments: the call, fetch or
// reference they belong to is the expression with a type. Nil when there is
// none.
func ExprAt(f *File, offset uint32) Expr {
	var expr Expr
	for _, n := range PathAt(f, offset) {
		switch n.(type) {
		case *Identifier, *Name, *Arg, *ArgList:
			continue
		}
		if e, ok := n.(Expr); ok {
			if expr == nil || n.Span().End-n.Span().Start < expr.Span().End-expr.Span().Start {
				expr = e
			}
		}
	}
	return expr
}

// AssignmentOf returns the assignment of f whose target is variable e,
// nil when there is none: e there holds the value the assignment yields.
// A property or element keeps the type it is declared with, whatever it is
// assigned.
func AssignmentOf(f *File, e Expr) *Assign {
	if _, ok := e.(*Variable); !ok {
		return nil
	}
	for _, n := range PathAt(f, e.Span().Start) {
		if a, ok := n.(*Assign); ok && a.Var == e {
			return a
		}
	}
	return nil
}
