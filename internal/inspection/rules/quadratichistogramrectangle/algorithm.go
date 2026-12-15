package quadratichistogramrectangle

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
	minInit := astquery.PlainAssignStmt(outerBody[0])
	if minInit == nil || !semanticquery.ReadsGlobalConstant(ctx, minInit.Value, "PHP_INT_MAX") {
		return nil
	}
	minimum := astquery.BareVariableName(minInit.Var)
	inner, ok := outerBody[1].(*syntax.For)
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
	if lower := astquery.PlainAssignStmt(innerBody[0]); lower != nil {
		args := semanticquery.GlobalCallArgs(ctx, lower.Value, "min", 2)
		if astquery.BareVariableName(lower.Var) != minimum || args == nil || astquery.BareVariableName(args[0]) != minimum || !at(args[1], input, j) {
			return nil
		}
	} else {
		lower, ok := innerBody[0].(*syntax.If)
		if !ok || lower.Else != nil || len(lower.ElseIfs) != 0 {
			return nil
		}
		condition, ok := lower.Cond.(*syntax.Binary)
		if !ok || condition.Op.Kind != syntax.TLess || !at(condition.Left, input, j) || astquery.BareVariableName(condition.Right) != minimum {
			return nil
		}
		saveMin := astquery.PlainAssignStmt(astquery.SoleStatement(lower.Body))
		if saveMin == nil || astquery.BareVariableName(saveMin.Var) != minimum || !at(saveMin.Value, input, j) {
			return nil
		}
	}
	areaInit := astquery.PlainAssignStmt(innerBody[1])
	if areaInit == nil {
		return nil
	}
	area := astquery.BareVariableName(areaInit.Var)
	product, ok := areaInit.Value.(*syntax.Binary)
	if !ok || product.Op.Kind != syntax.TMul || astquery.BareVariableName(product.Left) != minimum || !width(syntax.UnwrapParens(product.Right), j, i) {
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
	if !ok || astquery.BareVariableName(ret.Expr) != best || !safeRoles(ctx, n, body, outer, p, []string{input, size, best, minimum, area, i, j}) {
		return nil
	}
	return outer
}

func width(e syntax.Expr, j, i string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !integer(sum.Right, "1") {
		return false
	}
	diff, ok := sum.Left.(*syntax.Binary)
	return ok && diff.Op.Kind == syntax.TMinus && astquery.BareVariableName(diff.Left) == j && astquery.BareVariableName(diff.Right) == i
}
