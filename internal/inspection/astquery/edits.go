package astquery

import (
	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
)

func ReplaceFix(span syntax.Span, repl string) diagnostic.Fix {
	return EditFix("Replace with '"+repl+"'", span, repl)
}

// EditFix returns a fix titled title that replaces span with text.
func EditFix(title string, span syntax.Span, text string) diagnostic.Fix {
	return diagnostic.Fix{Title: title, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: span, NewText: text}} }}
}

// MethodRemovalEdits deletes a method with its doc comment and trailing
// whitespace (F1 of SenselessMethodDuplication and SenselessProxyMethod).
func MethodRemovalEdits(f *syntax.File, m syntax.Node) []diagnostic.TextEdit {
	var out []diagnostic.TextEdit
	for _, s := range MemberRemovalSpans(f, m) {
		out = append(out, diagnostic.TextEdit{Span: s})
	}
	return out
}
