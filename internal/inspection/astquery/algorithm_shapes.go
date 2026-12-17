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

// AppendTarget reports whether e is `$name[]` written plainly: a bracket
// fetch without key on the simple variable name.
func AppendTarget(e syntax.Expr, name string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && fetch.Dim == nil && BareVariableName(fetch.Var) == name
}

// LiteralIndex reports whether e is `$name[raw]`: a bracket fetch on the
// simple variable name with the integer literal written as raw.
func LiteralIndex(e syntax.Expr, name, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || BareVariableName(dim.Var) != name {
		return false
	}
	return IntLiteral(dim.Dim, raw)
}

// VariableIndex reports whether e is `$name[$index]`: a bracket fetch on the
// simple variable name with the simple variable index as its key.
func VariableIndex(e syntax.Expr, name, index string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && BareVariableName(fetch.Var) == name && BareVariableName(fetch.Dim) == index
}

// CountingLoop returns the index variable of a loop written
// `for ($i = start; $i < $limit; $i++)`, "" for any other header. An empty
// start stands for the integer literal `0`, any other value for the simple
// variable of that name.
func CountingLoop(loop *syntax.For, limit, start string) string {
	return countingLoop(loop, limit, func(init syntax.Expr) bool {
		if start == "" {
			return IntLiteral(init, "0")
		}
		return BareVariableName(init) == start
	})
}

// CountingLoopAfter returns the index variable of a loop written
// `for ($j = $outer + 1; $j < $limit; $j++)`, "" for any other header. An
// empty outer stands for the start `$j = 0`.
func CountingLoopAfter(loop *syntax.For, limit, outer string) string {
	return countingLoop(loop, limit, func(init syntax.Expr) bool {
		if outer == "" {
			return IntLiteral(init, "0")
		}
		return NextIndex(init, outer)
	})
}

// countingLoop returns the index of a one-variable counting loop up to
// $limit whose initial value start accepts.
func countingLoop(loop *syntax.For, limit string, start func(syntax.Expr) bool) string {
	if len(loop.Init) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || !start(init.Value) {
		return ""
	}
	index := BareVariableName(init.Var)
	if !CountingHeader(loop, index, limit) {
		return ""
	}
	return index
}

// CountingHeader reports whether the condition and step of loop are exactly
// `$index < $bound` and `$index++`, whatever its initialization.
func CountingHeader(loop *syntax.For, index, bound string) bool {
	if len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return false
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || BareVariableName(condition.Left) != index || BareVariableName(condition.Right) != bound {
		return false
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	return ok && step.Op.Kind == syntax.TInc && BareVariableName(step.Var) == index
}

// NextIndex reports whether e is `$start + 1`.
func NextIndex(e syntax.Expr, start string) bool {
	sum, ok := e.(*syntax.Binary)
	return ok && sum.Op.Kind == syntax.TPlus && BareVariableName(sum.Left) == start && IntLiteral(sum.Right, "1")
}

// InclusiveWidth reports whether e is `$last - $first + 1`, the length of the
// inclusive range between two simple variables.
func InclusiveWidth(e syntax.Expr, last, first string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !IntLiteral(sum.Right, "1") {
		return false
	}
	difference, ok := sum.Left.(*syntax.Binary)
	return ok && difference.Op.Kind == syntax.TMinus && BareVariableName(difference.Left) == last && BareVariableName(difference.Right) == first
}

// EnclosingForeach returns the innermost foreach loop around n within its
// callable, nil when there is none.
func EnclosingForeach(n syntax.Node) *syntax.Foreach {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if loop, ok := p.(*syntax.Foreach); ok {
			return loop
		}
	}
	return nil
}

// InsideConditional reports whether n sits inside an if, elseif or else
// branch or a switch case of its callable.
func InsideConditional(n syntax.Node) bool {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.Case:
			return true
		}
	}
	return false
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
