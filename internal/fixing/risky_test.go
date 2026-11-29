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

type outputAnalyzer struct{ edits []diagnostic.TextEdit }

func (a outputAnalyzer) Analyze(f *syntax.File) []diagnostic.Finding {
	var out []diagnostic.Finding
	for i, e := range a.edits {
		if int(e.Span.End) > len(f.Src) || string(f.Src[e.Span.Start:e.Span.End]) != "1" {
			continue
		}
		edit := e
		out = append(out, diagnostic.Finding{Rule: "out", Span: edit.Span, Message: string(rune('a' + i)), Fixes: []diagnostic.Fix{{Title: "rewrite", Edits: func() []diagnostic.TextEdit {
			return []diagnostic.TextEdit{edit}
		}}}})
	}
	return out
}

func TestFixNeverChangesPrintedText(t *testing.T) {
	src := []byte("<?php $a = 1; $b = 1 ?>\nhtml<?php $c = 1;")
	// The first fix inserts after the close tag; the second stays in code.
	into := diagnostic.TextEdit{Span: syntax.Span{Start: 19, End: 20}, NewText: "1 ?>x<?php 1"}
	keep := diagnostic.TextEdit{Span: syntax.Span{Start: 11, End: 12}, NewText: "2"}
	res := FixSource(outputAnalyzer{[]diagnostic.TextEdit{keep, into}}, "a.php", src, Options{})
	if string(res.Source) != "<?php $a = 2; $b = 1 ?>\nhtml<?php $c = 1;" {
		t.Fatalf("%s", res.Source)
	}
	res = FixSource(outputAnalyzer{[]diagnostic.TextEdit{into}}, "a.php", src, Options{})
	if res.Applied != 0 {
		t.Fatalf("%s", res.Source)
	}
	parsed := syntax.ParseBest("a.php", []byte("<?php $a = 2;"), syntax.Options{})
	if !KeepsOutput("a.php", []byte("<?php $a = 1;"), parsed, syntax.Options{}) {
		t.Fatal("code-only change rejected")
	}
	lead := syntax.ParseBest("a.php", []byte("hello<?php $a = 2;"), syntax.Options{})
	if KeepsOutput("a.php", []byte("hi<?php $a = 1;"), lead, syntax.Options{}) {
		t.Fatal("leading text change accepted")
	}
	json := syntax.ParseBest("composer.json", []byte(`{"a": 2}`), syntax.Options{})
	if !KeepsOutput("composer.json", []byte(`{"a": 1}`), json, syntax.Options{}) {
		t.Fatal("non-PHP rewrite rejected")
	}
	changed := syntax.ParseBest("a.php", []byte("<?php 1 ?>x"), syntax.Options{})
	if KeepsOutput("a.php", []byte("<?php 1;"), changed, syntax.Options{}) {
		t.Fatal("printed text accepted")
	}
}
