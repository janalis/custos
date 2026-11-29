// Package repeatedrangeboundedcount implements the native RepeatedRangeBoundedCount inspection.
package repeatedrangeboundedcount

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

const message = "Index bounded range counts: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space."

type rule struct{}

// New constructs the bounded range-count inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeBoundedCount" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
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

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func queryIndex(e syntax.Expr, query, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != query {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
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
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
	if values == queries {
		return
	}
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || len(queryBody.Stmts) != 3 {
		return
	}
	zero := assign(queryBody.Stmts[0])
	if zero == nil {
		return
	}
	counter := variable(zero.Var)
	literal, ok := zero.Value.(*syntax.Literal)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	inner, ok := queryBody.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	slice, _ := semanticquery.GlobalCall(ctx, inner.Expr, "array_slice")
	if slice == nil {
		return
	}
	arguments := astquery.WrittenArguments(slice.Args)
	if len(arguments) != 3 {
		return
	}
	for _, arg := range arguments {
		if arg.Name != nil || arg.ByRef || arg.Unpack {
			return
		}
	}
	if variable(arguments[0].Value) != values || !queryIndex(arguments[1].Value, query, "0") || !queryIndex(arguments[2].Value, query, "1") {
		return
	}
	value := variable(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter {
		return
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := syntax.UnwrapParens(test.Cond).(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TBooleanAnd {
		return
	}
	lower, ok := syntax.UnwrapParens(condition.Left).(*syntax.Binary)
	if !ok || lower.Op.Kind != syntax.TIsGreaterOrEqual || variable(lower.Left) != value || !queryIndex(lower.Right, query, "2") {
		return
	}
	upper, ok := syntax.UnwrapParens(condition.Right).(*syntax.Binary)
	if !ok || upper.Op.Kind != syntax.TIsSmallerOrEqual || variable(upper.Left) != value || !queryIndex(upper.Right, query, "3") {
		return
	}
	increment, ok := only(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	step, ok := increment.Expr.(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != counter {
		return
	}
	appendExpr := assign(queryBody.Stmts[2])
	if appendExpr == nil || variable(appendExpr.Value) != counter {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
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
			for _, role := range []string{values, queries, out, query, counter, value} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(outer, message, fix(ctx, n, body, values, queries)...)
}

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, values, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	cleanup := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		cleanup = append(cleanup, p+suffix)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count = \count($@VALUES@);
@P@QueryCount = \count($@QUERIES@);
if (@P@Count < 2 || @P@QueryCount < @P@Count || @P@Count === \PHP_INT_MAX || @P@QueryCount > \intdiv(\PHP_INT_MAX,2)) {@FALLBACK@}
@P@Rows = array();
@P@Position = 0;
foreach ($@VALUES@ as @P@Key => @P@Value) {
if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement($@VALUES@, @P@Key) !== null) {@FALLBACK@}
@P@Rows[] = array(@P@Value, @P@Position);@P@Position++;
}
@P@Queries = array();@P@Ordinal = 0;
foreach ($@QUERIES@ as @P@Key => @P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query) !== 4 || !\array_key_exists(0, @P@Query) || !\array_key_exists(1, @P@Query) || !\array_key_exists(2, @P@Query) || !\array_key_exists(3, @P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || !\is_int(@P@Query[2]) || !\is_int(@P@Query[3]) || @P@Query[0] < 0 || @P@Query[1] < 0 || \ReflectionReference::fromArrayElement($@QUERIES@, @P@Key) !== null || \ReflectionReference::fromArrayElement(@P@Query, 0) !== null || \ReflectionReference::fromArrayElement(@P@Query, 1) !== null || \ReflectionReference::fromArrayElement(@P@Query, 2) !== null || \ReflectionReference::fromArrayElement(@P@Query,3) !== null) {@FALLBACK@}
@P@Start = @P@Query[0];if (@P@Start > @P@Count) {@P@Start = @P@Count;}
@P@Length = @P@Query[1];if (@P@Length > @P@Count - @P@Start) {@P@Length = @P@Count - @P@Start;}
if (@P@Length > 0 && @P@Query[2] <= @P@Query[3]) {
@P@Queries[] = array(@P@Query[2], 0, @P@Start, @P@Start + @P@Length, @P@Ordinal, -1);
@P@Queries[] = array(@P@Query[3], 1, @P@Start, @P@Start + @P@Length, @P@Ordinal, 1);
}
@P@Ordinal++;
}
@P@Compare = static function (array @P@A, array @P@B) {return @P@A[0] <=> @P@B[0];};
\usort(@P@Rows, @P@Compare);
@P@Compare = static function(array @P@A,array @P@B){return (@P@A[0] <=> @P@B[0]) ?: (@P@A[1] <=> @P@B[1]);};
\usort(@P@Queries,@P@Compare);
@P@Tree = \array_fill(0, @P@Count + 1, 0);
@P@Result = \array_fill(0, @P@QueryCount, 0);
@P@Prefix = static function (array @P@Items, int @P@Index) {
@P@Sum = 0;
while (@P@Index > 0) {@P@Sum += @P@Items[@P@Index];@P@Index -= @P@Index & (-@P@Index);}
return @P@Sum;
};
@P@At = 0;
foreach (@P@Queries as @P@Query) {
while (@P@At < @P@Count && (@P@Rows[@P@At][0] < @P@Query[0] || (@P@Query[1] === 1 && @P@Rows[@P@At][0] === @P@Query[0]))) {
@P@Index = @P@Rows[@P@At][1] + 1;
while (@P@Index <= @P@Count) {@P@Tree[@P@Index]++;@P@Step = @P@Index & (-@P@Index);if (@P@Step > @P@Count - @P@Index) {break;}@P@Index += @P@Step;}
@P@At++;
}
@P@Result[@P@Query[4]] += @P@Query[5] * (@P@Prefix(@P@Tree, @P@Query[3]) - @P@Prefix(@P@Tree, @P@Query[2]));
}
return @P@Result;
}`
	text := strings.NewReplacer("@P@", p, "@VALUES@", values, "@QUERIES@", queries, "@FALLBACK@", fallback).Replace(template)
	return []diagnostic.Fix{{Title: "Count bounded slices with offline threshold events", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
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
		prefix := "__custosBoundedCount"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range suffixes {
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

var suffixes = [...]string{"Count", "QueryCount", "Rows", "Position", "Key", "Value", "Queries", "Ordinal", "Query", "Start", "Length", "Compare", "A", "B", "Tree", "Result", "Prefix", "Items", "Index", "Sum", "At", "Step"}
