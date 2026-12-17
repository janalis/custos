package quadratichistogramrectangle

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
	bestInit := astquery.PlainAssignStmt(body.Stmts[1])
	if bestInit == nil || !astquery.IntLiteral(bestInit.Value, "0") {
		return nil
	}
	best := astquery.BareVariableName(bestInit.Var)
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
	if len(innerBody) != 3 {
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
		saveMin := astquery.PlainAssignStmt(astquery.SoleStatement(lower.Body))
		if saveMin == nil || astquery.BareVariableName(saveMin.Var) != minimum || !astquery.VariableIndex(saveMin.Value, input, j) {
			return nil
		}
	}
	areaInit := astquery.PlainAssignStmt(innerBody[1])
	if areaInit == nil {
		return nil
	}
	area := astquery.BareVariableName(areaInit.Var)
	product, ok := areaInit.Value.(*syntax.Binary)
	if !ok || product.Op.Kind != syntax.TMul || astquery.BareVariableName(product.Left) != minimum || !astquery.InclusiveWidth(syntax.UnwrapParens(product.Right), j, i) {
		return nil
	}
	if choose := astquery.PlainAssignStmt(innerBody[2]); choose != nil {
		args := semanticquery.GlobalCallArgs(ctx, choose.Value, "max", 2)
		if astquery.BareVariableName(choose.Var) != best || args == nil || astquery.BareVariableName(args[0]) != best || astquery.BareVariableName(args[1]) != area {
			return nil
		}
	} else {
		choose, ok := innerBody[2].(*syntax.If)
		if !ok || choose.Else != nil || len(choose.ElseIfs) != 0 {
			return nil
		}
		better, ok := choose.Cond.(*syntax.Binary)
		if !ok || better.Op.Kind != syntax.TGreater || astquery.BareVariableName(better.Left) != area || astquery.BareVariableName(better.Right) != best {
			return nil
		}
		saveBest := astquery.PlainAssignStmt(astquery.SoleStatement(choose.Body))
		if saveBest == nil || astquery.BareVariableName(saveBest.Var) != best || astquery.BareVariableName(saveBest.Value) != area {
			return nil
		}
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != best || !semanticquery.RewritableRoles(ctx, n, body, outer, p, []string{input, size, best, minimum, area, i, j}) {
		return nil
	}
	return outer
}
