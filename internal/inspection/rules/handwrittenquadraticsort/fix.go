package handwrittenquadraticsort

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func optimize(ctx *analysis.Context, fn *syntax.Function, array string, descending bool) diagnostic.Fix {
	prefix := "__custosBubble"
	for strings.Contains(text(ctx, fn), "$"+prefix) {
		prefix += "_"
	}
	p := "$" + prefix
	body := text(ctx, fn.Body)
	fallback := "unset(" + p + "Expected," + p + "Key," + p + "Value);" + body[1:len(body)-1]
	builtin := "sort"
	if descending {
		builtin = "rsort"
	}
	replacement := fmt.Sprintf("{\n%sExpected = 0;\nforeach ($%s as %sKey => %sValue) {\nif (%sKey !== %sExpected || !\\is_int(%sValue) || \\ReflectionReference::fromArrayElement($%s, %sKey) !== null) {%s}\n++%sExpected;\n}\nunset(%sKey, %sValue, %sExpected);\n\\%s($%s, \\SORT_REGULAR);\nreturn $%s;\n}", p, array, p, p, p, p, p, array, p, fallback, p, p, p, p, builtin, array, array)
	return diagnostic.Fix{Title: "Use a native integer-list sort (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
