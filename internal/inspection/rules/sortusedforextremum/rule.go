// Package sortusedforextremum implements the native SortUsedForExtremum inspection.
package sortusedforextremum

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Find the extremum directly: sorting only to read its first value can become O(n) time with O(1) auxiliary space."

type rule struct{}

// New constructs the extremum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForExtremum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 2 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || syntax.Superglobal(p.Var.Name) {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	st, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := st.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return
	}
	a, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || a.Name != nil || a.Unpack || a.ByRef || variable(a.Value) != p.Var.Name {
		return
	}
	ret, ok := fn.Body.Stmts[1].(*syntax.Return)
	if !ok {
		return
	}
	dim, ok := ret.Expr.(*syntax.ArrayDimFetch)
	if !ok || variable(dim.Var) != p.Var.Name {
		return
	}
	zero, ok := dim.Dim.(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return
	}
	operation := "min"
	if c, _ := semanticquery.GlobalCall(ctx, call, "rsort"); c != nil {
		operation = "max"
	}
	ctx.ReportNode(call, message, fix(ctx, fn, operation)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, operation string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil
	}
	for _, tok := range ctx.File.Tokens {
		if tok.Kind == syntax.TDeclare {
			return nil
		}
	}
	stmts := fn.Body.Stmts
	span := syntax.Span{Start: stmts[0].Span().Start, End: stmts[1].Span().End}
	ind := astquery.LineIndent(ctx.File.Src, span.Start)
	unit := astquery.StepIndent(ctx.File, stmts[0], ind)
	input := "$" + fn.Params[0].Var.Name
	replacement := "if (" + input + " === [] || \\array_filter(" + input + ", static fn ($v) => !\\is_int($v))) {\n" +
		ind + unit + astquery.Reindent(ctx.File, span, ind+unit) + "\n" +
		ind + "}\n\n" +
		ind + "return \\" + operation + "(" + input + ");"
	return []diagnostic.Fix{{Title: "Find the integer extremum without sorting", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: span, NewText: replacement}}
	}}}
}
