package quadratictrappedrainwater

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
	} else if variable(init.Value) != start {
		return ""
	}
	index := variable(init.Var)
	op := syntax.TLess
	if inclusive {
		op = syntax.TIsSmallerOrEqual
	}
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != op || variable(cond.Left) != index || variable(cond.Right) != limit {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return ""
	}
	return index
}

func inspect(ctx *analysis.Context, n syntax.Node) (syntax.Node, []diagnostic.Fix) {
	body, p := start(ctx, n)
	if body == nil {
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
	waterInit := assignment(body.Stmts[1])
	if waterInit == nil || !integer(waterInit.Value, "0") {
		return nil, nil
	}
	water := variable(waterInit.Var)
	outer, ok := body.Stmts[2].(*syntax.For)
	if !ok {
		return nil, nil
	}
	i := loopIndex(outer, size, "", false)
	if i == "" {
		return nil, nil
	}
	outerBody := statements(outer.Body)
	if len(outerBody) != 5 {
		return nil, nil
	}
	leftInit, rightInit := assignment(outerBody[0]), assignment(outerBody[2])
	if leftInit == nil || rightInit == nil || !integer(leftInit.Value, "0") || !integer(rightInit.Value, "0") {
		return nil, nil
	}
	left, right := variable(leftInit.Var), variable(rightInit.Var)
	leftLoop, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil, nil
	}
	jl := loopIndex(leftLoop, i, "", true)
	if jl == "" || !maxScan(only(leftLoop.Body), input, jl, left) {
		return nil, nil
	}
	rightLoop, ok := outerBody[3].(*syntax.For)
	if !ok {
		return nil, nil
	}
	jr := loopIndex(rightLoop, size, i, false)
	if jr == "" || !maxScan(only(rightLoop.Body), input, jr, right) {
		return nil, nil
	}
	addStmt, ok := outerBody[4].(*syntax.ExprStmt)
	if !ok {
		return nil, nil
	}
	add, ok := addStmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || variable(add.Var) != water {
		return nil, nil
	}
	difference, ok := add.Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus || !at(difference.Right, input, i) {
		return nil, nil
	}
	minimum := nativeArgs(ctx, difference.Left, "min", 2)
	if minimum == nil || variable(minimum[0]) != left || variable(minimum[1]) != right {
		return nil, nil
	}
	roles := []string{input, size, water, left, right, i, jl}
	if jr != jl {
		roles = append(roles, jr)
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != water || !safeRoles(ctx, n, body, outer, p, roles) {
		return nil, nil
	}
	return outer, []diagnostic.Fix{optimize(ctx, n, body, input, water)}
}

func maxScan(s syntax.Stmt, input, index, maximum string) bool {
	test, ok := s.(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return false
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !at(greater.Left, input, index) || variable(greater.Right) != maximum {
		return false
	}
	save := assignment(only(test.Body))
	return save != nil && variable(save.Var) == maximum && at(save.Value, input, index)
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
	tails := []string{"Count", "Bound", "Ordinal", "Key", "Value", "Ok", "Left", "Right", "LeftMax", "RightMax"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosRainWater%d_%d", body.Span().Start, index)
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
@P@Count = \count(@INPUT@);@P@Bound = @P@Count === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, @P@Count);@P@Ordinal = 0;@P@Ok = true;
foreach (@INPUT@ as @P@Key => @P@Value) {
if (@P@Key !== @P@Ordinal || !\is_int(@P@Value) || @P@Value < 0 || @P@Value > @P@Bound || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false;break;}@P@Ordinal++;
}
unset(@P@Key,@P@Value);
if (@P@Ok) {
@P@Left = 0;@P@Right = @P@Count - 1;@P@LeftMax = 0;@P@RightMax = 0;@BEST@ = 0;
while (@P@Left <= @P@Right) {
if (@INPUT@[@P@Left] <= @INPUT@[@P@Right]) {
if (@INPUT@[@P@Left] > @P@LeftMax) {@P@LeftMax = @INPUT@[@P@Left];}
@BEST@ += @P@LeftMax - @INPUT@[@P@Left];@P@Left++;
} else {
if (@INPUT@[@P@Right] > @P@RightMax) {@P@RightMax = @INPUT@[@P@Right];}
@BEST@ += @P@RightMax - @INPUT@[@P@Right];@P@Right--;
}
}
@CLEAR@
return @BEST@;
}
@CLEAR@
@FALLBACK@
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@BEST@", "$"+best, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", old[1:len(old)-1]).Replace(template)
	return diagnostic.Fix{Title: "Accumulate trapped water with two moving boundaries", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}
