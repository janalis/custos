package quadratictrappedrainwater

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

func loopIndex(loop *syntax.For, limit, start string, inclusive bool) string {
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
	} else if astquery.BareVariableName(init.Value) != start {
		return ""
	}
	index := astquery.BareVariableName(init.Var)
	op := syntax.TLess
	if inclusive {
		op = syntax.TIsSmallerOrEqual
	}
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != op || astquery.BareVariableName(cond.Left) != index || astquery.BareVariableName(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return ""
	}
	return index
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
	waterInit := astquery.PlainAssignStmt(body.Stmts[1])
	if waterInit == nil || !astquery.IntLiteral(waterInit.Value, "0") {
		return nil
	}
	water := astquery.BareVariableName(waterInit.Var)
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil
	}
	i := loopIndex(outer, size, "", false)
	if i == "" {
		return nil
	}
	outerBody := astquery.StatementList(outer.Body)
	if len(outerBody) != 5 {
		return nil
	}
	leftInit, rightInit := astquery.PlainAssignStmt(outerBody[0]), astquery.PlainAssignStmt(outerBody[2])
	if leftInit == nil || rightInit == nil || !astquery.IntLiteral(leftInit.Value, "0") || !astquery.IntLiteral(rightInit.Value, "0") {
		return nil
	}
	left, right := astquery.BareVariableName(leftInit.Var), astquery.BareVariableName(rightInit.Var)
	leftLoop, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil
	}
	jl := loopIndex(leftLoop, i, "", true)
	if jl == "" || !maxScan(astquery.SoleStatement(leftLoop.Body), input, jl, left) {
		return nil
	}
	rightLoop, ok := outerBody[3].(*syntax.For)
	if !ok {
		return nil
	}
	jr := loopIndex(rightLoop, size, i, false)
	if jr == "" || !maxScan(astquery.SoleStatement(rightLoop.Body), input, jr, right) {
		return nil
	}
	addStmt, ok := outerBody[4].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	add, ok := addStmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || astquery.BareVariableName(add.Var) != water {
		return nil
	}
	difference, ok := add.Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus || !astquery.VariableIndex(difference.Right, input, i) {
		return nil
	}
	minimum := semanticquery.GlobalCallArgs(ctx, difference.Left, "min", 2)
	if minimum == nil || astquery.BareVariableName(minimum[0]) != left || astquery.BareVariableName(minimum[1]) != right {
		return nil
	}
	roles := []string{input, size, water, left, right, i, jl}
	if jr != jl {
		roles = append(roles, jr)
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != water || !semanticquery.RewritableRoles(ctx, n, body, outer, p, roles) {
		return nil
	}
	return outer
}

func maxScan(s syntax.Stmt, input, index, maximum string) bool {
	test, ok := s.(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return false
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !astquery.VariableIndex(greater.Left, input, index) || astquery.BareVariableName(greater.Right) != maximum {
		return false
	}
	save := astquery.PlainAssignStmt(astquery.SoleStatement(test.Body))
	return save != nil && astquery.BareVariableName(save.Var) == maximum && astquery.VariableIndex(save.Value, input, index)
}
