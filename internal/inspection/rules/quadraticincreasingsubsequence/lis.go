package quadraticincreasingsubsequence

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
	if body == nil || len(body.Stmts) != 5 || len(params) != 1 {
		return nil
	}
	param := params[0]
	if param.ByRef || param.Variadic || param.Default != nil || param.Var == nil || param.Type == nil || !strings.EqualFold(source(ctx, param.Type), "array") {
		return nil
	}
	input := param.Var.Name
	sizeInit := assignment(body.Stmts[0])
	if sizeInit == nil {
		return nil
	}
	size := variable(sizeInit.Var)
	count := nativeArgs(ctx, sizeInit.Value, "count", 1)
	if count == nil || variable(count[0]) != input {
		return nil
	}
	lengthsInit := assignment(body.Stmts[1])
	if lengthsInit == nil {
		return nil
	}
	lengths := variable(lengthsInit.Var)
	fill := nativeArgs(ctx, lengthsInit.Value, "array_fill", 3)
	if fill == nil || !integer(fill[0], "0") || variable(fill[1]) != size || !integer(fill[2], "1") {
		return nil
	}
	bestInit := assignment(body.Stmts[2])
	if bestInit == nil || !integer(bestInit.Value, "0") {
		return nil
	}
	best := variable(bestInit.Var)
	outer, ok := body.Stmts[3].(*syntax.For)
	if !ok {
		return nil
	}
	i := loopIndex(outer, size)
	if i == "" {
		return nil
	}
	outerBody := statements(outer.Body)
	if len(outerBody) != 2 {
		return nil
	}
	inner, ok := outerBody[0].(*syntax.For)
	if !ok {
		return nil
	}
	j := loopIndex(inner, i)
	if j == "" {
		return nil
	}
	guard, ok := only(inner.Body).(*syntax.If)
	if !ok || guard.Else != nil || len(guard.ElseIfs) != 0 {
		return nil
	}
	both, ok := guard.Cond.(*syntax.Binary)
	if !ok {
		return nil
	}
	if both.Op.Kind == syntax.TBooleanAnd {
		increasing, ok := both.Left.(*syntax.Binary)
		if !ok || increasing.Op.Kind != syntax.TLess || !at(increasing.Left, input, j) || !at(increasing.Right, input, i) {
			return nil
		}
		longer, ok := both.Right.(*syntax.Binary)
		if !ok || longer.Op.Kind != syntax.TGreater || !plusOne(longer.Left, lengths, j) || !at(longer.Right, lengths, i) {
			return nil
		}
		update := assignment(only(guard.Body))
		if update == nil || !at(update.Var, lengths, i) || !plusOne(update.Value, lengths, j) {
			return nil
		}
		selectBest, ok := outerBody[1].(*syntax.If)
		if !ok || selectBest.Else != nil || len(selectBest.ElseIfs) != 0 {
			return nil
		}
		better, ok := selectBest.Cond.(*syntax.Binary)
		if !ok || better.Op.Kind != syntax.TGreater || !at(better.Left, lengths, i) || variable(better.Right) != best {
			return nil
		}
		saveBest := assignment(only(selectBest.Body))
		if saveBest == nil || variable(saveBest.Var) != best || !at(saveBest.Value, lengths, i) {
			return nil
		}
	} else if !maxUpdates(ctx, both, guard.Body, outerBody[1], input, lengths, best, i, j) {
		return nil
	}
	ret, ok := body.Stmts[4].(*syntax.Return)
	if !ok || variable(ret.Expr) != best {
		return nil
	}
	seen := map[string]bool{}
	for _, name := range []string{input, size, lengths, best, i, j} {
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

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok && v.NameExpr == nil {
		return v.Name
	}
	return ""
}

func assignment(s syntax.Stmt) *syntax.Assign {
	statement, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	assign, ok := statement.Expr.(*syntax.Assign)
	if !ok || assign.ByRef || assign.Op.Kind != syntax.TEqual {
		return nil
	}
	return assign
}

func statements(s syntax.Stmt) []syntax.Stmt {
	if block, ok := s.(*syntax.Block); ok {
		return block.Stmts
	}
	return []syntax.Stmt{s}
}

func only(s syntax.Stmt) syntax.Stmt {
	body := statements(s)
	if len(body) == 1 {
		return body[0]
	}
	return nil
}

func integer(e syntax.Expr, raw string) bool {
	literal, ok := e.(*syntax.Literal)
	return ok && literal.LitKind == syntax.LitInt && literal.Raw == raw
}

func at(e syntax.Expr, name, index string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && variable(fetch.Var) == name && variable(fetch.Dim) == index
}

func plusOne(e syntax.Expr, name, index string) bool {
	sum, ok := e.(*syntax.Binary)
	return ok && sum.Op.Kind == syntax.TPlus && at(sum.Left, name, index) && integer(sum.Right, "1")
}

func nativeArgs(ctx *analysis.Context, e syntax.Expr, name string, count int) []syntax.Expr {
	call, _ := semanticquery.GlobalCall(ctx, e, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != count {
		return nil
	}
	args := make([]syntax.Expr, count)
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack {
			return nil
		}
		args[index] = arg.Value
	}
	return args
}

func loopIndex(loop *syntax.For, limit string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || !integer(init.Value, "0") {
		return ""
	}
	index := variable(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TLess || variable(cond.Left) != index || variable(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return ""
	}
	return index
}

func maxUpdates(ctx *analysis.Context, condition *syntax.Binary, body, save syntax.Stmt, input, lengths, best, i, j string) bool {
	if condition.Op.Kind != syntax.TLess || !at(condition.Left, input, j) || !at(condition.Right, input, i) {
		return false
	}
	update := assignment(only(body))
	if update == nil || !at(update.Var, lengths, i) {
		return false
	}
	args := nativeArgs(ctx, update.Value, "max", 2)
	if args == nil || !at(args[0], lengths, i) || !plusOne(args[1], lengths, j) {
		return false
	}
	bestUpdate := assignment(save)
	if bestUpdate == nil || variable(bestUpdate.Var) != best {
		return false
	}
	bestArgs := nativeArgs(ctx, bestUpdate.Value, "max", 2)
	return bestArgs != nil && variable(bestArgs[0]) == best && at(bestArgs[1], lengths, i)
}
