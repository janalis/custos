package quadraticnextgreaterelement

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
	if body == nil || len(body.Stmts) != 4 || len(params) != 1 {
		return nil
	}
	p := params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(ctx.Text(p.Type), "array") {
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
	outInit := astquery.PlainAssignStmt(body.Stmts[1])
	if outInit == nil {
		return nil
	}
	out := astquery.BareVariableName(outInit.Var)
	empty, ok := outInit.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil
	}
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil
	}
	i := astquery.CountingLoopAfter(outer, size, "")
	if i == "" {
		return nil
	}
	outerBody := astquery.StatementList(outer.Body)
	if len(outerBody) != 3 {
		return nil
	}
	nextInit := astquery.PlainAssignStmt(outerBody[0])
	if nextInit == nil || !syntax.IsNullConst(nextInit.Value) {
		return nil
	}
	next := astquery.BareVariableName(nextInit.Var)
	inner, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil
	}
	j := astquery.CountingLoopAfter(inner, size, i)
	if j == "" {
		return nil
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return nil
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !astquery.VariableIndex(greater.Left, input, j) || !astquery.VariableIndex(greater.Right, input, i) {
		return nil
	}
	matched := astquery.StatementList(test.Body)
	if len(matched) != 2 {
		return nil
	}
	save := astquery.PlainAssignStmt(matched[0])
	if save == nil || astquery.BareVariableName(save.Var) != next || !astquery.VariableIndex(save.Value, input, j) {
		return nil
	}
	stop, ok := matched[1].(*syntax.Break)
	if !ok || stop.Num != nil {
		return nil
	}
	appendResult := astquery.PlainAssignStmt(outerBody[2])
	if appendResult == nil || astquery.BareVariableName(appendResult.Value) != next {
		return nil
	}
	dst, ok := appendResult.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return nil
	}
	names := map[string]bool{}
	for _, name := range []string{input, size, out, next, i, j} {
		if !astquery.OrdinaryLocalName(name) || names[name] {
			return nil
		}
		names[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && names[capture.Var.Name] {
				return nil
			}
		}
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, p.Var, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil
	}
	return outer
}
