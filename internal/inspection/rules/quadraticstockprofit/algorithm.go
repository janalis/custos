package quadraticstockprofit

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
	i := astquery.CountingLoopAfter(outer, size, "")
	if i == "" {
		return nil
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.For)
	if !ok {
		return nil
	}
	j := astquery.CountingLoopAfter(inner, size, i)
	if j == "" {
		return nil
	}
	innerBody := astquery.StatementList(inner.Body)
	if len(innerBody) != 2 {
		return nil
	}
	profitInit := astquery.PlainAssignStmt(innerBody[0])
	if profitInit == nil {
		return nil
	}
	profit := astquery.BareVariableName(profitInit.Var)
	difference, ok := profitInit.Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus || !astquery.VariableIndex(difference.Left, input, j) || !astquery.VariableIndex(difference.Right, input, i) {
		return nil
	}
	if choose := astquery.PlainAssignStmt(innerBody[1]); choose != nil {
		args := semanticquery.GlobalCallArgs(ctx, choose.Value, "max", 2)
		if astquery.BareVariableName(choose.Var) != best || args == nil || astquery.BareVariableName(args[0]) != best || astquery.BareVariableName(args[1]) != profit {
			return nil
		}
	} else {
		choose, ok := innerBody[1].(*syntax.If)
		if !ok || choose.Else != nil || len(choose.ElseIfs) != 0 {
			return nil
		}
		better, ok := choose.Cond.(*syntax.Binary)
		if !ok || better.Op.Kind != syntax.TGreater || astquery.BareVariableName(better.Left) != profit || astquery.BareVariableName(better.Right) != best {
			return nil
		}
		save := astquery.PlainAssignStmt(astquery.SoleStatement(choose.Body))
		if save == nil || astquery.BareVariableName(save.Var) != best || astquery.BareVariableName(save.Value) != profit {
			return nil
		}
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != best || !semanticquery.RewritableRoles(ctx, n, body, outer, p, []string{input, size, best, profit, i, j}) {
		return nil
	}
	return outer
}
