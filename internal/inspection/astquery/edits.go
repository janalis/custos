package astquery

import (
	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
)

// ReplaceFix returns a fix titled "Replace with 'repl'" that replaces
// span with repl.
func ReplaceFix(span syntax.Span, repl string) diagnostic.Fix {
	return EditFix("Replace with '"+repl+"'", span, repl)
}

// EditFix returns a fix titled title that replaces span with text.
func EditFix(title string, span syntax.Span, text string) diagnostic.Fix {
	return LazyEditFix(title, span, func() string { return text })
}

// RiskyEditFix is EditFix for a fix that relies on documented behavioral
// assumptions: it is applied only on request.
func RiskyEditFix(title string, span syntax.Span, text string) diagnostic.Fix {
	fix := EditFix(title, span, text)
	fix.Risky = true
	return fix
}

// DeleteFix returns a fix titled title that deletes span.
func DeleteFix(title string, span syntax.Span) diagnostic.Fix {
	return EditFix(title, span, "")
}

// LazyEditFix returns a fix titled title that replaces span with what text
// returns, computed only when the fix is applied: for a text that is
// costly or may not be computable for every finding.
func LazyEditFix(title string, span syntax.Span, text func() string) diagnostic.Fix {
	return diagnostic.Fix{Title: title, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: span, NewText: text()}} }}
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
