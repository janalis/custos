package astquery

import "github.com/janalis/custos/internal/php/syntax"

// NextEcho returns the expression echoed by the statement right after s
// when that statement echoes exactly one, without parentheses; nil
// otherwise.
func NextEcho(f *syntax.File, s syntax.Stmt) syntax.Expr {
	next, ok := NextStmt(f, s)
	if !ok {
		return nil
	}
	echo, ok := next.(*syntax.Echo)
	if !ok || len(echo.Exprs) != 1 {
		return nil
	}
	return syntax.UnwrapParens(echo.Exprs[0])
}
