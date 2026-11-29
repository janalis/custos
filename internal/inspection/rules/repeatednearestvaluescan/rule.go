// Package repeatednearestvaluescan implements the native RepeatedNearestValueScan inspection.
package repeatednearestvaluescan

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

const message = "Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the nearest-value scan inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedNearestValueScan" }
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

func assign(s syntax.Stmt) *syntax.Assign {
	statement, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := statement.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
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

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for _, p := range params {
		if p.Var == nil || p.ByRef || p.Default != nil || p.Variadic {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return
	}
	out := variable(init.Var)
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	loop, ok := outer.Body.(*syntax.Block)
	if !ok || len(loop.Stmts) != 4 {
		return
	}
	bestInit, distanceInit := assign(loop.Stmts[0]), assign(loop.Stmts[1])
	if bestInit == nil || distanceInit == nil {
		return
	}
	null, ok := bestInit.Value.(*syntax.ConstFetch)
	if !ok || null.Name == nil || !strings.EqualFold(null.Name.Value, "null") {
		return
	}
	if !semanticquery.ReadsGlobalConstant(ctx, distanceInit.Value, "PHP_INT_MAX") {
		return
	}
	best, distance := variable(bestInit.Var), variable(distanceInit.Var)
	inner, ok := loop.Stmts[2].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != values {
		return
	}
	value := variable(inner.Value)
	innerBody, ok := inner.Body.(*syntax.Block)
	if !ok || (len(innerBody.Stmts) != 1 && len(innerBody.Stmts) != 2) {
		return
	}
	candidate := ""
	direction := 0
	if len(innerBody.Stmts) == 2 {
		trial := assign(innerBody.Stmts[0])
		if trial == nil || absoluteDifference(ctx, trial.Value, value, query) == 0 {
			return
		}
		candidate = variable(trial.Var)
		if candidate == "" {
			return
		}
	}
	test, ok := innerBody.Stmts[len(innerBody.Stmts)-1].(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || variable(condition.Right) != distance {
		return
	}
	if candidate != "" {
		if variable(condition.Left) != candidate {
			return
		}
	} else {
		direction = absoluteDifference(ctx, condition.Left, value, query)
		if direction == 0 {
			return
		}
	}
	update, ok := test.Body.(*syntax.Block)
	if !ok || len(update.Stmts) != 2 {
		return
	}
	updateDistance, updateBest := assign(update.Stmts[0]), assign(update.Stmts[1])
	if updateDistance == nil || updateBest == nil || variable(updateDistance.Var) != distance || variable(updateBest.Var) != best || variable(updateBest.Value) != value {
		return
	}
	if candidate != "" {
		if variable(updateDistance.Value) != candidate {
			return
		}
	} else if absoluteDifference(ctx, updateDistance.Value, value, query) != direction {
		return
	}
	appendValue := assign(loop.Stmts[3])
	if appendValue == nil || variable(appendValue.Value) != best {
		return
	}
	destination, ok := appendValue.Var.(*syntax.ArrayDimFetch)
	if !ok || destination.Curly || destination.Dim != nil || variable(destination.Var) != out {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	roles := map[string]bool{}
	names := []string{values, queries, out, query, best, distance, value}
	if candidate != "" {
		names = append(names, candidate)
	}
	for _, name := range names {
		if name == "" || name == "this" || syntax.Superglobal(name) || roles[name] {
			return
		}
		roles[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil || roles[use.Var.Name] {
				return
			}
		}
	}
	ctx.ReportNode(outer, message, fix(ctx, n, body, values, queries)...)
}

func absoluteDifference(ctx *analysis.Context, e syntax.Expr, value, query string) int {
	call, _ := semanticquery.GlobalCall(ctx, e, "abs")
	if call == nil {
		return 0
	}
	args := astquery.WrittenArguments(call.Args)
	if len(args) != 1 || args[0].Name != nil || args[0].ByRef || args[0].Unpack {
		return 0
	}
	difference, ok := args[0].Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus {
		return 0
	}
	if variable(difference.Left) == value && variable(difference.Right) == query {
		return 1
	}
	if variable(difference.Left) == query && variable(difference.Right) == value {
		return 2
	}
	return 0
}

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, values, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || observableFile(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	clear := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		clear = append(clear, p+suffix)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(clear, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count = \count($@VALUES@);
if (@P@Count < 2 || \count($@QUERIES@) < @P@Count) {@FALLBACK@}
@P@Bound = \intdiv(\PHP_INT_MAX, 4);
@P@Rows = array();
@P@Ordinal = 0;
foreach ($@VALUES@ as @P@Key => @P@Value) {
if (!\is_int(@P@Value) || @P@Value < -@P@Bound || @P@Value > @P@Bound || \ReflectionReference::fromArrayElement($@VALUES@, @P@Key) !== null) {@FALLBACK@}
@P@Rows[] = array(@P@Value, @P@Ordinal);
@P@Ordinal++;
}
foreach ($@QUERIES@ as @P@Key => @P@Query) {
if (!\is_int(@P@Query) || @P@Query < -@P@Bound || @P@Query > @P@Bound || \ReflectionReference::fromArrayElement($@QUERIES@, @P@Key) !== null) {@FALLBACK@}
}
\usort(@P@Rows, static function (array @P@A, array @P@B) {return (@P@A[0] <=> @P@B[0]) ?: (@P@A[1] <=> @P@B[1]);});
@P@Sorted = array();
@P@Size = 0;
foreach (@P@Rows as @P@Row) {if (@P@Size === 0 || @P@Row[0] !== @P@Sorted[@P@Size - 1][0]) {@P@Sorted[] = @P@Row;@P@Size++;}}
unset(@P@Rows);
@P@Result = array();
foreach ($@QUERIES@ as @P@Query) {
@P@Low = 0;@P@High = @P@Size;
while (@P@Low < @P@High) {@P@Mid = @P@Low + \intdiv(@P@High - @P@Low, 2);if (@P@Sorted[@P@Mid][0] < @P@Query) {@P@Low = @P@Mid + 1;} else {@P@High = @P@Mid;}}
if (@P@Low === 0) {@P@Best = @P@Sorted[0];} elseif (@P@Low === @P@Size) {@P@Best = @P@Sorted[@P@Size - 1];} else {
@P@Left = @P@Sorted[@P@Low - 1];@P@Right = @P@Sorted[@P@Low];
@P@LeftDistance = @P@Query - @P@Left[0];@P@RightDistance = @P@Right[0] - @P@Query;
if (@P@LeftDistance < @P@RightDistance || (@P@LeftDistance === @P@RightDistance && @P@Left[1] < @P@Right[1])) {@P@Best = @P@Left;} else {@P@Best = @P@Right;}
}
@P@Result[] = @P@Best[0];
}
return @P@Result;
}`
	text := strings.NewReplacer("@P@", p, "@VALUES@", values, "@QUERIES@", queries, "@FALLBACK@", fallback).Replace(template)
	return []diagnostic.Fix{{Title: "Search nearest values in sorted candidates", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}

type fileMemo struct{}

func observableFile(file *syntax.File) bool {
	return file.Memo(fileMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
			if declare, ok := n.(*syntax.Declare); ok {
				for _, item := range declare.Items {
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

var suffixes = [...]string{"Count", "Bound", "Rows", "Ordinal", "Key", "Value", "Query", "A", "B", "Sorted", "Size", "Row", "Result", "Low", "High", "Mid", "Best", "Left", "Right", "LeftDistance", "RightDistance"}

func freshPrefix(scope syntax.Node) string {
	names := map[string]bool{}
	syntax.Inspect(scope, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for i := 0; ; i++ {
		stem := "__custosNearest"
		if i > 0 {
			stem += fmt.Sprint(i)
		}
		occupied := false
		for _, suffix := range suffixes {
			if names[stem+suffix] {
				occupied = true
				break
			}
		}
		if !occupied {
			return stem
		}
	}
}
