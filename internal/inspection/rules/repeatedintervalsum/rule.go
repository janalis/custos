// Package repeatedintervalsum implements the native RepeatedIntervalSum inspection.
package repeatedintervalsum

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Sort once for interval sums: repeated scans can become expected O((n+q)*log(n)) time."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedIntervalSum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
			return
		}
	}
	values, queries := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	if query == "" {
		return
	}
	body, ok := outer.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 3 {
		return
	}
	initSum := assignment(body.Stmts[0])
	if initSum == nil || !integer(initSum.Value, "0") {
		return
	}
	sum := variable(initSum.Var)
	if sum == "" {
		return
	}
	inner, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != values {
		return
	}
	value := variable(inner.Value)
	if value == "" {
		return
	}
	names := []string{values, queries, output, query, sum, value}
	for position, name := range names {
		if syntax.Superglobal(name) {
			return
		}
		for _, earlier := range names[:position] {
			if earlier == name {
				return
			}
		}
	}
	test, ok := single(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TBooleanAnd {
		return
	}
	lower, ok := condition.Left.(*syntax.Binary)
	if !ok || lower.Op.Kind != syntax.TIsGreaterOrEqual || variable(lower.Left) != value || !field(lower.Right, query, "0") {
		return
	}
	upper, ok := condition.Right.(*syntax.Binary)
	if !ok || upper.Op.Kind != syntax.TIsSmallerOrEqual || variable(upper.Left) != value || !field(upper.Right, query, "1") {
		return
	}
	statement, ok := single(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	add, ok := statement.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || variable(add.Var) != sum || variable(add.Value) != value {
		return
	}
	append := assignment(body.Stmts[2])
	if append == nil || variable(append.Value) != sum {
		return
	}
	target, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || target.Dim != nil || variable(target.Var) != output {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || ticks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(ctx, fn, values, queries)}
	}
	ctx.ReportNode(outer, message, fixes...)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func single(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func assignment(s syntax.Stmt) *syntax.Assign {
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

type ticksKey struct{}

func ticks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func integer(e syntax.Expr, value string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == value
}

func field(e syntax.Expr, query, key string) bool {
	f, ok := e.(*syntax.ArrayDimFetch)
	return ok && !f.Curly && variable(f.Var) == query && integer(f.Dim, key)
}

func optimize(ctx *analysis.Context, fn *syntax.Function, values, queries string) diagnostic.Fix {
	const base = "__custosIntervalSum"
	suffixes := []string{"Key", "Value", "Length", "Total", "Sorted", "Prefix", "Running", "Query", "Low", "High", "Left", "Right", "Mid", "Lower", "Upper", "Result"}
	used := map[string]bool{}
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			used[v.Name] = true
		}
		return true
	})
	prefix := base
	for candidate := 1; ; candidate++ {
		free := true
		for _, suffix := range suffixes {
			if used[prefix+suffix] {
				free = false
				break
			}
		}
		if free {
			break
		}
		prefix = fmt.Sprintf("%s%d", base, candidate)
	}
	p := "$" + prefix
	body := text(ctx, fn.Body)
	cleanup := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		cleanup = append(cleanup, p+suffix)
	}
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + body[1:len(body)-1]
	template := `{
@PREFIX@Length = \count(@VALUES@);
if (@PREFIX@Length < 2 || \count(@QUERIES@) < @PREFIX@Length) {@FALLBACK@}
@PREFIX@Total = 0;
foreach (@VALUES@ as @PREFIX@Key => @PREFIX@Value) {
if (!\is_int(@PREFIX@Value) || @PREFIX@Value < 0 || \ReflectionReference::fromArrayElement(@VALUES@, @PREFIX@Key) !== null || @PREFIX@Value > \PHP_INT_MAX - @PREFIX@Total) {@FALLBACK@}
@PREFIX@Total += @PREFIX@Value;
}
unset(@PREFIX@Key, @PREFIX@Value);
foreach (@QUERIES@ as @PREFIX@Key => @PREFIX@Query) {
if (\ReflectionReference::fromArrayElement(@QUERIES@, @PREFIX@Key) !== null || !\is_array(@PREFIX@Query) || \count(@PREFIX@Query) !== 2 || !\array_key_exists(0, @PREFIX@Query) || !\array_key_exists(1, @PREFIX@Query) || !\is_int(@PREFIX@Query[0]) || !\is_int(@PREFIX@Query[1]) || \ReflectionReference::fromArrayElement(@PREFIX@Query, 0) !== null || \ReflectionReference::fromArrayElement(@PREFIX@Query, 1) !== null) {@FALLBACK@}
}
unset(@PREFIX@Key, @PREFIX@Query);
@PREFIX@Sorted = \array_values(@VALUES@);
\sort(@PREFIX@Sorted, \SORT_REGULAR);
@PREFIX@Prefix = array(0);
@PREFIX@Running = 0;
foreach (@PREFIX@Sorted as @PREFIX@Value) {@PREFIX@Running += @PREFIX@Value; @PREFIX@Prefix[] = @PREFIX@Running;}
@PREFIX@Result = array();
foreach (@QUERIES@ as @PREFIX@Query) {
@PREFIX@Low = @PREFIX@Query[0];
@PREFIX@High = @PREFIX@Query[1];
if (@PREFIX@Low > @PREFIX@High) {@PREFIX@Result[] = 0; continue;}
@PREFIX@Left = 0;
@PREFIX@Right = @PREFIX@Length;
while (@PREFIX@Left < @PREFIX@Right) {
@PREFIX@Mid = @PREFIX@Left + \intdiv(@PREFIX@Right - @PREFIX@Left, 2);
if (@PREFIX@Sorted[@PREFIX@Mid] < @PREFIX@Low) {@PREFIX@Left = @PREFIX@Mid + 1;} else {@PREFIX@Right = @PREFIX@Mid;}
}
@PREFIX@Lower = @PREFIX@Left;
@PREFIX@Left = 0;
@PREFIX@Right = @PREFIX@Length;
while (@PREFIX@Left < @PREFIX@Right) {
@PREFIX@Mid = @PREFIX@Left + \intdiv(@PREFIX@Right - @PREFIX@Left, 2);
if (@PREFIX@Sorted[@PREFIX@Mid] <= @PREFIX@High) {@PREFIX@Left = @PREFIX@Mid + 1;} else {@PREFIX@Right = @PREFIX@Mid;}
}
@PREFIX@Upper = @PREFIX@Left;
@PREFIX@Result[] = @PREFIX@Prefix[@PREFIX@Upper] - @PREFIX@Prefix[@PREFIX@Lower];
}
return @PREFIX@Result;
}`
	replacement := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@PREFIX@", p, "@FALLBACK@", fallback).Replace(template)
	return diagnostic.Fix{Title: "Index integer interval sums (eager validation, sorting and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
