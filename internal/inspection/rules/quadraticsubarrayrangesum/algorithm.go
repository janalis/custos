package quadraticsubarrayrangesum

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
	if len(outerBody) != 3 {
		return nil
	}
	minInit, maxInit := astquery.PlainAssignStmt(outerBody[0]), astquery.PlainAssignStmt(outerBody[1])
	if minInit == nil || maxInit == nil || !semanticquery.ReadsGlobalConstant(ctx, minInit.Value, "PHP_INT_MAX") || !astquery.IntLiteral(maxInit.Value, "0") {
		return nil
	}
	minimum, maximum := astquery.BareVariableName(minInit.Var), astquery.BareVariableName(maxInit.Var)
	inner, ok := outerBody[2].(*syntax.For)
	if !ok {
		return nil
	}
	j := astquery.CountingLoop(inner, size, i)
	if j == "" {
		return nil
	}
	innerBody := astquery.StatementList(inner.Body)
	if len(innerBody) != 3 {
		return nil
	}
	if !updateBound(ctx, innerBody[0], input, j, minimum, syntax.TLess) || !updateBound(ctx, innerBody[1], input, j, maximum, syntax.TGreater) {
		return nil
	}
	addStmt, ok := innerBody[2].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	add, ok := addStmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || astquery.BareVariableName(add.Var) != total {
		return nil
	}
	difference, ok := add.Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus || astquery.BareVariableName(difference.Left) != maximum || astquery.BareVariableName(difference.Right) != minimum {
		return nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != total || !semanticquery.RewritableRoles(ctx, n, body, outer, p, []string{input, size, total, minimum, maximum, i, j}) {
		return nil
	}
	return outer
}

func updateBound(ctx *analysis.Context, s syntax.Stmt, input, index, bound string, op syntax.TokenKind) bool {
	if update := astquery.PlainAssignStmt(s); update != nil {
		name := "min"
		if op == syntax.TGreater {
			name = "max"
		}
		args := semanticquery.GlobalCallArgs(ctx, update.Value, name, 2)
		return astquery.BareVariableName(update.Var) == bound && args != nil && astquery.BareVariableName(args[0]) == bound && astquery.VariableIndex(args[1], input, index)
	}
	test, ok := s.(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return false
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != op || !astquery.VariableIndex(condition.Left, input, index) || astquery.BareVariableName(condition.Right) != bound {
		return false
	}
	save := astquery.PlainAssignStmt(astquery.SoleStatement(test.Body))
	return save != nil && astquery.BareVariableName(save.Var) == bound && astquery.VariableIndex(save.Value, input, index)
}
