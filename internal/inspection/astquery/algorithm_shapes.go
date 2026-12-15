package astquery

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// The shapes below are the strict, written forms the algorithm rules
// (Complexity group) match: no parentheses are looked through and no
// resolution is involved.

// BareVariableName returns the name of n when it is a simple `$name`
// variable, without looking through parentheses; "" for anything else,
// dynamic variables included.
func BareVariableName(n syntax.Node) string {
	name, _ := PlainVariableName(n)
	return name
}

// StatementList returns the statements of a block, or s alone.
func StatementList(s syntax.Stmt) []syntax.Stmt {
	if block, ok := s.(*syntax.Block); ok {
		return block.Stmts
	}
	return []syntax.Stmt{s}
}

// SoleStatement returns the one statement of a block holding exactly one,
// s itself when it is not a block, and nil otherwise.
func SoleStatement(s syntax.Stmt) syntax.Stmt {
	if block, ok := s.(*syntax.Block); ok {
		if len(block.Stmts) != 1 {
			return nil
		}
		return block.Stmts[0]
	}
	return s
}

// PlainAssign returns n as a plain `=` assignment by value, nil otherwise.
func PlainAssign(n syntax.Node) *syntax.Assign {
	a, ok := n.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

// PlainAssignStmt returns the plain `=` assignment by value that the
// expression statement s holds, nil otherwise.
func PlainAssignStmt(s syntax.Stmt) *syntax.Assign {
	statement, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return PlainAssign(statement.Expr)
}

// FunctionParts returns the body, parameters and by-reference flag of a
// function, method or closure. Anything else yields no body and true, so
// that a caller rejecting reference-returning callables rejects it too.
func FunctionParts(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch fn := n.(type) {
	case *syntax.Function:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Method:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Closure:
		return fn.Body, fn.Params, fn.ByRef
	}
	return nil, nil, true
}

// LiteralIndex reports whether e is `$name[raw]`: a bracket fetch on the
// simple variable name with the integer literal written as raw.
func LiteralIndex(e syntax.Expr, name, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || BareVariableName(dim.Var) != name {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
}

type ticksKey struct{}

// DeclaresTicks reports whether file holds a `declare(ticks=…)` directive,
// which runs a tick function between statements; the scan is made once per
// file.
func DeclaresTicks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

type observableSourceKey struct{}

// ObservableSource reports whether code in file can observe where it runs:
// a `__LINE__` constant or a `declare(ticks=…)` directive. A rewrite that
// moves or merges statements would change what such a file sees, so the
// algorithm rules leave it alone. The scan is made once per file.
func ObservableSource(file *syntax.File) bool {
	return file.Memo(observableSourceKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
