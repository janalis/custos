package repeatedarrayrotation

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
	if body == nil || len(body.Stmts) != 2 || len(params) != 2 {
		return nil, nil
	}
	for i, p := range params {
		want := "array"
		if i == 1 {
			want = "int"
		}
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(source(ctx, p.Type), want) {
			return nil, nil
		}
	}
	input, steps := params[0].Var.Name, params[1].Var.Name
	loop, ok := body.Stmts[0].(*syntax.For)
	if !ok {
		return nil, nil
	}
	index := loopIndex(loop, steps)
	if index == "" {
		return nil, nil
	}
	stmts := statements(loop.Body)
	if len(stmts) != 2 {
		return nil, nil
	}
	firstInit := assignment(stmts[0])
	if firstInit == nil {
		return nil, nil
	}
	first := variable(firstInit.Var)
	args := nativeArgs(ctx, firstInit.Value, "array_shift", 1)
	if args == nil || variable(args[0]) != input {
		return nil, nil
	}
	appendFirst := assignment(stmts[1])
	if appendFirst == nil || variable(appendFirst.Value) != first {
		return nil, nil
	}
	dst, ok := appendFirst.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != input {
		return nil, nil
	}
	ret, ok := body.Stmts[1].(*syntax.Return)
	if !ok || variable(ret.Expr) != input {
		return nil, nil
	}
	names := map[string]bool{}
	for _, name := range []string{input, steps, index, first} {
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
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, params[1].Var, nil) || astquery.HasComment(ctx.File, body.Span()) {
		return nil, nil
	}
	return loop, []diagnostic.Fix{optimize(ctx, n, body, input, steps)}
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

func integer(e syntax.Expr, raw string) bool {
	literal, ok := e.(*syntax.Literal)
	return ok && literal.LitKind == syntax.LitInt && literal.Raw == raw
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
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return ""
	}
	index := variable(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || variable(cond.Left) != index {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || variable(step.Var) != index {
		return ""
	}
	ascending := integer(init.Value, "0") && cond.Op.Kind == syntax.TLess && variable(cond.Right) == limit && step.Op.Kind == syntax.TInc
	descending := variable(init.Value) == limit && cond.Op.Kind == syntax.TGreater && integer(cond.Right, "0") && step.Op.Kind == syntax.TDec
	if !ascending && !descending {
		return ""
	}
	return index
}

type namesKey struct{ scope syntax.Node }

func optimize(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, steps string) diagnostic.Fix {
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
	tails := []string{"Count", "Ordinal", "Key", "Value", "Ok", "Offset"}
	prefix := ""
	for index := 0; ; index++ {
		prefix = fmt.Sprintf("$__custosRotation%d_%d", body.Span().Start, index)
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
@P@Count = \count(@INPUT@);@P@Ok = @P@Count >= 2 && @STEPS@ >= 2;@P@Ordinal = 0;
if (@P@Ok) {
foreach (@INPUT@ as @P@Key => @P@Value) {
if (@P@Key !== @P@Ordinal || (!\is_scalar(@P@Value) && @P@Value !== null) || \ReflectionReference::fromArrayElement(@INPUT@, @P@Key) !== null) {@P@Ok = false;break;}@P@Ordinal++;
}
unset(@P@Key,@P@Value);
}
if (@P@Ok) {
@P@Offset = @STEPS@ % @P@Count;
@INPUT@ = \array_merge(\array_slice(@INPUT@, @P@Offset), \array_slice(@INPUT@, 0, @P@Offset));
\reset(@INPUT@);
@CLEAR@
return @INPUT@;
}
@CLEAR@
@FALLBACK@
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@STEPS@", "$"+steps, "@P@", prefix, "@CLEAR@", clear, "@FALLBACK@", old[1:len(old)-1]).Replace(template)
	return diagnostic.Fix{Title: "Rotate a list with two slices and a fresh merge", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}
}
