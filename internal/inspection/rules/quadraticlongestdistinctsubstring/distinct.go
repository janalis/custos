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
	sizeInit := assignment(body.Stmts[0])
	if sizeInit == nil {
		return nil, nil
	}
	size := variable(sizeInit.Var)
	args := nativeArgs(ctx, sizeInit.Value, "strlen", 1)
	if args == nil || variable(args[0]) != input {
		return nil, nil
	}
	bestInit := assignment(body.Stmts[1])
	if bestInit == nil || !integer(bestInit.Value, "0") {
		return nil, nil
	}
	best := variable(bestInit.Var)
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil, nil
	}
	i := loopIndex(outer, size, "")
	if i == "" {
		return nil, nil
	}
	outerBody := statements(outer.Body)
	if len(outerBody) != 2 {
		return nil, nil
	}
	seenInit := assignment(outerBody[0])
	if seenInit == nil {
		return nil, nil
	}
	seen := variable(seenInit.Var)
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
	innerBody := statements(inner.Body)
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
	stop, ok := only(duplicate.Body).(*syntax.Break)
	if !ok || stop.Num != nil {
		return nil, nil
	}
	mark := assignment(innerBody[1])
	if mark == nil || !seenByte(mark.Var, seen, input, j) || !trueConst(mark.Value) {
		return nil, nil
	}
	choose, ok := innerBody[2].(*syntax.If)
	if !ok || choose.Else != nil || len(choose.ElseIfs) != 0 {
		return nil, nil
	}
	better, ok := choose.Cond.(*syntax.Binary)
	if !ok || better.Op.Kind != syntax.TGreater || !windowLength(better.Left, j, i) || variable(better.Right) != best {
		return nil, nil
	}
	update := assignment(only(choose.Body))
	if update == nil || variable(update.Var) != best || !windowLength(update.Value, j, i) {
		return nil, nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != best {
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
	return ok && !fetch.Curly && variable(fetch.Var) == seen && at(fetch.Dim, input, index)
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
	return ok && difference.Op.Kind == syntax.TMinus && variable(difference.Left) == j && variable(difference.Right) == i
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
	} else if variable(init.Value) != start {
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
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosDistinct%d_%d", body.Span().Start, index)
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
	cleanup := []string{}
	for _, tail := range tails {
		cleanup = append(cleanup, prefix+tail)
	}
	clear := "unset(" + strings.Join(cleanup, ", ") + ");"
	template := `{
@P@Count = \strlen(@INPUT@);
@P@Last = \array_fill(0, 256, -1);
@P@Left = 0;@BEST@ = 0;
for (@P@Position = 0; @P@Position < @P@Count; @P@Position++) {
@P@Byte = \ord(@INPUT@[@P@Position]);
if (@P@Last[@P@Byte] >= @P@Left) {@P@Left = @P@Last[@P@Byte] + 1;}
@P@Last[@P@Byte] = @P@Position;
@P@Length = @P@Position - @P@Left + 1;
if (@P@Length > @BEST@) {@BEST@ = @P@Length;}
}
@CLEAR@
return @BEST@;
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@BEST@", "$"+best, "@P@", prefix, "@CLEAR@", clear).Replace(template)
	return diagnostic.Fix{Title: "Find the longest distinct-byte window with last positions", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}
