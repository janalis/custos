package quadraticincreasingsubsequence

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
	if body == nil || len(body.Stmts) != 5 || len(params) != 1 {
		return nil, nil
	}
	param := params[0]
	if param.ByRef || param.Variadic || param.Default != nil || param.Var == nil || param.Type == nil || !strings.EqualFold(source(ctx, param.Type), "array") {
		return nil, nil
	}
	input := param.Var.Name
	sizeInit := assignment(body.Stmts[0])
	if sizeInit == nil {
		return nil, nil
	}
	size := variable(sizeInit.Var)
	count := nativeArgs(ctx, sizeInit.Value, "count", 1)
	if count == nil || variable(count[0]) != input {
		return nil, nil
	}
	lengthsInit := assignment(body.Stmts[1])
	if lengthsInit == nil {
		return nil, nil
	}
	lengths := variable(lengthsInit.Var)
	fill := nativeArgs(ctx, lengthsInit.Value, "array_fill", 3)
	if fill == nil || !integer(fill[0], "0") || variable(fill[1]) != size || !integer(fill[2], "1") {
		return nil, nil
	}
	bestInit := assignment(body.Stmts[2])
	if bestInit == nil || !integer(bestInit.Value, "0") {
		return nil, nil
	}
	best := variable(bestInit.Var)
	outer, ok := body.Stmts[3].(*syntax.For)
	if !ok {
		return nil, nil
	}
	i := loopIndex(outer, size)
	if i == "" {
		return nil, nil
	}
	outerBody := statements(outer.Body)
	if len(outerBody) != 2 {
		return nil, nil
	}
	inner, ok := outerBody[0].(*syntax.For)
	if !ok {
		return nil, nil
	}
	j := loopIndex(inner, i)
	if j == "" {
		return nil, nil
	}
	guard, ok := only(inner.Body).(*syntax.If)
	if !ok || guard.Else != nil || len(guard.ElseIfs) != 0 {
		return nil, nil
	}
	both, ok := guard.Cond.(*syntax.Binary)
	if !ok {
		return nil, nil
	}
	if both.Op.Kind == syntax.TBooleanAnd {
		increasing, ok := both.Left.(*syntax.Binary)
		if !ok || increasing.Op.Kind != syntax.TLess || !at(increasing.Left, input, j) || !at(increasing.Right, input, i) {
			return nil, nil
		}
		longer, ok := both.Right.(*syntax.Binary)
		if !ok || longer.Op.Kind != syntax.TGreater || !plusOne(longer.Left, lengths, j) || !at(longer.Right, lengths, i) {
			return nil, nil
		}
		update := assignment(only(guard.Body))
		if update == nil || !at(update.Var, lengths, i) || !plusOne(update.Value, lengths, j) {
			return nil, nil
		}
		selectBest, ok := outerBody[1].(*syntax.If)
		if !ok || selectBest.Else != nil || len(selectBest.ElseIfs) != 0 {
			return nil, nil
		}
		better, ok := selectBest.Cond.(*syntax.Binary)
		if !ok || better.Op.Kind != syntax.TGreater || !at(better.Left, lengths, i) || variable(better.Right) != best {
			return nil, nil
		}
		saveBest := assignment(only(selectBest.Body))
		if saveBest == nil || variable(saveBest.Var) != best || !at(saveBest.Value, lengths, i) {
			return nil, nil
		}
	} else if !maxUpdates(ctx, both, guard.Body, outerBody[1], input, lengths, best, i, j) {
		return nil, nil
	}
	ret, ok := body.Stmts[4].(*syntax.Return)
	if !ok || variable(ret.Expr) != best {
		return nil, nil
	}
	seen := map[string]bool{}
	for _, name := range []string{input, size, lengths, best, i, j} {
		if name == "" || name == "this" || syntax.Superglobal(name) || seen[name] {
			return nil, nil
		}
		seen[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, capture := range closure.Uses {
			if capture.Var != nil && seen[capture.Var.Name] {
				return nil, nil
			}
		}
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, outer, param.Var, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil, nil
	}
	return outer, []diagnostic.Fix{optimize(ctx, n, body, input, best)}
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

type namesKey struct{ scope syntax.Node }

func optimize(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, best string) diagnostic.Fix {
	used := ctx.Shared(namesKey{scope}, func() any {
		names := map[string]bool{}
		syntax.Inspect(scope, func(n syntax.Node) bool {
			if v, ok := n.(*syntax.Variable); ok {
				names["$"+v.Name] = true
			}
			return true
		})
		return names
	}).(map[string]bool)
	tails := []string{"Count", "Ordinal", "Key", "Value", "Ok", "Tails", "Length", "Left", "Right", "Middle"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosLIS%d_%d", body.Span().Start, index)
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
	}
	cleanup := make([]string, 0, len(tails))
	for _, tail := range tails {
		cleanup = append(cleanup, prefix+tail)
	}
	clear := "unset(" + strings.Join(cleanup, ", ") + ");"
	old := source(ctx, body)
	template := `{
@P@Count = \count(@INPUT@);
@P@Ok = @P@Count < \PHP_INT_MAX;
@P@Ordinal = 0;
if (@P@Ok) {
    foreach (@INPUT@ as @P@Key => @P@Value) {
        if (@P@Key !== @P@Ordinal || !\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false; break;}
        @P@Ordinal++;
    }
    unset(@P@Key, @P@Value);
}
if (@P@Ok) {
    @P@Tails = array();
    @P@Length = 0;
    foreach (@INPUT@ as @P@Value) {
        @P@Left = 0;
        @P@Right = @P@Length;
        while (@P@Left < @P@Right) {
            @P@Middle = @P@Left + \intdiv(@P@Right - @P@Left, 2);
            if (@P@Tails[@P@Middle] < @P@Value) {@P@Left = @P@Middle + 1;} else {@P@Right = @P@Middle;}
        }
        @P@Tails[@P@Left] = @P@Value;
        if (@P@Left === @P@Length) {@P@Length++;}
    }
    @BEST@ = @P@Length;
    @CLEAR@
    return @BEST@;
}
@CLEAR@
@FALLBACK@
}`
	replacement := strings.NewReplacer("@BEST@", "$"+best, "@INPUT@", "$"+input, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", old[1:len(old)-1]).Replace(template)
	return diagnostic.Fix{Title: "Find increasing-subsequence length with minimal tails", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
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
