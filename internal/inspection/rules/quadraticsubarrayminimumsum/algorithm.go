package quadraticsubarrayminimumsum

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

func inspect(ctx *analysis.Context, n syntax.Node) syntax.Node {
	body, p := semanticquery.ArrayInputCallable(ctx, n, 4)
	if body == nil {
		return nil
	}
	input := p.Var.Name
	sizeInit := astquery.PlainAssignStmt(body.Stmts[0])
	if sizeInit == nil {
		return nil
	}
	size := astquery.BareVariableName(sizeInit.Var)
	args := semanticquery.GlobalCallArgs(ctx, sizeInit.Value, "count", 1)
	if args == nil || astquery.BareVariableName(args[0]) != input {
		return nil
	}
	totalInit := astquery.PlainAssignStmt(body.Stmts[1])
	if totalInit == nil || !astquery.IntLiteral(totalInit.Value, "0") {
		return nil
	}
	total := astquery.BareVariableName(totalInit.Var)
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil
	}
	i := astquery.CountingLoop(outer, size, "")
	if i == "" {
		return nil
	}
	outerBody := astquery.StatementList(outer.Body)
	if len(outerBody) != 2 {
		return nil
	}
	minInit := astquery.PlainAssignStmt(outerBody[0])
	if minInit == nil || !semanticquery.ReadsGlobalConstant(ctx, minInit.Value, "PHP_INT_MAX") {
		return nil
	}
	minimum := astquery.BareVariableName(minInit.Var)
	inner, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil
	}
	j := astquery.CountingLoop(inner, size, i)
	if j == "" {
		return nil
	}
	innerBody := astquery.StatementList(inner.Body)
	if len(innerBody) != 2 {
		return nil
	}
	if lower := astquery.PlainAssignStmt(innerBody[0]); lower != nil {
		args := semanticquery.GlobalCallArgs(ctx, lower.Value, "min", 2)
		if astquery.BareVariableName(lower.Var) != minimum || args == nil || astquery.BareVariableName(args[0]) != minimum || !astquery.VariableIndex(args[1], input, j) {
			return nil
		}
	} else {
		lower, ok := innerBody[0].(*syntax.If)
		if !ok || lower.Else != nil || len(lower.ElseIfs) != 0 {
			return nil
		}
		condition, ok := lower.Cond.(*syntax.Binary)
		if !ok || condition.Op.Kind != syntax.TLess || !astquery.VariableIndex(condition.Left, input, j) || astquery.BareVariableName(condition.Right) != minimum {
			return nil
		}
		save := astquery.PlainAssignStmt(astquery.SoleStatement(lower.Body))
		if save == nil || astquery.BareVariableName(save.Var) != minimum || !astquery.VariableIndex(save.Value, input, j) {
			return nil
		}
	}
	addStmt, ok := innerBody[1].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	add, ok := addStmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || astquery.BareVariableName(add.Var) != total || astquery.BareVariableName(add.Value) != minimum {
		return nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != total || !semanticquery.RewritableRoles(ctx, n, body, outer, p, []string{input, size, total, minimum, i, j}) {
		return nil
	}
	return outer
}
