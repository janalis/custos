package quadraticlongesttargetsumsubarray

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
	if body == nil || len(body.Stmts) != 4 || len(params) != 2 {
		return nil, nil
	}
	param := params[0]
	if param.ByRef || param.Variadic || param.Default != nil || param.Var == nil || param.Type == nil || !strings.EqualFold(source(ctx, param.Type), "array") {
		return nil, nil
	}
	targetParam := params[1]
	if targetParam.ByRef || targetParam.Variadic || targetParam.Default != nil || targetParam.Var == nil || targetParam.Type == nil || !strings.EqualFold(source(ctx, targetParam.Type), "int") {
		return nil, nil
	}
	target := targetParam.Var.Name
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
	sumInit := assignment(outerBody[0])
	if sumInit == nil || !integer(sumInit.Value, "0") {
		return nil, nil
	}
	sum := variable(sumInit.Var)
	inner, ok := outerBody[1].(*syntax.For)
	if !ok {
		return nil, nil
	}
	j := loopIndex(inner, size, i)
	if j == "" {
		return nil, nil
	}
	innerBody := statements(inner.Body)
	if len(innerBody) != 2 {
		return nil, nil
	}
	addStatement, ok := innerBody[0].(*syntax.ExprStmt)
	if !ok {
		return nil, nil
	}
	add, ok := addStatement.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || variable(add.Var) != sum || !at(add.Value, input, j) {
		return nil, nil
	}
	selectBest, ok := innerBody[1].(*syntax.If)
	if !ok || selectBest.Else != nil || len(selectBest.ElseIfs) != 0 {
		return nil, nil
	}
	var zeroExpr, betterExpr syntax.Expr
	saveBody := selectBest.Body
	if both, ok := selectBest.Cond.(*syntax.Binary); ok && both.Op.Kind == syntax.TBooleanAnd {
		zeroExpr, betterExpr = both.Left, both.Right
	} else {
		zeroExpr = selectBest.Cond
		nested, ok := only(selectBest.Body).(*syntax.If)
		if !ok || nested.Else != nil || len(nested.ElseIfs) != 0 {
			return nil, nil
		}
		betterExpr = nested.Cond
		saveBody = nested.Body
	}
	zero, ok := zeroExpr.(*syntax.Binary)
	if !ok || zero.Op.Kind != syntax.TIsIdentical {
		return nil, nil
	}
	if _, _, ok := astquery.Operands(zero, func(first, second syntax.Expr) bool {
		return variable(first) == sum && variable(second) == target
	}); !ok {
		return nil, nil
	}
	better, ok := betterExpr.(*syntax.Binary)
	if !ok || better.Op.Kind != syntax.TGreater || !windowLength(better.Left, j, i) || variable(better.Right) != best {
		return nil, nil
	}
	saveBest := assignment(only(saveBody))
	if saveBest == nil || variable(saveBest.Var) != best || !windowLength(saveBest.Value, j, i) {
		return nil, nil
	}
	ret, ok := body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != best {
		return nil, nil
	}
	seen := map[string]bool{}
	for _, name := range []string{input, target, size, best, sum, i, j} {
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
	return outer, []diagnostic.Fix{optimize(ctx, n, body, input, target, best)}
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

func optimize(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, target, best string) diagnostic.Fix {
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
	tails := []string{"Count", "Bound", "Ordinal", "Key", "Value", "Ok", "Seen", "Prefix", "Position", "Length", "Half", "Needed"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosTargetLength%d_%d", body.Span().Start, index)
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
@P@Half = \intdiv(\PHP_INT_MAX, 2);
@P@Bound = @P@Count === 0 ? @P@Half : \intdiv(@P@Half, @P@Count);
@P@Ok = @P@Count <= @P@Half && @TARGET@ >= -@P@Half && @TARGET@ <= @P@Half;@P@Ordinal = 0;
if (@P@Ok) {
foreach (@INPUT@ as @P@Key => @P@Value) {
if (@P@Key !== @P@Ordinal || !\is_int(@P@Value) || @P@Value < -@P@Bound || @P@Value > @P@Bound || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false;break;}@P@Ordinal++;
}
unset(@P@Key,@P@Value);
}
if (@P@Ok) {
@P@Seen = array(0 => -1);@P@Prefix = 0;@BEST@ = 0;
for (@P@Position = 0; @P@Position < @P@Count; @P@Position++) {
@P@Prefix += @INPUT@[@P@Position];
@P@Needed = @P@Prefix - @TARGET@;
if (isset(@P@Seen[@P@Needed])) {
@P@Length = @P@Position - @P@Seen[@P@Needed];if (@P@Length > @BEST@) {@BEST@ = @P@Length;}
}
if (!isset(@P@Seen[@P@Prefix])) {@P@Seen[@P@Prefix] = @P@Position;}
}
@CLEAR@
return @BEST@;
}
@CLEAR@
@FALLBACK@
}`

	replacement := strings.NewReplacer("@TARGET@", "$"+target, "@BEST@", "$"+best, "@INPUT@", "$"+input, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", old[1:len(old)-1]).Replace(template)
	return diagnostic.Fix{Title: "Find target-sum lengths from earliest prefix positions", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}

func windowLength(e syntax.Expr, j, i string) bool {
	sum, ok := e.(*syntax.Binary)
	if !ok || sum.Op.Kind != syntax.TPlus || !integer(sum.Right, "1") {
		return false
	}
	difference, ok := sum.Left.(*syntax.Binary)
	return ok && difference.Op.Kind == syntax.TMinus && variable(difference.Left) == j && variable(difference.Right) == i
}
