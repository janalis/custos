// Package repeatedrangedistinctcount implements the native RepeatedRangeDistinctCount inspection.
package repeatedrangedistinctcount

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

const message = "Index latest occurrences: repeated slice deduplication can become expected O((n+q)*log(n)) time with O(n+q) auxiliary space; retain query order and empty-range zeros."

type rule struct{}

// New constructs the repeated range-distinct inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedRangeDistinctCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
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

func queryIndex(e syntax.Expr, query, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != query {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if values == queries {
		return
	}
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != queries {
		return
	}
	query := variable(loop.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	statement := loop.Body
	if body, ok := statement.(*syntax.Block); ok {
		if len(body.Stmts) != 1 {
			return
		}
		statement = body.Stmts[0]
	}
	appendExpr := assign(statement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	sum := args(ctx, appendExpr.Value, "count", 1)
	if len(sum) != 1 {
		return
	}
	unique := args(ctx, sum[0], "array_unique", 1)
	if len(unique) != 1 {
		return
	}
	slice := args(ctx, unique[0], "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != values || !queryIndex(slice[1], query, "0") || !queryIndex(slice[2], query, "1") {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message, fix(ctx, fn, values, queries)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, values, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}

	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	suffixes := []string{"Count", "Key", "Value", "Values", "QueryCount", "QueryKey", "Query", "Offset", "Length", "End", "Position", "ByEnd", "Result", "Tree", "Last", "Index", "Step", "Low", "Request", "Prefix"}
	cleanup := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		cleanup = append(cleanup, prefix+suffix)
	}
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + body[1:len(body)-1]
	template := `{
@P@Count = \count(@VALUES@);
@P@QueryCount = \count(@QUERIES@);
if (@P@Count < 2 || @P@QueryCount < @P@Count || @P@Count >= \PHP_INT_MAX) {@FALLBACK@}
foreach (@VALUES@ as @P@Key => @P@Value) {
if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@VALUES@, @P@Key) !== null) {@FALLBACK@}
}
@P@Values = \array_values(@VALUES@);
@P@ByEnd = array();
@P@Result = \array_fill(0, @P@QueryCount, 0);
@P@Position = 0;
foreach (@QUERIES@ as @P@QueryKey => @P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query) !== 2 || !\array_key_exists(0, @P@Query) || !\array_key_exists(1, @P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || @P@Query[0] < 0 || @P@Query[1] < 0 || \ReflectionReference::fromArrayElement(@QUERIES@, @P@QueryKey) !== null || \ReflectionReference::fromArrayElement(@P@Query, 0) !== null || \ReflectionReference::fromArrayElement(@P@Query, 1) !== null) {@FALLBACK@}
@P@Offset = @P@Query[0];
if (@P@Offset > @P@Count) {@P@Offset = @P@Count;}
@P@Length = @P@Query[1];
if (@P@Length > @P@Count - @P@Offset) {@P@Length = @P@Count - @P@Offset;}
if (@P@Length !== 0) {
@P@End = @P@Offset + @P@Length;
@P@ByEnd[@P@End][] = array(@P@Offset, @P@Position);
}
@P@Position++;
}
@P@Tree = \array_fill(0, @P@Count + 1, 0);
@P@Last = array();
@P@Prefix = static function (array @P@Tree, int @P@At) {
@P@Sum = 0;
while (@P@At > 0) {@P@Sum += @P@Tree[@P@At]; @P@At -= @P@At & -@P@At;}
return @P@Sum;
};
for (@P@Index = 0; @P@Index < @P@Count; @P@Index++) {
@P@Value = @P@Values[@P@Index];
if (isset(@P@Last[@P@Value])) {
@P@Step = @P@Last[@P@Value];
while (@P@Step <= @P@Count) {
--@P@Tree[@P@Step];
@P@Low = @P@Step & -@P@Step;
if (@P@Low > @P@Count - @P@Step) {break;}
@P@Step += @P@Low;
}
}
@P@Step = @P@Index + 1;
while (@P@Step <= @P@Count) {
++@P@Tree[@P@Step];
@P@Low = @P@Step & -@P@Step;
if (@P@Low > @P@Count - @P@Step) {break;}
@P@Step += @P@Low;
}
@P@Last[@P@Value] = @P@Index + 1;
if (isset(@P@ByEnd[@P@Index + 1])) {
foreach (@P@ByEnd[@P@Index + 1] as @P@Request) {
@P@Result[@P@Request[1]] = @P@Prefix(@P@Tree, @P@Index + 1) - @P@Prefix(@P@Tree, @P@Request[0]);
}
}
}
return @P@Result;
}`
	replacement := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", prefix).Replace(template)

	return []diagnostic.Fix{{Title: "Answer distinct ranges from latest occurrences", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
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

func freshPrefix(fn *syntax.Function) string {
	names := make(map[string]bool)
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosRangeDistinct"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Value", "Values", "QueryCount", "QueryKey", "Query", "Offset", "Length", "End", "Position", "ByEnd", "Result", "Tree", "Last", "Index", "Step", "Low", "Request", "Prefix", "At", "Sum"} {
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
