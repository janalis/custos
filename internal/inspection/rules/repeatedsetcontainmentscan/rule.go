// Package repeatedsetcontainmentscan implements the native RepeatedSetContainmentScan inspection.
package repeatedsetcontainmentscan

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index strict membership once: repeated scans can become expected O(n+m) set containment checks."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedSetContainmentScan" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 2 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
			return
		}
	}
	input, haystack := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if input == haystack || syntax.Superglobal(input) || syntax.Superglobal(haystack) {
		return
	}
	loop, ok := fn.Body.Stmts[0].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || astquery.BareVariableName(loop.Expr) != input {
		return
	}
	item := astquery.BareVariableName(loop.Value)
	if item == "" || item == input || item == haystack || syntax.Superglobal(item) {
		return
	}
	test, ok := astquery.SoleStatement(loop.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	not, ok := test.Cond.(*syntax.Unary)
	if !ok || not.Op.Kind != syntax.TExclaim {
		return
	}
	call, ok := not.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	native, _ := semanticquery.GlobalCall(ctx, call, "in_array")
	if native == nil || call.Args == nil || len(call.Args.Args) != 3 {
		return
	}
	var args [3]syntax.Expr
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || arg.Value == nil {
			return
		}
		args[index] = arg.Value
	}
	if astquery.BareVariableName(args[0]) != item || astquery.BareVariableName(args[1]) != haystack || !truth(ctx, args[2], "true") {
		return
	}
	miss, ok := astquery.SoleStatement(test.Body).(*syntax.Return)
	if !ok || !truth(ctx, miss.Expr, "false") {
		return
	}
	ret, ok := fn.Body.Stmts[1].(*syntax.Return)
	if !ok || !truth(ctx, ret.Expr, "true") {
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

func truth(ctx *analysis.Context, e syntax.Expr, value string) bool {
	v, ok := e.(*syntax.ConstFetch)
	return ok && strings.EqualFold(text(ctx, v), value)
}
