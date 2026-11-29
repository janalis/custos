// Package repeatedrangekthselection implements the native RepeatedRangeKthSelection inspection.
package repeatedrangekthselection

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

const message = "Index repeated range ranks: repeated slice sorting can become O(n log n+q log n) time with O(n log n) auxiliary space."

type rule struct{}

// New constructs the range order-statistic inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeKthSelection" }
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
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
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
	if !ok || len(loopBody.Stmts) != 3 {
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
	slice := args(ctx, fresh.Value, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != input || !queryIndex(slice[1], index, "0") || !queryIndex(slice[2], index, "1") {
		return
	}
	sorted, ok := loopBody.Stmts[1].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := sorted.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, operation := semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if call == nil {
		return
	}
	sortArgs := args(ctx, call, operation, 1)
	if len(sortArgs) != 1 || variable(sortArgs[0]) != window {
		return
	}
	appendExpr := assign(loopBody.Stmts[2])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	middle, ok := appendExpr.Value.(*syntax.ArrayDimFetch)
	if !ok || middle.Curly || variable(middle.Var) != window {
		return
	}
	if !queryIndex(middle.Dim, index, "2") {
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
	ctx.ReportNode(loop, message, fix(ctx, n, body, input, width, operation)...)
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
		prefix := "__custosRangeKth"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Value", "Values", "Sorted", "Distinct", "Low", "High", "Mid", "Rank", "Size", "Depth", "Probe", "Roots", "Left", "Right", "Freq", "Old", "Node", "Child", "New", "Position", "Clone", "Query", "Offset", "Length", "Start", "End", "Need", "Mass", "Result"} {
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

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, input, queries, operation string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	tails := []string{"Count", "Key", "Value", "Values", "Sorted", "Distinct", "Low", "High", "Mid", "Rank", "Size", "Depth", "Probe", "Roots", "Left", "Right", "Freq", "Old", "Node", "Child", "New", "Position", "Clone", "Query", "Offset", "Length", "Start", "End", "Need", "Mass", "Result"}
	clear := make([]string, 0, len(tails))
	for _, s := range tails {
		clear = append(clear, p+s)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(clear, ",") + ");" + old[1:len(old)-1]
	need := `@P@Query[2]+1`
	if operation == "rsort" {
		need = `@P@Length-@P@Query[2]`
	}
	template := `{
@P@Count = \count(@INPUT@);
if (@P@Count < 2 || @P@Count === \PHP_INT_MAX || \count(@QUERIES@) < @P@Count) {@FALLBACK@}
foreach (@INPUT@ as @P@Key => @P@Value) {if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@INPUT@,@P@Key) !== null) {@FALLBACK@}}
foreach (@QUERIES@ as @P@Key => @P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query)!==3 || !\array_key_exists(0,@P@Query) || !\array_key_exists(1,@P@Query) || !\array_key_exists(2,@P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || !\is_int(@P@Query[2]) || @P@Query[2]<0 || @P@Query[0]<0 || @P@Query[1]<=0 || @P@Query[0]>=@P@Count || \ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null || \ReflectionReference::fromArrayElement(@P@Query,0)!==null || \ReflectionReference::fromArrayElement(@P@Query,1)!==null || \ReflectionReference::fromArrayElement(@P@Query,2)!==null) {@FALLBACK@}
@P@Offset=@P@Query[0];@P@Length=@P@Query[1];if(@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}if(@P@Query[2]>=@P@Length){@FALLBACK@}
}
@P@Values = \array_values(@INPUT@);
@P@Sorted = @P@Values;
\sort(@P@Sorted,\SORT_REGULAR);
@P@Distinct = array();
foreach (@P@Sorted as @P@Value) {if (@P@Distinct===array() || @P@Distinct[\count(@P@Distinct)-1]!==@P@Value) {@P@Distinct[]=@P@Value;}}
unset(@P@Sorted);
@P@Size=\count(@P@Distinct);
@P@Depth=1;
for (@P@Probe=@P@Size;@P@Probe>1;@P@Probe=\intdiv(@P@Probe,2)+@P@Probe%2) {@P@Depth++;}
if (@P@Count>\intdiv(\PHP_INT_MAX-1,@P@Depth)) {@FALLBACK@}
@P@Left=array(0); @P@Right=array(0); @P@Freq=array(0); @P@Roots=array(0);
@P@Clone=static function(@P@Old) use (&@P@Left,&@P@Right,&@P@Freq) {
@P@New=\count(@P@Freq);@P@Left[]=@P@Left[@P@Old];@P@Right[]=@P@Right[@P@Old];@P@Freq[]=@P@Freq[@P@Old]+1;return @P@New;
};
foreach (@P@Values as @P@Value) {
@P@Low=0;@P@High=@P@Size;
while (@P@Low<@P@High) {@P@Mid=@P@Low+\intdiv(@P@High-@P@Low,2);if (@P@Distinct[@P@Mid]<@P@Value){@P@Low=@P@Mid+1;}else{@P@High=@P@Mid;}}
@P@Rank=@P@Low;@P@Node=@P@Clone(@P@Roots[\count(@P@Roots)-1]);@P@Roots[]=@P@Node;@P@Low=0;@P@High=@P@Size;
while (@P@High-@P@Low>1) {
@P@Mid=@P@Low+\intdiv(@P@High-@P@Low,2);
if (@P@Rank<@P@Mid){@P@Child=@P@Clone(@P@Left[@P@Node]);@P@Left[@P@Node]=@P@Child;@P@High=@P@Mid;}else{@P@Child=@P@Clone(@P@Right[@P@Node]);@P@Right[@P@Node]=@P@Child;@P@Low=@P@Mid;}
@P@Node=@P@Child;
}
}
unset(@P@Values,@P@Clone);
@P@Result=array();
foreach (@QUERIES@ as @P@Query) {
@P@Offset=@P@Query[0];@P@Length=@P@Query[1];if (@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}
@P@Start=@P@Roots[@P@Offset];@P@End=@P@Roots[@P@Offset+@P@Length];@P@Need=@NEED@;@P@Low=0;@P@High=@P@Size;
while (@P@High-@P@Low>1) {
@P@Mid=@P@Low+\intdiv(@P@High-@P@Low,2);@P@Mass=@P@Freq[@P@Left[@P@End]]-@P@Freq[@P@Left[@P@Start]];
if (@P@Need<=@P@Mass){@P@Start=@P@Left[@P@Start];@P@End=@P@Left[@P@End];@P@High=@P@Mid;}else{@P@Need-=@P@Mass;@P@Start=@P@Right[@P@Start];@P@End=@P@Right[@P@End];@P@Low=@P@Mid;}
}
@P@Result[]=@P@Distinct[@P@Low];
}
return @P@Result;
}`
	text := strings.NewReplacer("@NEED@", strings.ReplaceAll(need, "@P@", p), "@INPUT@", "$"+input, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index range ranks (persistent frequency trees)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
