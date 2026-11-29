package quadraticnextgreaterelement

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
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(source(ctx, p.Type), "array") {
		return nil, nil
	}
	input := p.Var.Name
	sizeInit := assignment(body.Stmts[0])
	if sizeInit == nil {
		return nil, nil
	}
	size := variable(sizeInit.Var)
	args := nativeArgs(ctx, sizeInit.Value, "count", 1)
	if args == nil || variable(args[0]) != input {
		return nil, nil
	}
	outInit := assignment(body.Stmts[1])
	if outInit == nil {
		return nil, nil
	}
	out := variable(outInit.Var)
	empty, ok := outInit.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil, nil
	}
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil, nil
	}
	i := loopIndex(outer, size, "")
	if i == "" {
		return nil, nil
	}
	outerBody := statements(outer.Body)
	if len(outerBody) != 3 {
		return nil, nil
	}
	nextInit := assignment(outerBody[0])
	if nextInit == nil || !syntax.IsNullConst(nextInit.Value) {
		return nil, nil
	}
	next := variable(nextInit.Var)
	inner, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil, nil
	}
	j := loopIndex(inner, size, i)
	if j == "" {
		return nil, nil
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return nil, nil
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !at(greater.Left, input, j) || !at(greater.Right, input, i) {
		return nil, nil
	}
	matched := statements(test.Body)
	if len(matched) != 2 {
		return nil, nil
	}
	save := assignment(matched[0])
	if save == nil || variable(save.Var) != next || !at(save.Value, input, j) {
		return nil, nil
	}
	stop, ok := matched[1].(*syntax.Break)
	if !ok || stop.Num != nil {
		return nil, nil
	}
	appendResult := assignment(outerBody[2])
	if appendResult == nil || variable(appendResult.Value) != next {
		return nil, nil
	}
	dst, ok := appendResult.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return nil, nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return nil, nil
	}
	names := map[string]bool{}
	for _, name := range []string{input, size, out, next, i, j} {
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
	return outer, []diagnostic.Fix{optimize(ctx, n, body, input, out)}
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
	} else if !nextIndex(init.Value, start) {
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

func nextIndex(e syntax.Expr, start string) bool {
	sum, ok := e.(*syntax.Binary)
	return ok && sum.Op.Kind == syntax.TPlus && variable(sum.Left) == start && integer(sum.Right, "1")
}

type namesKey struct{ scope syntax.Node }

func optimize(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, out string) diagnostic.Fix {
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
	tails := []string{"Count", "Ordinal", "Key", "Value", "Ok", "Stack", "Top", "Position"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosNextGreater%d_%d", body.Span().Start, index)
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
	old := source(ctx, body)
	template := `{
@P@Count = \count(@INPUT@);
@P@Ok = true;@P@Ordinal = 0;
foreach (@INPUT@ as @P@Key => @P@Value) {
if (@P@Key !== @P@Ordinal || !\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false; break;}
@P@Ordinal++;
}
unset(@P@Key, @P@Value);
if (@P@Ok) {
@OUT@ = \array_fill(0, @P@Count, null);
@P@Stack = array();@P@Top = 0;
foreach (@INPUT@ as @P@Key => @P@Value) {
while (@P@Top > 0 && @INPUT@[@P@Stack[@P@Top - 1]] < @P@Value) {
@P@Top--;@P@Position = @P@Stack[@P@Top];@OUT@[@P@Position] = @P@Value;unset(@P@Stack[@P@Top]);
}
@P@Stack[@P@Top] = @P@Key;@P@Top++;
}
@CLEAR@
return @OUT@;
}
@CLEAR@
@FALLBACK@
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@OUT@", "$"+out, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", old[1:len(old)-1]).Replace(template)
	return diagnostic.Fix{Title: "Resolve next-greater values with a monotonic stack", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}
