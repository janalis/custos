package syntax

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestQuotedEscapeVersions(t *testing.T) {
	for _, test := range []struct {
		raw     string
		version phpversion.Version
		want    string
	}{
		{`"name\e"`, phpversion.PHP53, `name\e`},
		{`"name\e"`, phpversion.PHP54, "name\x1b"},
		{`"name\u{41}"`, phpversion.PHP56, `name\u{41}`},
		{`"name\u{41}"`, phpversion.PHP70, "nameA"},
		{`"name\u{41}"`, 0, "nameA"},
		{`'name\u{41}\e'`, phpversion.PHP85, `name\u{41}\e`},
		{`B"name\x41"`, phpversion.PHP53, "nameA"},
	} {
		got, ok := StringLiteralValueForVersion(test.raw, test.version)
		if !ok || got != test.want {
			t.Fatalf("%s PHP %v: %q/%v, want %q", test.raw, test.version, got, ok, test.want)
		}
	}
}

func TestParsedStringVersionAndHeredoc(t *testing.T) {
	for _, test := range []struct {
		source  string
		version phpversion.Version
		want    string
	}{
		{`"\u{30}"`, phpversion.PHP53, `\u{30}`},
		{`"\u{30}"`, phpversion.PHP70, "0"},
		{"<<<TEXT\n\\u{30}\nTEXT", phpversion.PHP53, `\u{30}`},
		{"<<<TEXT\n\\u{30}\nTEXT", phpversion.PHP70, "0"},
		{"<<<'TEXT'\n\\u{30}\nTEXT", phpversion.PHP70, `\u{30}`},
	} {
		file := Parse("literal.php", []byte("<?php "+test.source+";"), Options{Version: test.version})
		if len(file.Errors) != 0 {
			t.Fatal(file.Errors)
		}
		literal := file.Stmts[0].(*ExprStmt).Expr.(*Literal)
		value, ok := LiteralStringValue(literal)
		truth, known := constantTruth(literal)
		if !ok || value != test.want || !known || truth != (test.want != "" && test.want != "0") {
			t.Fatalf("PHP %v: %q/%v truth %v/%v, want %q", test.version, value, ok, truth, known, test.want)
		}
		if SourceVersion(literal) != test.version {
			t.Fatal("lost parsed version")
		}
	}
	if _, ok := LiteralStringValue(nil); ok {
		t.Fatal("nil string")
	}
	if _, ok := LiteralStringValue(&Literal{LitKind: LitInt, Raw: "1"}); ok {
		t.Fatal("number became text")
	}
	if SourceVersion((*Literal)(nil)) != phpversion.Max {
		t.Fatal("typed nil version")
	}
	if SourceVersion(nil) != phpversion.Max {
		t.Fatal("detached node version")
	}
	file := &File{}
	if SourceVersion(file) != phpversion.Max {
		t.Fatal("unspecified file version")
	}
	if value, ok := LiteralStringValue(&Literal{LitKind: LitString, Raw: `"\u{41}"`}); !ok || value != "A" {
		t.Fatal("detached literal")
	}
}

// LiteralStringValueForVersion decodes under the version given and
// declines anything but a string literal.
func TestLiteralStringValueForVersion(t *testing.T) {
	if got, ok := LiteralStringValueForVersion(&Literal{LitKind: LitString, Raw: `"\u{41}"`}, phpversion.PHP56); !ok || got != `\u{41}` {
		t.Errorf("PHP 5.6: %q/%v", got, ok)
	}
	if got, ok := LiteralStringValueForVersion(&Literal{LitKind: LitString, Raw: "<<<'T'\nab\nT"}, phpversion.PHP84); !ok || got != "ab" {
		t.Errorf("nowdoc: %q/%v", got, ok)
	}
	for _, l := range []*Literal{nil, {LitKind: LitInt, Raw: "55"}} {
		if _, ok := LiteralStringValueForVersion(l, phpversion.PHP84); ok {
			t.Errorf("%v: decoded", l)
		}
	}
}

func BenchmarkParsedStringValue(b *testing.B) {
	file := Parse("literal.php", []byte(`<?php "ordinary text";`), Options{})
	literal := file.Stmts[0].(*ExprStmt).Expr.(*Literal)
	b.ReportAllocs()
	for b.Loop() {
		LiteralStringValue(literal)
	}
}

// Reading each literal of a long chain does not climb the chain to find
// the version, unless the literal's escapes depend on it.
func TestLiteralsOfLongChainsSkipTheVersion(t *testing.T) {
	var src strings.Builder
	src.WriteString(`<?php $q = "\u{30}"`)
	for i := range 1950 {
		fmt.Fprintf(&src, ` . 'p%d' . "q%d"`, i, i)
	}
	src.WriteString(";")
	file := Parse("chain.php", []byte(src.String()), Options{Version: phpversion.PHP56})
	if len(file.Errors) != 0 {
		t.Fatal(file.Errors)
	}
	var literals []*Literal
	InspectFile(file, func(n Node) bool {
		if l, ok := n.(*Literal); ok {
			literals = append(literals, l)
		}
		return true
	})
	runtime.GC() // the parse's collection would count against the reads
	start := testbudget.CPU()
	for range 3 {
		for _, l := range literals {
			if _, ok := LiteralStringValue(l); !ok {
				t.Fatalf("%s not read", l.Raw)
			}
			if _, ok := DecodeLiteralString(l); !ok {
				t.Fatalf("%s not decoded", l.Raw)
			}
		}
	}
	if d := testbudget.CPU() - start; d > testbudget.Of(20*time.Millisecond) {
		t.Errorf("read in %v", d)
	}
	if value, _ := LiteralStringValue(literals[0]); value != `\u{30}` {
		t.Errorf("escape read as %q, not under PHP 5.6", value)
	}
	if decoded, _ := DecodeLiteralString(literals[0]); decoded.Value != `\u{30}` || len(decoded.Sources) != 6 {
		t.Errorf("escape mapped as %q in %d spans, not under PHP 5.6", decoded.Value, len(decoded.Sources))
	}
}
