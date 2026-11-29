package fixing

import (
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/php/syntax"
)

type riskyAnalyzer struct{}

func (riskyAnalyzer) Analyze(f *syntax.File) []diagnostic.Finding {
	return []diagnostic.Finding{{Rule: "risky", Span: syntax.Span{}, Fixes: []diagnostic.Fix{{Title: "rewrite", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: syntax.Span{Start: 6, End: 7}, NewText: "2"}}
	}}}}}
}

func TestRiskyFixRequiresOptIn(t *testing.T) {
	src := []byte("<?php 1;")
	for _, allow := range []bool{false, true} {
		result := FixSource(riskyAnalyzer{}, "a.php", src, Options{AllowRisky: allow, SinglePass: true})
		want := "<?php 1;"
		if allow {
			want = "<?php 2;"
		}
		if string(result.Source) != want {
			t.Fatalf("allow=%v: %s", allow, result.Source)
		}
	}
}
