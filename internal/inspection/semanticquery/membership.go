package semanticquery

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// StrictMembershipArguments accepts the positional, strict builtin form only.
func StrictMembershipArguments(ctx *analysis.Context, call *syntax.FuncCall) []*syntax.Arg {
	native, _ := GlobalCall(ctx, call, "in_array")
	if native == nil {
		return nil
	}
	args := astquery.WrittenArguments(native.Args)
	if len(args) != 3 {
		return nil
	}
	for _, arg := range args {
		if arg.Name != nil || arg.ByRef || arg.Unpack {
			return nil
		}
	}
	strict, ok := args[2].Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(string(ctx.File.Src[strict.Span().Start:strict.Span().End]), "true") {
		return nil
	}
	return args
}

// MembershipFixedLocalList identifies a literal-sized haystack initialized
// immediately before the repeated region. Its search dimension is bounded by
// the source text, so it does not establish an asymptotic indexing benefit.
func MembershipFixedLocalList(ctx *analysis.Context, region syntax.Stmt, hay syntax.Expr) bool {
	variable, ok := hay.(*syntax.Variable)
	if !ok {
		return false
	}
	previous, ok := astquery.PrevStmtNoDoc(ctx.File, region)
	if !ok {
		return false
	}
	statement, ok := previous.(*syntax.ExprStmt)
	if !ok {
		return false
	}
	assignment, ok := statement.Expr.(*syntax.Assign)
	if !ok || assignment.ByRef || assignment.Op.Kind != syntax.TEqual {
		return false
	}
	target, ok := assignment.Var.(*syntax.Variable)
	if !ok || target.Name != variable.Name {
		return false
	}
	values, ok := assignment.Value.(*syntax.Array)
	if !ok {
		return false
	}
	for _, item := range values.Items {
		if item == nil || item.Unpack {
			return false
		}
	}
	return true
}
