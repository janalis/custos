// Package repeatedsubstringpalindrome implements the native RepeatedSubstringPalindrome inspection.
package repeatedsubstringpalindrome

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

const message = "Index substring palindrome radii: repeated slicing and reversal can become O(n+q) time with O(n) auxiliary space."

type rule struct{}

// New constructs the rolling middle-rank inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSubstringPalindrome" }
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
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func assignment(e syntax.Expr) *syntax.Assign {
	a, ok := e.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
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

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for i, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if i == 0 {
			want = "string"
		}
		if !ok || !strings.EqualFold(typ.Value, want) {
			return
		}
	}
	input, width := params[0].Var.Name, params[1].Var.Name
	if input == width {
		return
	}
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == input || out == width || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != width {
		return
	}
	index := variable(loop.Value)
	if badName(index) || index == input || index == width || index == out {
		return
	}
	loopBody, ok := loop.Body.(*syntax.Block)
	if !ok || len(loopBody.Stmts) != 2 {
		return
	}
	fresh := assign(loopBody.Stmts[0])
	if fresh == nil {
		return
	}
	window := variable(fresh.Var)
	if badName(window) || window == input || window == width || window == index || window == out {
		return
	}
	slice := args(ctx, fresh.Value, "substr", 3)
	if len(slice) != 3 || variable(slice[0]) != input || !queryIndex(slice[1], index, "0") || !queryIndex(slice[2], index, "1") {
		return
	}
	appendExpr := assign(loopBody.Stmts[1])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	comparison, ok := appendExpr.Value.(*syntax.Binary)
	if !ok || comparison.Op.Kind != syntax.TIsIdentical {
		return
	}
	if _, _, ok := astquery.Operands(comparison, func(first, second syntax.Expr) bool {
		reverse := args(ctx, second, "strrev", 1)
		return variable(first) == window && len(reverse) == 1 && variable(reverse[0]) == window
	}); !ok {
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
			for _, role := range []string{input, width, out, index, window} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(loop, message, fix(ctx, n, body, input, width)...)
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
		prefix := "__custosPalindrome"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Query", "Odd", "Even", "Left", "Right", "Center", "Radius", "Mirror", "Limit", "Offset", "Length", "Half", "Result"} {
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

func callable(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch f := n.(type) {
	case *syntax.Function:
		return f.Body, f.Params, f.ByRef
	case *syntax.Method:
		return f.Body, f.Params, f.ByRef
	case *syntax.Closure:
		return f.Body, f.Params, f.ByRef
	}
	return nil, nil, true
}

func queryIndex(e syntax.Expr, name, raw string) bool {
	d, ok := e.(*syntax.ArrayDimFetch)
	return ok && !d.Curly && variable(d.Var) == name && integer(d.Dim, raw)
}

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	names := []string{"Count", "Key", "Query", "Odd", "Even", "Left", "Right", "Center", "Radius", "Mirror", "Limit", "Offset", "Length", "Half", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\strlen(@INPUT@);
if (@P@Count<2 || @P@Count>\intdiv(\PHP_INT_MAX,2) || \count(@QUERIES@)<@P@Count){@FALLBACK@}
foreach(@QUERIES@ as @P@Key=>@P@Query){if(!\is_array(@P@Query)||\count(@P@Query)!==2||!\array_key_exists(0,@P@Query)||!\array_key_exists(1,@P@Query)||!\is_int(@P@Query[0])||!\is_int(@P@Query[1])||@P@Query[0]<0||@P@Query[1]<0||\ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null||\ReflectionReference::fromArrayElement(@P@Query,0)!==null||\ReflectionReference::fromArrayElement(@P@Query,1)!==null){@FALLBACK@}}
@P@Odd=array();@P@Left=0;@P@Right=-1;
for(@P@Center=0;@P@Center<@P@Count;@P@Center++){
@P@Radius=1;
if(@P@Center<=@P@Right){@P@Mirror=@P@Left+(@P@Right-@P@Center);@P@Limit=@P@Right-@P@Center+1;@P@Radius=@P@Odd[@P@Mirror]<@P@Limit?@P@Odd[@P@Mirror]:@P@Limit;}
while(@P@Radius<=@P@Center&&@P@Radius<@P@Count-@P@Center&&@INPUT@[@P@Center-@P@Radius]===@INPUT@[@P@Center+@P@Radius]){@P@Radius++;}
@P@Odd[]=@P@Radius;
if(@P@Center+@P@Radius-1>@P@Right){@P@Left=@P@Center-@P@Radius+1;@P@Right=@P@Center+@P@Radius-1;}
}
@P@Even=array();@P@Left=0;@P@Right=-1;
for(@P@Center=0;@P@Center<@P@Count;@P@Center++){
@P@Radius=0;
if(@P@Center<=@P@Right){@P@Mirror=@P@Left+(@P@Right-@P@Center)+1;@P@Limit=@P@Right-@P@Center+1;@P@Radius=@P@Even[@P@Mirror]<@P@Limit?@P@Even[@P@Mirror]:@P@Limit;}
while(@P@Radius<@P@Center&&@P@Radius<@P@Count-@P@Center&&@INPUT@[@P@Center-@P@Radius-1]===@INPUT@[@P@Center+@P@Radius]){@P@Radius++;}
@P@Even[]=@P@Radius;
if(@P@Center+@P@Radius-1>@P@Right){@P@Left=@P@Center-@P@Radius;@P@Right=@P@Center+@P@Radius-1;}
}
@P@Result=array();
foreach(@QUERIES@ as @P@Query){@P@Offset=@P@Query[0];@P@Length=@P@Query[1];if(@P@Offset>=@P@Count||@P@Length===0){@P@Result[]=true;continue;}if(@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}@P@Half=\intdiv(@P@Length,2);@P@Center=@P@Offset+@P@Half;@P@Result[]=@P@Length%2===1?@P@Odd[@P@Center]>=@P@Half+1:@P@Even[@P@Center]>=@P@Half;}
return @P@Result;
}`
	text := strings.NewReplacer("@INPUT@", "$"+input, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index byte-palindrome radii (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
