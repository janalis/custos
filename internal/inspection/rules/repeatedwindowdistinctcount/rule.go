// Package repeatedwindowdistinctcount implements the native RepeatedWindowDistinctCount inspection.
package repeatedwindowdistinctcount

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

const message = "Maintain rolling distinct counts: repeated slice deduplication can become expected O(n) time for integer windows."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedWindowDistinctCount" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil {
			return
		}
	}
	if !strings.EqualFold(text(ctx, fn.Params[0].Type), "array") || !strings.EqualFold(text(ctx, fn.Params[1].Type), "int") {
		return
	}
	input, width := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start, ok := loop.Init[0].(*syntax.Assign)
	if !ok || start.ByRef || start.Op.Kind != syntax.TEqual {
		return
	}
	index := variable(start.Var)
	zero, ok := start.Value.(*syntax.Literal)
	if index == "" || !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return
	}
	names := []string{input, width, output, index}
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
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || variable(condition.Left) != index {
		return
	}
	bound, ok := condition.Right.(*syntax.Binary)
	if !ok || bound.Op.Kind != syntax.TMinus || variable(bound.Right) != width {
		return
	}
	length := nativeArgs(ctx, bound.Left, "count", 1)
	if length == nil || variable(length[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return
	}
	append := assignment(single(loop.Body))
	if append == nil {
		return
	}
	target, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || target.Dim != nil || variable(target.Var) != output {
		return
	}
	total := nativeArgs(ctx, append.Value, "count", 1)
	if total == nil {
		return
	}
	unique := nativeArgs(ctx, total[0], "array_unique", 1)
	if unique == nil {
		return
	}
	slice := nativeArgs(ctx, unique[0], "array_slice", 3)
	if slice == nil || variable(slice[0]) != input || variable(slice[1]) != index || variable(slice[2]) != width {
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
		fixes = []diagnostic.Fix{optimize(ctx, fn, input, width)}
	}
	ctx.ReportNode(loop, message, fixes...)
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

func nativeArgs(ctx *analysis.Context, e syntax.Expr, name string, count int) []syntax.Expr {
	call, _ := semanticquery.GlobalCall(ctx, e, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != count {
		return nil
	}
	args := make([]syntax.Expr, count)
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || arg.Value == nil {
			return nil
		}
		args[index] = arg.Value
	}
	return args
}

func optimize(ctx *analysis.Context, fn *syntax.Function, input, width string) diagnostic.Fix {
	const base = "__custosWindowDistinct"
	suffixes := []string{"Key", "Value", "Length", "Values", "Frequencies", "Distinct", "Index", "Old", "Result"}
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
if (@WIDTH@ < 1) {@FALLBACK@}
@PREFIX@Length = \count(@INPUT@);
if (@WIDTH@ > @PREFIX@Length) {return array();}
foreach (@INPUT@ as @PREFIX@Key => @PREFIX@Value) {
if (!\is_int(@PREFIX@Value) || \ReflectionReference::fromArrayElement(@INPUT@, @PREFIX@Key) !== null) {@FALLBACK@}
}
unset(@PREFIX@Key, @PREFIX@Value);
@PREFIX@Values = \array_values(@INPUT@);
@PREFIX@Frequencies = array();
@PREFIX@Distinct = 0;
for (@PREFIX@Index = 0; @PREFIX@Index < @WIDTH@; ++@PREFIX@Index) {
@PREFIX@Value = @PREFIX@Values[@PREFIX@Index];
if (isset(@PREFIX@Frequencies[@PREFIX@Value])) {++@PREFIX@Frequencies[@PREFIX@Value];} else {@PREFIX@Frequencies[@PREFIX@Value] = 1; ++@PREFIX@Distinct;}
}
@PREFIX@Result = array(@PREFIX@Distinct);
for (@PREFIX@Index = @WIDTH@; @PREFIX@Index < @PREFIX@Length; ++@PREFIX@Index) {
@PREFIX@Old = @PREFIX@Values[@PREFIX@Index - @WIDTH@];
--@PREFIX@Frequencies[@PREFIX@Old];
if (@PREFIX@Frequencies[@PREFIX@Old] === 0) {unset(@PREFIX@Frequencies[@PREFIX@Old]); --@PREFIX@Distinct;}
@PREFIX@Value = @PREFIX@Values[@PREFIX@Index];
if (isset(@PREFIX@Frequencies[@PREFIX@Value])) {++@PREFIX@Frequencies[@PREFIX@Value];} else {@PREFIX@Frequencies[@PREFIX@Value] = 1; ++@PREFIX@Distinct;}
@PREFIX@Result[] = @PREFIX@Distinct;
}
return @PREFIX@Result;
}`
	replacement := strings.NewReplacer("@INPUT@", "$"+input, "@WIDTH@", "$"+width, "@PREFIX@", p, "@FALLBACK@", fallback).Replace(template)
	return diagnostic.Fix{Title: "Maintain rolling integer frequencies (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
