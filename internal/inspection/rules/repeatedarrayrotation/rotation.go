package repeatedarrayrotation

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
	if body == nil || len(body.Stmts) != 2 || len(params) != 2 {
		return nil
	}
	for i, p := range params {
		want := "array"
		if i == 1 {
			want = "int"
		}
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(source(ctx, p.Type), want) {
			return nil
		}
	}
	input, steps := params[0].Var.Name, params[1].Var.Name
	loop, ok := body.Stmts[0].(*syntax.For)
	if !ok {
		return nil
	}
	index := loopIndex(loop, steps)
	if index == "" {
		return nil
	}
	stmts := astquery.StatementList(loop.Body)
	if len(stmts) != 2 {
		return nil
	}
	firstInit := astquery.PlainAssignStmt(stmts[0])
	if firstInit == nil {
		return nil
	}
	first := astquery.BareVariableName(firstInit.Var)
	args := semanticquery.GlobalCallArgs(ctx, firstInit.Value, "array_shift", 1)
	if args == nil || astquery.BareVariableName(args[0]) != input {
		return nil
	}
	appendFirst := astquery.PlainAssignStmt(stmts[1])
	if appendFirst == nil || astquery.BareVariableName(appendFirst.Value) != first {
		return nil
	}
	dst, ok := appendFirst.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != input {
		return nil
	}
	ret, ok := body.Stmts[1].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != input {
		return nil
	}
	names := map[string]bool{}
	for _, name := range []string{input, steps, index, first} {
		if name == "" || name == "this" || syntax.Superglobal(name) || names[name] {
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
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, params[1].Var, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil
	}
	return loop
}

func source(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func integer(e syntax.Expr, raw string) bool {
	literal, ok := e.(*syntax.Literal)
	return ok && literal.LitKind == syntax.LitInt && literal.Raw == raw
}

func loopIndex(loop *syntax.For, limit string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	index := astquery.BareVariableName(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || astquery.BareVariableName(cond.Left) != index {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || astquery.BareVariableName(step.Var) != index {
		return ""
	}
	ascending := integer(init.Value, "0") && cond.Op.Kind == syntax.TLess && astquery.BareVariableName(cond.Right) == limit && step.Op.Kind == syntax.TInc
	descending := astquery.BareVariableName(init.Value) == limit && cond.Op.Kind == syntax.TGreater && integer(cond.Right, "0") && step.Op.Kind == syntax.TDec
	if !ascending && !descending {
		return ""
	}
	return index
}
