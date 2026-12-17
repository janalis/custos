package quadraticstockprofit

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

func loopIndex(loop *syntax.For, limit, start string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	if start == "" {
		if !astquery.IntLiteral(init.Value, "0") {
			return ""
		}
	} else if !nextIndex(init.Value, start) {
		return ""
	}
	index := astquery.BareVariableName(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TLess || astquery.BareVariableName(cond.Left) != index || astquery.BareVariableName(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return ""
	}
	return index
}

func nextIndex(e syntax.Expr, start string) bool {
	sum, ok := e.(*syntax.Binary)
	return ok && sum.Op.Kind == syntax.TPlus && astquery.BareVariableName(sum.Left) == start && astquery.IntLiteral(sum.Right, "1")
}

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
	i := loopIndex(outer, size, "")
	if i == "" {
		return nil
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.For)
	if !ok {
		return nil
	}
	j := loopIndex(inner, size, i)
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
