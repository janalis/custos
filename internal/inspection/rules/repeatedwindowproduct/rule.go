// Package repeatedwindowproduct implements the native RepeatedWindowProduct inspection.
package repeatedwindowproduct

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

const message = "Maintain a rolling window product: repeated slicing and multiplication can become O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the window-product inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedWindowProduct" }
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}
func (rule) Semantic() {}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func literal(e syntax.Expr, raw string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func args(ctx *analysis.Context, e syntax.Expr, name string, n int) []syntax.Expr {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return nil
	}
	call, _ = semanticquery.GlobalCall(ctx, call, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != n {
		return nil
	}
	out := make([]syntax.Expr, 0, n)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return nil
		}
		out = append(out, a.Value)
	}
	return out
}

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.Op.Kind != syntax.TEqual || a.ByRef {
		return nil
	}
	return a
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	p := params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	widthParam := params[1]
	if widthParam.ByRef || widthParam.Variadic || widthParam.Default != nil || widthParam.Var == nil {
		return
	}
	widthType, ok := widthParam.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(widthType.Value, "int") {
		return
	}
	width := widthParam.Var.Name
	input := p.Var.Name
	if input == "" || width == "" || input == "this" || width == "this" || superglobal(input) || superglobal(width) || width == input {
		return
	}
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == "this" || out == input || out == width || superglobal(out) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start, ok := loop.Init[0].(*syntax.Assign)
	if !ok || start.ByRef || start.Op.Kind != syntax.TEqual || !literal(start.Value, "0") {
		return
	}
	counter := variable(start.Var)
	if counter == "" || counter == "this" || counter == input || counter == out || counter == width || superglobal(counter) {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || variable(condition.Left) != counter {
		return
	}
	bound, ok := condition.Right.(*syntax.Binary)
	if !ok || bound.Op.Kind != syntax.TMinus || variable(bound.Right) != width {
		return
	}
	count := args(ctx, bound.Left, "count", 1)
	if len(count) != 1 || variable(count[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != counter {
		return
	}
	materialized := ""
	var sliceExpr syntax.Expr
	appendStatement := only(loop.Body)
	if block, ok := loop.Body.(*syntax.Block); ok && len(block.Stmts) == 2 {
		local := assign(block.Stmts[0])
		if local == nil {
			return
		}
		materialized = variable(local.Var)
		if materialized == "" || materialized == "this" || superglobal(materialized) || materialized == input || materialized == width || materialized == out || materialized == counter {
			return
		}
		sliceExpr = local.Value
		appendStatement = block.Stmts[1]
	}
	appendExpr := assign(appendStatement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	sum := args(ctx, appendExpr.Value, "array_product", 1)
	if len(sum) != 1 {
		return
	}
	if materialized != "" {
		if variable(sum[0]) != materialized {
			return
		}
	} else {
		sliceExpr = sum[0]
	}
	slice := args(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != input || variable(slice[1]) != counter || variable(slice[2]) != width {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{input, width, out, counter, materialized} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(loop, message, fix(ctx, n, body, input, width)...)
}

func callable(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch fn := n.(type) {
	case *syntax.Function:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Method:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Closure:
		return fn.Body, fn.Params, fn.ByRef
	}
	return nil, nil, true
}

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func freshPrefix(fn syntax.Node) string {
	names := make(map[string]bool)
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosWindowProduct"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Values", "Key", "Value", "Global", "Product", "Zeros", "Index", "Outgoing", "Incoming", "Result"} {
			if names[prefix+suffix] {
				collision = true
				break
			}
		}
		if !collision {
			return prefix
		}
	}
}

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, width string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	names := []string{"Count", "Values", "Key", "Value", "Global", "Product", "Zeros", "Index", "Outgoing", "Incoming", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\count(@VALUES@);
if(@WIDTH@>0&&@WIDTH@>@P@Count){return array();}
if(@P@Count<2||@P@Count===\PHP_INT_MAX||@WIDTH@<2){@FALLBACK@}
@P@Global=1;
foreach(@VALUES@ as @P@Key=>@P@Value){
if(!\is_int(@P@Value)||@P@Value<0||\ReflectionReference::fromArrayElement(@VALUES@,@P@Key)!==null){@FALLBACK@}
if(@P@Value!==0){if(@P@Global>\intdiv(\PHP_INT_MAX,@P@Value)){@FALLBACK@}@P@Global*=@P@Value;}
}
@P@Values=\array_values(@VALUES@);@P@Product=1;@P@Zeros=0;
for(@P@Index=0;@P@Index<@WIDTH@;@P@Index++){if(@P@Values[@P@Index]===0){@P@Zeros++;}else{@P@Product*=@P@Values[@P@Index];}}
@P@Result=array(@P@Zeros>0?0:@P@Product);
for(@P@Index=@WIDTH@;@P@Index<@P@Count;@P@Index++){
@P@Outgoing=@P@Values[@P@Index-@WIDTH@];if(@P@Outgoing===0){@P@Zeros--;}else{@P@Product=\intdiv(@P@Product,@P@Outgoing);}
@P@Incoming=@P@Values[@P@Index];if(@P@Incoming===0){@P@Zeros++;}else{@P@Product*=@P@Incoming;}
@P@Result[]=@P@Zeros>0?0:@P@Product;
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+input, "@WIDTH@", "$"+width, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Maintain integer window products (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}

func superglobal(name string) bool { return syntax.Superglobal(name) }
