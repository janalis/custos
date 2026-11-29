// Package repeatedintervalcontainmentcount implements the native RepeatedIntervalContainmentCount inspection.
package repeatedintervalcontainmentcount

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Sweep sorted endpoints for containment counts: O(n*q) scans can become O((n+q) log(n+q)) time with O(n+q) auxiliary space."

type rule struct{}

// New constructs the inclusive containment-count inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedIntervalContainmentCount" }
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
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != values {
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
	both, ok := test.Cond.(*syntax.Binary)
	if !ok || both.Op.Kind != syntax.TBooleanAnd {
		return
	}
	lower, ok := both.Left.(*syntax.Binary)
	if !ok || lower.Op.Kind != syntax.TIsGreaterOrEqual || !queryIndex(lower.Left, value, "0") || !queryIndex(lower.Right, query, "0") {
		return
	}
	upper, ok := both.Right.(*syntax.Binary)
	if !ok || upper.Op.Kind != syntax.TIsSmallerOrEqual || !queryIndex(upper.Left, value, "1") || !queryIndex(upper.Right, query, "1") {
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
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	names := tempSuffixes
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count = \count($@VALUES@);
@P@QueryCount = \count($@QUERIES@);
if (@P@Count < 2 || @P@QueryCount < @P@Count || @P@Count === \PHP_INT_MAX) {@FALLBACK@}
@P@Bits = 0;
@P@Bound = @P@QueryCount;
while (@P@Bound > 0) {@P@Bits++;@P@Bound = \intdiv(@P@Bound, 2);}
if (@P@Count < @P@Bits) {@FALLBACK@}
@P@Rows = array();
@P@Ends = array();
foreach ($@VALUES@ as @P@Key => @P@Row) {
if (!\is_array(@P@Row) || \count(@P@Row) !== 2 || !\array_key_exists(0, @P@Row) || !\array_key_exists(1, @P@Row) || !\is_int(@P@Row[0]) || !\is_int(@P@Row[1]) || @P@Row[0] > @P@Row[1] || \ReflectionReference::fromArrayElement($@VALUES@, @P@Key) !== null || \ReflectionReference::fromArrayElement(@P@Row, 0) !== null || \ReflectionReference::fromArrayElement(@P@Row, 1) !== null) {@FALLBACK@}
@P@Rows[] = array(@P@Row[0], @P@Row[1]);
@P@Ends[] = @P@Row[1];
}
@P@Queries = array();
@P@Ordinal = 0;
foreach ($@QUERIES@ as @P@QueryKey => @P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query) !== 2 || !\array_key_exists(0, @P@Query) || !\array_key_exists(1, @P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || @P@Query[0] > @P@Query[1] || \ReflectionReference::fromArrayElement($@QUERIES@, @P@QueryKey) !== null || \ReflectionReference::fromArrayElement(@P@Query, 0) !== null || \ReflectionReference::fromArrayElement(@P@Query, 1) !== null) {@FALLBACK@}
@P@Queries[] = array(@P@Query[0], @P@Query[1], @P@Ordinal);
@P@Ordinal++;
}
\sort(@P@Ends);
@P@Compressed = array();
@P@Ranks = 0;
foreach (@P@Ends as @P@End) {
if (@P@Ranks === 0 || @P@End !== @P@Compressed[@P@Ranks - 1]) {@P@Compressed[] = @P@End;@P@Ranks++;}
}
unset(@P@Ends);
@P@Compare = static function (array @P@A, array @P@B) {return @P@B[0] <=> @P@A[0];};
\usort(@P@Rows, @P@Compare);
\usort(@P@Queries, @P@Compare);
@P@Lower = static function (array @P@Items, int @P@Needle) {
@P@Left = 0;
@P@Right = \count(@P@Items);
while (@P@Left < @P@Right) {
@P@Middle = @P@Left + \intdiv(@P@Right - @P@Left, 2);
if (@P@Items[@P@Middle] < @P@Needle) {@P@Left = @P@Middle + 1;} else {@P@Right = @P@Middle;}
}
return @P@Left;
};
@P@Upper = static function (array @P@Items, int @P@Needle) {
@P@Left = 0;
@P@Right = \count(@P@Items);
while (@P@Left < @P@Right) {
@P@Middle = @P@Left + \intdiv(@P@Right - @P@Left, 2);
if (@P@Items[@P@Middle] <= @P@Needle) {@P@Left = @P@Middle + 1;} else {@P@Right = @P@Middle;}
}
return @P@Left;
};
@P@Tree = \array_fill(0, @P@Ranks + 1, 0);
@P@Result = \array_fill(0, @P@QueryCount, 0);
@P@At = 0;
foreach (@P@Queries as @P@Query) {
while (@P@At < @P@Count && @P@Rows[@P@At][0] >= @P@Query[0]) {
@P@Index = @P@Lower(@P@Compressed, @P@Rows[@P@At][1]) + 1;
while (@P@Index <= @P@Ranks) {
@P@Tree[@P@Index]++;
@P@Step = @P@Index & (-@P@Index);
if (@P@Step > @P@Ranks - @P@Index) {break;}
@P@Index += @P@Step;
}
@P@At++;
}
@P@Sum = 0;
@P@Index = @P@Upper(@P@Compressed, @P@Query[1]);
while (@P@Index > 0) {@P@Sum += @P@Tree[@P@Index];@P@Index -= @P@Index & (-@P@Index);}
@P@Result[@P@Query[2]] = @P@Sum;
}
return @P@Result;
}`
	replacement := strings.NewReplacer("@P@", p, "@VALUES@", values, "@QUERIES@", queries, "@FALLBACK@", fallback).Replace(template)
	return []diagnostic.Fix{{Title: "Count containment queries with an endpoint sweep", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: replacement}} }}}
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
		prefix := "__custosContainment"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range tempSuffixes {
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

var tempSuffixes = [...]string{"Count", "QueryCount", "Bits", "Bound", "Key", "Row", "Rows", "Ends", "Compressed", "Ranks", "Compare", "Queries", "QueryKey", "Query", "Ordinal", "Lower", "Upper", "Tree", "At", "Index", "Step", "Sum", "Result", "End", "Items", "Needle", "Left", "Right", "Middle", "A", "B"}
