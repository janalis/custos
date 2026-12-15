package quadraticsubarrayrangesum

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
	totalInit := astquery.PlainAssignStmt(body.Stmts[1])
	if totalInit == nil || !integer(totalInit.Value, "0") {
		return nil
	}
	total := astquery.BareVariableName(totalInit.Var)
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil
	}
	i := loopIndex(outer, size, "")
	if i == "" {
		return nil
	}
	outerBody := astquery.StatementList(outer.Body)
	if len(outerBody) != 3 {
		return nil
	}
	minInit, maxInit := astquery.PlainAssignStmt(outerBody[0]), astquery.PlainAssignStmt(outerBody[1])
	if minInit == nil || maxInit == nil || !semanticquery.ReadsGlobalConstant(ctx, minInit.Value, "PHP_INT_MAX") || !integer(maxInit.Value, "0") {
		return nil
	}
	minimum, maximum := astquery.BareVariableName(minInit.Var), astquery.BareVariableName(maxInit.Var)
	inner, ok := outerBody[2].(*syntax.For)
	if !ok {
		return nil
	}
	j := loopIndex(inner, size, i)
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
	if !ok || astquery.BareVariableName(ret.Expr) != total || !safeRoles(ctx, n, body, outer, p, []string{input, size, total, minimum, maximum, i, j}) {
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
		return astquery.BareVariableName(update.Var) == bound && args != nil && astquery.BareVariableName(args[0]) == bound && at(args[1], input, index)
	}
	test, ok := s.(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return false
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != op || !at(condition.Left, input, index) || astquery.BareVariableName(condition.Right) != bound {
		return false
	}
	save := astquery.PlainAssignStmt(astquery.SoleStatement(test.Body))
	return save != nil && astquery.BareVariableName(save.Var) == bound && at(save.Value, input, index)
}
