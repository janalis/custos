// Package sortusedforextremum implements the native SortUsedForExtremum inspection.
package sortusedforextremum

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
	src := string(ctx.File.Src[fn.Span().Start:fn.Span().End])
	prefix := "__custosExtremum"
	for strings.Contains(src, "$"+prefix) {
		prefix += "_"
	}
	prefix = "$" + prefix
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	old := body[1 : len(body)-1]
	fallback := "unset(" + prefix + "Key," + prefix + "Value);" + old
	input := "$" + fn.Params[0].Var.Name
	replacement := fmt.Sprintf("{\nif (%s === array()) {%s}\nforeach (%s as %sKey => %sValue) {\nif (!\\is_int(%sValue) || \\ReflectionReference::fromArrayElement(%s, %sKey) !== null) {%s}\n}\nreturn \\%s(%s);\n}", input, fallback, input, prefix, prefix, prefix, input, prefix, fallback, operation, input)
	return []diagnostic.Fix{{Title: "Find the integer extremum without sorting", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}
