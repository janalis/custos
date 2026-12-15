// Package repeatedstringslicedrain implements the native RepeatedStringSliceDrain inspection.
package repeatedstringslicedrain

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

const message = "Split the string into bytes once: O(n²) repeated suffix copying can become O(n) time."

type rule struct{}

// New constructs the byte-draining inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedStringSliceDrain" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.PHP.Below(phpversion.PHP80) {
		return
	}
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "string") {
		return
	}
	input := p.Var.Name
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == input || syntax.Superglobal(out) || out == "this" || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.While)
	if !ok {
		return
	}
	condition, ok := loop.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsNotIdentical {
		return
	}
	if subject, ok := astquery.ComparedTo(condition, emptyString); !ok || astquery.BareVariableName(subject) != input {
		return
	}
	body, ok := loop.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 2 {
		return
	}
	appendExpr := astquery.PlainAssignStmt(body.Stmts[0])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	first, ok := appendExpr.Value.(*syntax.ArrayDimFetch)
	if !ok || first.Curly || astquery.BareVariableName(first.Var) != input || !integer(first.Dim, "0") {
		return
	}
	drain := astquery.PlainAssignStmt(body.Stmts[1])
	if drain == nil || astquery.BareVariableName(drain.Var) != input {
		return
	}
	call, ok := drain.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "substr")
	if call == nil || call.Args == nil || len(call.Args.Args) != 2 {
		return
	}
	args := make([]syntax.Expr, 0, 2)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return
		}
		args = append(args, a.Value)
	}
	if astquery.BareVariableName(args[0]) != input || !integer(args[1], "1") {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	var fixes []diagnostic.Fix
	if !astquery.HasComment(ctx.File, fn.Body.Span()) && !astquery.DeclaresTicks(ctx.File) {
		replacement := fmt.Sprintf("return $%s === '' ? [] : \\str_split($%s);", input, input)
		span := syntax.Span{Start: fn.Body.Stmts[0].Span().Start, End: fn.Body.Stmts[2].Span().End}
		fixes = []diagnostic.Fix{{Title: "Split the string into bytes once", Edits: func() []diagnostic.TextEdit {
			return []diagnostic.TextEdit{{Span: span, NewText: replacement}}
		}}}
	}
	ctx.ReportNode(loop, message, fixes...)
}

// emptyString reports whether e is the literal empty string.
func emptyString(e syntax.Expr) bool {
	end, ok := e.(*syntax.Literal)
	return ok && end.LitKind == syntax.LitString && (end.Raw == "''" || end.Raw == "\"\"")
}
