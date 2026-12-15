package quadraticlongesttargetsumsubarray

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func inspect(ctx *analysis.Context, n syntax.Node) syntax.Node {
	if !ctx.PHP.AtLeast(phpversion.PHP80) {
		return nil
	}
	switch fn := n.(type) {
	case *syntax.Function:
		if fn.ByRef {
			return nil
		}
	case *syntax.Method:
		if fn.ByRef {
			return nil
		}
	case *syntax.Closure:
		if fn.ByRef {
			return nil
		}
		for _, capture := range fn.Uses {
			if capture.ByRef {
				return nil
			}
		}
	default:
		return nil
	}
	body := syntax.FuncLikeBody(n)
	params := syntax.FuncLikeParams(n)
	if body == nil || len(body.Stmts) != 4 || len(params) != 2 {
		return nil
	}
	param := params[0]
	if param.ByRef || param.Variadic || param.Default != nil || param.Var == nil || param.Type == nil || !strings.EqualFold(source(ctx, param.Type), "array") {
		return nil
	}
	targetParam := params[1]
	if targetParam.ByRef || targetParam.Variadic || targetParam.Default != nil || targetParam.Var == nil || targetParam.Type == nil || !strings.EqualFold(source(ctx, targetParam.Type), "int") {
		return nil
	}
	target := targetParam.Var.Name
	input := param.Var.Name
	sizeInit := astquery.PlainAssignStmt(body.Stmts[0])
	if sizeInit == nil {
		return nil
	}
	size := astquery.BareVariableName(sizeInit.Var)
	count := semanticquery.GlobalCallArgs(ctx, sizeInit.Value, "count", 1)
	if count == nil || astquery.BareVariableName(count[0]) != input {
		return nil
	}
	bestInit := astquery.PlainAssignStmt(body.Stmts[1])
	if bestInit == nil || !integer(bestInit.Value, "0") {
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
	outerBody := astquery.StatementList(outer.Body)
	if len(outerBody) != 2 {
		return nil
	}
	sumInit := astquery.PlainAssignStmt(outerBody[0])
	if sumInit == nil || !integer(sumInit.Value, "0") {
		return nil
	}
	sum := astquery.BareVariableName(sumInit.Var)
	inner, ok := outerBody[1].(*syntax.For)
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
	addStatement, ok := innerBody[0].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	add, ok := addStatement.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || astquery.BareVariableName(add.Var) != sum || !at(add.Value, input, j) {
		return nil
	}
	selectBest, ok := innerBody[1].(*syntax.If)
	if !ok || selectBest.Else != nil || len(selectBest.ElseIfs) != 0 {
		return nil
	}
	var zeroExpr, betterExpr syntax.Expr
	saveBody := selectBest.Body
	if both, ok := selectBest.Cond.(*syntax.Binary); ok && both.Op.Kind == syntax.TBooleanAnd {
		zeroExpr, betterExpr = both.Left, both.Right
	} else {
		zeroExpr = selectBest.Cond
		nested, ok := astquery.SoleStatement(selectBest.Body).(*syntax.If)
		if !ok || nested.Else != nil || len(nested.ElseIfs) != 0 {
			return nil
		}
		betterExpr = nested.Cond
		saveBody = nested.Body
	}
	zero, ok := zeroExpr.(*syntax.Binary)
	if !ok || zero.Op.Kind != syntax.TIsIdentical {
		return nil
	}
	if _, _, ok := astquery.Operands(zero, func(first, second syntax.Expr) bool {
		return astquery.BareVariableName(first) == sum && astquery.BareVariableName(second) == target
	}); !ok {
		return nil
	}
	better, ok := betterExpr.(*syntax.Binary)
	if !ok || better.Op.Kind != syntax.TGreater || !windowLength(better.Left, j, i) || astquery.BareVariableName(better.Right) != best {
		return nil
	}
	saveBest := astquery.PlainAssignStmt(astquery.SoleStatement(saveBody))
	if saveBest == nil || astquery.BareVariableName(saveBest.Var) != best || !windowLength(saveBest.Value, j, i) {
		return nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != best {
		return nil
	}
	seen := map[string]bool{}
	for _, name := range []string{input, target, size, best, sum, i, j} {
		if name == "" || name == "this" || syntax.Superglobal(name) || seen[name] {
			return nil
		}
		seen[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && seen[capture.Var.Name] {
				return nil
			}
		}
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, param.Var, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil
	}
	return outer
}

func source(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func integer(e syntax.Expr, raw string) bool {
	literal, ok := e.(*syntax.Literal)
	return ok && literal.LitKind == syntax.LitInt && literal.Raw == raw
}

func at(e syntax.Expr, name, index string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && astquery.BareVariableName(fetch.Var) == name && astquery.BareVariableName(fetch.Dim) == index
}

func loopIndex(loop *syntax.For, limit, start string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	if start == "" {
		if !integer(init.Value, "0") {
			return ""
		}
	} else if astquery.BareVariableName(init.Value) != start {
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

func windowLength(e syntax.Expr, j, i string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !integer(sum.Right, "1") {
		return false
	}
	difference, ok := sum.Left.(*syntax.Binary)
	return ok && difference.Op.Kind == syntax.TMinus && astquery.BareVariableName(difference.Left) == j && astquery.BareVariableName(difference.Right) == i
}
