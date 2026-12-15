// Package repeatedprefixsum implements the native RepeatedPrefixSum inspection.
package repeatedprefixsum

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Maintain a running prefix total: O(n²) repeated slicing and summing can become O(n) time with O(1) auxiliary space."

type rule struct{}

// New constructs the prefix-sum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedPrefixSum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}

func literal(e syntax.Expr, raw string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	if superglobal(input) {
		return
	}
	init := astquery.PlainAssignStmt(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == input || superglobal(out) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start, ok := loop.Init[0].(*syntax.Assign)
	if !ok || start.ByRef || start.Op.Kind != syntax.TEqual || !literal(start.Value, "1") {
		return
	}
	counter := astquery.BareVariableName(start.Var)
	if counter == "" || counter == input || counter == out || superglobal(counter) {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || astquery.BareVariableName(condition.Left) != counter {
		return
	}
	count := semanticquery.GlobalCallArgs(ctx, condition.Right, "count", 1)
	if len(count) != 1 || astquery.BareVariableName(count[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || astquery.BareVariableName(step.Var) != counter {
		return
	}
	appendExpr := astquery.PlainAssignStmt(astquery.SoleStatement(loop.Body))
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	sum := semanticquery.GlobalCallArgs(ctx, appendExpr.Value, "array_sum", 1)
	if len(sum) != 1 {
		return
	}
	slice := semanticquery.GlobalCallArgs(ctx, sum[0], "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != input || !literal(slice[1], "0") || astquery.BareVariableName(slice[2]) != counter {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message, fix(ctx, fn, input)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input string) []diagnostic.Fix {
	if astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil
	}
	for _, tok := range ctx.File.Tokens {
		if tok.Kind == syntax.TDeclare {
			return nil
		}
	}
	prefix := "__custos"
	for strings.Contains(string(ctx.File.Src[fn.Span().Start:fn.Span().End]), "$"+prefix) {
		prefix += "_"
	}
	total, result, value := "$"+prefix+"Total", "$"+prefix+"Result", "$"+prefix+"Value"
	stmts := fn.Body.Stmts
	span := syntax.Span{Start: stmts[0].Span().Start, End: stmts[2].Span().End}
	ind := astquery.LineIndent(ctx.File.Src, span.Start)
	unit := astquery.StepIndent(ctx.File, stmts[0], ind)
	empty := "[]"
	if ctx.PHP.Below(phpversion.PHP54) {
		empty = "array()"
	}
	in := ind + unit
	replacement := total + " = 0;\n" +
		ind + result + " = " + empty + ";\n" +
		ind + "foreach ($" + input + " as " + value + ") {\n" +
		in + "if (!\\is_int(" + value + ") || " + value + " < 0 || " + value + " > \\PHP_INT_MAX - " + total + ") {\n" +
		in + unit + astquery.Reindent(ctx.File, span, in+unit) + "\n" +
		in + "}\n" +
		in + total + " += " + value + ";\n" +
		in + result + "[] = " + total + ";\n" +
		ind + "}\n\n" +
		ind + "return " + result + ";"
	return []diagnostic.Fix{{Title: "Maintain a checked running prefix total", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: span, NewText: replacement}}
	}}}
}

func superglobal(name string) bool {
	switch name {
	case "GLOBALS", "_SERVER", "_GET", "_POST", "_FILES", "_COOKIE", "_SESSION", "_REQUEST", "_ENV":
		return true
	}
	return false
}
