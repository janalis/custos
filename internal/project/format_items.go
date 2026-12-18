package project

import (
	"slices"
	"sort"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/format"
	"github.com/janalis/custos/internal/php/syntax"
)

// FormatItem is one change of a formatting result as reports list it: at
// info severity, fixable unless formatting only reports it.
type FormatItem struct {
	diagnostic.Item
	Span   syntax.Span
	Report bool // formatting cannot make the change (format.Change.Report)
}

// FormatItems lists the changes of res, made on the source src of the file
// named path, in source order.
func FormatItems(path string, src []byte, res format.Result) []FormatItem {
	changes := slices.Clone(res.Changes)
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].Start < changes[j].Start })
	li := syntax.NewLineIndex(src)
	out := make([]FormatItem, len(changes))
	for i, c := range changes {
		l1, c1 := li.RuneColumn(c.Start)
		l2, c2 := li.RuneColumn(c.End)
		out[i] = FormatItem{
			Item: diagnostic.Item{
				Path: path, Line: l1 + 1, Column: c1 + 1, EndLine: l2 + 1, EndColumn: c2 + 1,
				Rule: "format." + c.Rule, Severity: string(diagnostic.SeverityInfo), Message: c.Message(), Fixable: !c.Report,
			},
			Span:   syntax.Span{Start: c.Start, End: c.End},
			Report: c.Report,
		}
	}
	return out
}

// FormatSkippedItem reports the file named path, which formatting left
// alone for the reason why.
func FormatSkippedItem(path, why string) diagnostic.Item {
	return diagnostic.Item{Path: path, Line: 1, Column: 1, EndLine: 1, EndColumn: 1, Rule: "format.skipped", Severity: string(diagnostic.SeverityError), Message: "Not formatted: " + why}
}
