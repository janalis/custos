// Package repeatedfirstmatchscan implements the native RepeatedFirstMatchScan inspection.
package repeatedfirstmatchscan

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index first matching rows: repeated scans can become expected O(n+m) lookups."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedFirstMatchScan" }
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
	keys, rows := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != keys {
		return
	}
	key := astquery.BareVariableName(outer.Value)
	if key == "" {
		return
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || astquery.BareVariableName(inner.Expr) != rows {
		return
	}
	row := astquery.BareVariableName(inner.Value)
	if row == "" {
		return
	}
	names := []string{keys, rows, output, key, row}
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
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsIdentical {
		return
	}
	read, _, ok := astquery.Operands(condition, func(_, second syntax.Expr) bool { return astquery.BareVariableName(second) == key })
	if !ok {
		return
	}
	field, ok := read.(*syntax.ArrayDimFetch)
	if !ok || field.Curly || astquery.BareVariableName(field.Var) != row {
		return
	}
	group, ok := field.Dim.(*syntax.Literal)
	if !ok || group.LitKind != syntax.LitString || len(group.Raw) < 2 || (group.Raw[0] != '\'' && group.Raw[0] != '"') {
		return
	}
	body, ok := test.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 2 {
		return
	}
	assign := astquery.PlainAssignStmt(body.Stmts[0])
	if assign == nil || astquery.BareVariableName(assign.Value) != row {
		return
	}
	target, ok := assign.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || astquery.BareVariableName(target.Var) != output || astquery.BareVariableName(target.Dim) != key {
		return
	}
	stop, ok := body.Stmts[1].(*syntax.Break)
	if !ok || stop.Num != nil {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || astquery.DeclaresTicks(ctx.File) {
		return
	}
	ctx.ReportNode(outer, message)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}
