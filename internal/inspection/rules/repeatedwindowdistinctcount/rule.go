// Package repeatedwindowdistinctcount implements the native RepeatedWindowDistinctCount inspection.
package repeatedwindowdistinctcount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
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
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := astquery.BareVariableName(init.Var)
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
	index := astquery.BareVariableName(start.Var)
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
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || astquery.BareVariableName(condition.Left) != index {
		return
	}
	bound, ok := condition.Right.(*syntax.Binary)
	if !ok || bound.Op.Kind != syntax.TMinus || astquery.BareVariableName(bound.Right) != width {
		return
	}
	length := semanticquery.GlobalCallArgs(ctx, bound.Left, "count", 1)
	if length == nil || astquery.BareVariableName(length[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != index {
		return
	}
	append := astquery.PlainAssignStmt(astquery.SoleStatement(loop.Body))
	if append == nil {
		return
	}
	target, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || target.Dim != nil || astquery.BareVariableName(target.Var) != output {
		return
	}
	total := semanticquery.GlobalCallArgs(ctx, append.Value, "count", 1)
	if total == nil {
		return
	}
	unique := semanticquery.GlobalCallArgs(ctx, total[0], "array_unique", 1)
	if unique == nil {
		return
	}
	slice := semanticquery.GlobalCallArgs(ctx, unique[0], "array_slice", 3)
	if slice == nil || astquery.BareVariableName(slice[0]) != input || astquery.BareVariableName(slice[1]) != index || astquery.BareVariableName(slice[2]) != width {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || astquery.DeclaresTicks(ctx.File) {
		return
	}
	ctx.ReportNode(loop, message)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}
