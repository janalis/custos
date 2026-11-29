package quadraticsubarrayrangesum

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
	totalInit := assignment(body.Stmts[1])
	if totalInit == nil || !integer(totalInit.Value, "0") {
		return nil, nil
	}
	total := variable(totalInit.Var)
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
	minInit, maxInit := assignment(outerBody[0]), assignment(outerBody[1])
	if minInit == nil || maxInit == nil || !semanticquery.ReadsGlobalConstant(ctx, minInit.Value, "PHP_INT_MAX") || !integer(maxInit.Value, "0") {
		return nil, nil
	}
	minimum, maximum := variable(minInit.Var), variable(maxInit.Var)
	inner, ok := outerBody[2].(*syntax.For)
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
	if !updateBound(ctx, innerBody[0], input, j, minimum, syntax.TLess) || !updateBound(ctx, innerBody[1], input, j, maximum, syntax.TGreater) {
		return nil, nil
	}
	addStmt, ok := innerBody[2].(*syntax.ExprStmt)
	if !ok {
		return nil, nil
	}
	add, ok := addStmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || variable(add.Var) != total {
		return nil, nil
	}
	difference, ok := add.Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus || variable(difference.Left) != maximum || variable(difference.Right) != minimum {
		return nil, nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != total || !safeRoles(ctx, n, body, outer, p, []string{input, size, total, minimum, maximum, i, j}) {
		return nil, nil
	}
	return outer, []diagnostic.Fix{optimize(ctx, n, body, input, total)}
}

func updateBound(ctx *analysis.Context, s syntax.Stmt, input, index, bound string, op syntax.TokenKind) bool {
	if update := assignment(s); update != nil {
		name := "min"
		if op == syntax.TGreater {
			name = "max"
		}
		args := nativeArgs(ctx, update.Value, name, 2)
		return variable(update.Var) == bound && args != nil && variable(args[0]) == bound && at(args[1], input, index)
	}
	test, ok := s.(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return false
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != op || !at(condition.Left, input, index) || variable(condition.Right) != bound {
		return false
	}
	save := assignment(only(test.Body))
	return save != nil && variable(save.Var) == bound && at(save.Value, input, index)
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
	tails := []string{"Count", "A", "B", "Triangles", "Bound", "Ordinal", "Key", "Value", "Ok", "Stack", "Top", "Position", "At", "Previous", "Left", "Right", "MaxTotal", "MinTotal"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosRangeSum%d_%d", body.Span().Start, index)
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
@P@Count = \count(@INPUT@);@P@Ok = @P@Count < \PHP_INT_MAX;@P@Triangles = 0;
if (@P@Ok) {
@P@A = @P@Count;@P@B = @P@Count + 1;
if (@P@A % 2 === 0) {@P@A = \intdiv(@P@A, 2);} else {@P@B = \intdiv(@P@B, 2);}
if (@P@A > \intdiv(\PHP_INT_MAX, @P@B)) {@P@Ok = false;} else {@P@Triangles = @P@A * @P@B;}
}
@P@Bound = @P@Triangles === 0 ? \PHP_INT_MAX : \intdiv(\PHP_INT_MAX, @P@Triangles);@P@Ordinal = 0;
if (@P@Ok) {
foreach (@INPUT@ as @P@Key => @P@Value) {
if (@P@Key !== @P@Ordinal || !\is_int(@P@Value) || @P@Value < 0 || @P@Value > @P@Bound || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false;break;}@P@Ordinal++;
}
unset(@P@Key,@P@Value);
}
if (@P@Ok) {
@P@Stack = array();@P@Top = 0;@P@MaxTotal = 0;
for (@P@Position = 0; @P@Position < @P@Count; @P@Position++) {
while (@P@Top > 0 && @INPUT@[@P@Stack[@P@Top - 1]] <= @INPUT@[@P@Position]) {
@P@Top--;@P@At = @P@Stack[@P@Top];@P@Previous = @P@Top === 0 ? -1 : @P@Stack[@P@Top - 1];
@P@Left = @P@At - @P@Previous;@P@Right = @P@Position - @P@At;@P@MaxTotal += @INPUT@[@P@At] * @P@Left * @P@Right;unset(@P@Stack[@P@Top]);
}
@P@Stack[@P@Top] = @P@Position;@P@Top++;
}
while (@P@Top > 0) {
@P@Top--;@P@At = @P@Stack[@P@Top];@P@Previous = @P@Top === 0 ? -1 : @P@Stack[@P@Top - 1];
@P@Left = @P@At - @P@Previous;@P@Right = @P@Count - @P@At;@P@MaxTotal += @INPUT@[@P@At] * @P@Left * @P@Right;unset(@P@Stack[@P@Top]);
}
@P@Stack = array();@P@Top = 0;@P@MinTotal = 0;
for (@P@Position = 0; @P@Position < @P@Count; @P@Position++) {
while (@P@Top > 0 && @INPUT@[@P@Stack[@P@Top - 1]] >= @INPUT@[@P@Position]) {
@P@Top--;@P@At = @P@Stack[@P@Top];@P@Previous = @P@Top === 0 ? -1 : @P@Stack[@P@Top - 1];
@P@Left = @P@At - @P@Previous;@P@Right = @P@Position - @P@At;@P@MinTotal += @INPUT@[@P@At] * @P@Left * @P@Right;unset(@P@Stack[@P@Top]);
}
@P@Stack[@P@Top] = @P@Position;@P@Top++;
}
while (@P@Top > 0) {
@P@Top--;@P@At = @P@Stack[@P@Top];@P@Previous = @P@Top === 0 ? -1 : @P@Stack[@P@Top - 1];
@P@Left = @P@At - @P@Previous;@P@Right = @P@Count - @P@At;@P@MinTotal += @INPUT@[@P@At] * @P@Left * @P@Right;unset(@P@Stack[@P@Top]);
}
@BEST@ = @P@MaxTotal - @P@MinTotal;
@CLEAR@
return @BEST@;
}
@CLEAR@
@FALLBACK@
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@BEST@", "$"+best, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", old[1:len(old)-1]).Replace(template)
	return diagnostic.Fix{Title: "Sum interval ranges from maximum and minimum ownership spans", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}
