package diagnostic

import (
	"errors"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

// TestItemFindingsFollowItems: ItemFindings lists what Items lists, in
// the same order, so a baseline matched on either covers the same entries.
func TestItemFindingsFollowItems(t *testing.T) {
	src := []byte("<?php\n$a = 1;\n")
	for _, r := range []FileResult{
		{Path: "io.php", Err: errors.New("unreadable")},
		{Path: "clean.php", Src: src},
		{Path: "a.php", Src: src, Errors: []syntax.Error{{Msg: "bad", Span: syntax.Span{Start: 6, End: 8}}}, Findings: []Finding{{Rule: "R", Severity: SeverityInfo, Message: "m", Span: syntax.Span{Start: 9, End: 10}}}},
	} {
		items, findings := Items([]FileResult{r}), ItemFindings(r)
		if len(items) != len(findings) {
			t.Fatalf("%s: %d items, %d findings", r.Path, len(items), len(findings))
		}
		for i, it := range items {
			if f := findings[i]; it.Rule != f.Rule || it.Message != f.Message || it.Severity != string(f.Severity) {
				t.Errorf("%s #%d: item %+v, finding %+v", r.Path, i, it, f)
			}
		}
	}
}
