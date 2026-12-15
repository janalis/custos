package quadratictrappedrainwater

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func start(ctx *analysis.Context, n syntax.Node) (*syntax.Block, *syntax.Param) {
	if !ctx.PHP.AtLeast(phpversion.PHP80) {
		return nil, nil
	}
	switch fn := n.(type) {
	case *syntax.Function:
		if fn.ByRef {
			return nil, nil
		}
	case *syntax.Method:
		if fn.ByRef {
			return nil, nil
		}
	case *syntax.Closure:
		if fn.ByRef {
			return nil, nil
		}
		for _, capture := range fn.Uses {
			if capture.ByRef {
				return nil, nil
			}
		}
	default:
		return nil, nil
	}
	body := syntax.FuncLikeBody(n)
	params := syntax.FuncLikeParams(n)
	if body == nil || len(body.Stmts) != 4 || len(params) != 1 {
		return nil, nil
	}
	p := params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(source(ctx, p.Type), "array") {
		return nil, nil
	}
	return body, p
}

func safeRoles(ctx *analysis.Context, n syntax.Node, body *syntax.Block, loop *syntax.For, p *syntax.Param, roles []string) bool {
	names := map[string]bool{}
	for _, name := range roles {
		if name == "" || name == "this" || syntax.Superglobal(name) || names[name] {
			return false
		}
		names[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && names[capture.Var.Name] {
				return false
			}
		}
	}
	return semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, p.Var, nil) && !astquery.HasComment(ctx.File, body.Span())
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

func loopIndex(loop *syntax.For, limit, start string, inclusive bool) string {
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
	body, p := start(ctx, n)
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
	if waterInit == nil || !integer(waterInit.Value, "0") {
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
	if leftInit == nil || rightInit == nil || !integer(leftInit.Value, "0") || !integer(rightInit.Value, "0") {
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
	if !ok || difference.Op.Kind != syntax.TMinus || !at(difference.Right, input, i) {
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
	if !ok || astquery.BareVariableName(ret.Expr) != water || !safeRoles(ctx, n, body, outer, p, roles) {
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
	if !ok || greater.Op.Kind != syntax.TGreater || !at(greater.Left, input, index) || astquery.BareVariableName(greater.Right) != maximum {
		return false
	}
	save := astquery.PlainAssignStmt(astquery.SoleStatement(test.Body))
	return save != nil && astquery.BareVariableName(save.Var) == maximum && at(save.Value, input, index)
}
