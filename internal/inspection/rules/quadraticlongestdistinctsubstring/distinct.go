package quadraticlongestdistinctsubstring

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func inspect(ctx *analysis.Context, n syntax.Node) (syntax.Node, []diagnostic.Fix) {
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
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(source(ctx, p.Type), "string") {
		return nil, nil
	}
	input := p.Var.Name
	sizeInit := astquery.PlainAssignStmt(body.Stmts[0])
	if sizeInit == nil {
		return nil, nil
	}
	size := astquery.BareVariableName(sizeInit.Var)
	args := semanticquery.GlobalCallArgs(ctx, sizeInit.Value, "strlen", 1)
	if args == nil || astquery.BareVariableName(args[0]) != input {
		return nil, nil
	}
	bestInit := astquery.PlainAssignStmt(body.Stmts[1])
	if bestInit == nil || !integer(bestInit.Value, "0") {
		return nil, nil
	}
	best := astquery.BareVariableName(bestInit.Var)
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil, nil
	}
	i := loopIndex(outer, size, "")
	if i == "" {
		return nil, nil
	}
	outerBody := astquery.StatementList(outer.Body)
	if len(outerBody) != 2 {
		return nil, nil
	}
	seenInit := astquery.PlainAssignStmt(outerBody[0])
	if seenInit == nil {
		return nil, nil
	}
	seen := astquery.BareVariableName(seenInit.Var)
	empty, ok := seenInit.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil, nil
	}
	inner, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil, nil
	}
	j := loopIndex(inner, size, i)
	if j == "" {
		return nil, nil
	}
	innerBody := astquery.StatementList(inner.Body)
	if len(innerBody) != 3 {
		return nil, nil
	}
	duplicate, ok := innerBody[0].(*syntax.If)
	if !ok || duplicate.Else != nil || len(duplicate.ElseIfs) != 0 {
		return nil, nil
	}
	test, ok := duplicate.Cond.(*syntax.Isset)
	if !ok || len(test.Vars) != 1 || !seenByte(test.Vars[0], seen, input, j) {
		return nil, nil
	}
	stop, ok := astquery.SoleStatement(duplicate.Body).(*syntax.Break)
	if !ok || stop.Num != nil {
		return nil, nil
	}
	mark := astquery.PlainAssignStmt(innerBody[1])
	if mark == nil || !seenByte(mark.Var, seen, input, j) || !trueConst(mark.Value) {
		return nil, nil
	}
	choose, ok := innerBody[2].(*syntax.If)
	if !ok || choose.Else != nil || len(choose.ElseIfs) != 0 {
		return nil, nil
	}
	better, ok := choose.Cond.(*syntax.Binary)
	if !ok || better.Op.Kind != syntax.TGreater || !windowLength(better.Left, j, i) || astquery.BareVariableName(better.Right) != best {
		return nil, nil
	}
	update := astquery.PlainAssignStmt(astquery.SoleStatement(choose.Body))
	if update == nil || astquery.BareVariableName(update.Var) != best || !windowLength(update.Value, j, i) {
		return nil, nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != best {
		return nil, nil
	}
	names := map[string]bool{}
	for _, name := range []string{input, size, best, seen, i, j} {
		if name == "" || name == "this" || syntax.Superglobal(name) || names[name] {
			return nil, nil
		}
		names[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && names[capture.Var.Name] {
				return nil, nil
			}
		}
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, p.Var, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil, nil
	}
	return outer, []diagnostic.Fix{optimize(ctx, n, body, input, best)}
}

func seenByte(e syntax.Expr, seen, input, index string) bool {
	fetch, ok := e.(*syntax.ArrayDimFetch)
	return ok && !fetch.Curly && astquery.BareVariableName(fetch.Var) == seen && at(fetch.Dim, input, index)
}

func trueConst(e syntax.Expr) bool {
	constant, ok := e.(*syntax.ConstFetch)
	return ok && strings.EqualFold(constant.Name.Value, "true")
}

func windowLength(e syntax.Expr, j, i string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !integer(sum.Right, "1") {
		return false
	}
	difference, ok := sum.Left.(*syntax.Binary)
	return ok && difference.Op.Kind == syntax.TMinus && astquery.BareVariableName(difference.Left) == j && astquery.BareVariableName(difference.Right) == i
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

type namesKey struct{ scope syntax.Node }

func optimize(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, best string) diagnostic.Fix {
	used := ctx.Shared(namesKey{scope}, func() any {
		used := map[string]bool{}
		syntax.Inspect(scope, func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok {
				used["$"+v.Name] = true
			}
			return true
		})
		return used
	}).(map[string]bool)
	tails := []string{"Count", "Last", "Left", "Position", "Byte", "Length"}
	prefix := "$__custos"
	for index := 1; ; index++ {
		free := true
		for _, tail := range tails {
			if used[prefix+tail] {
				free = false
				break
			}
		}
		if free {
			break
		}
		prefix = fmt.Sprintf("$__custos%d_", index)
	}
	in := astquery.LineIndent(ctx.File.Src, body.Span().Start)
	step := astquery.StepIndent(ctx.File, body, in)
	template := `{
	@P@Count = \strlen(@INPUT@);
	@P@Last = \array_fill(0, 256, -1);
	@P@Left = 0;
	@BEST@ = 0;
	for (@P@Position = 0; @P@Position < @P@Count; ++@P@Position) {
		@P@Byte = \ord(@INPUT@[@P@Position]);
		if (@P@Last[@P@Byte] >= @P@Left) {
			@P@Left = @P@Last[@P@Byte] + 1;
		}
		@P@Last[@P@Byte] = @P@Position;
		@P@Length = @P@Position - @P@Left + 1;
		if (@P@Length > @BEST@) {
			@BEST@ = @P@Length;
		}
	}

	return @BEST@;
}`
	replacement := strings.NewReplacer("\n\n", "\n\n"+in, "\n", "\n"+in, "\t", step, "@INPUT@", "$"+input, "@BEST@", "$"+best, "@P@", prefix).Replace(template)
	return diagnostic.Fix{Title: "Find the longest distinct-byte window with last positions", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}
