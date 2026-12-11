package handwrittenquadraticsort

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

func optimize(ctx *analysis.Context, fn *syntax.Function, array string, descending bool) diagnostic.Fix {
	prefix := "__custosBubble"
	for strings.Contains(text(ctx, fn), "$"+prefix) {
		prefix += "_"
	}
	p, a := "$"+prefix, "$"+array
	in := astquery.LineIndent(ctx.File.Src, fn.Body.Span().Start)
	step := astquery.StepIndent(ctx.File, fn.Body, in)
	i1, i2, i3 := in+step, in+step+step, in+step+step+step
	stmts := fn.Body.Stmts
	original := astquery.Reindent(ctx.File, syntax.Span{Start: stmts[0].Span().Start, End: stmts[len(stmts)-1].Span().End}, i3)
	builtin := "sort"
	if descending {
		builtin = "rsort"
	}
	replacement := "{\n" +
		i1 + p + "Expected = 0;\n" +
		i1 + "foreach (" + a + " as " + p + "Key => " + p + "Value) {\n" +
		i2 + "if (\n" +
		i3 + p + "Key !== " + p + "Expected\n" +
		i3 + "|| !\\is_int(" + p + "Value)\n" +
		i3 + "|| \\ReflectionReference::fromArrayElement(" + a + ", " + p + "Key) !== null\n" +
		i2 + ") {\n" +
		i3 + "unset(" + p + "Expected, " + p + "Key, " + p + "Value);\n" +
		i3 + original + "\n" +
		i2 + "}\n" +
		i2 + "++" + p + "Expected;\n" +
		i1 + "}\n" +
		i1 + "\\" + builtin + "(" + a + ", \\SORT_REGULAR);\n\n" +
		i1 + "return " + a + ";\n" +
		in + "}"
	return diagnostic.Fix{Title: "Use a native integer-list sort (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
