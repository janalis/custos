package astquery

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/testbudget"
)

func TestStringLiteralValue(t *testing.T) {
	for raw, want := range map[string]string{
		`'abc'`:          "abc",
		`'\\Lib\\fmt'`:   `\Lib\fmt`,
		`'it\'s \n'`:     `it's \n`,
		`"a\tb"`:         "a\tb",
		`"\\Lib\\fmt"`:   `\Lib\fmt`,
		`"\x41\101\$\q"`: `AA$\q`,
		`"\u{48}i"`:      "Hi",
		`"\X41-\x4a"`:    "A-J",
		`"\Xg\xg"`:       `\Xg\xg`,
	} {
		got, ok := StringLiteralValue(raw)
		if !ok || got != want {
			t.Errorf("%s: got %q, %v; want %q", raw, got, ok, want)
		}
	}
	if _, ok := StringLiteralValue("12"); ok {
		t.Error("number accepted")
	}
}

func TestStringLiteralValueEdges(t *testing.T) {
	if _, ok := StringLiteralValue("1231"); ok {
		t.Fatal("number with equal first/last byte")
	}
	if v, ok := StringLiteralValue(`"\r\v\e\f"`); !ok || v != "\r\v\x1b\f" {
		t.Fatalf("got %q %v", v, ok)
	}
}

func TestQuotedStringValueKeepsQuotedContract(t *testing.T) {
	file := syntax.Parse("strings.php", []byte("<?php <<<TEXT\nname\nTEXT;"), syntax.Options{})
	literal := file.Stmts[0].(*syntax.ExprStmt).Expr
	if _, known := QuotedStringValue(literal); known {
		t.Fatal("heredoc was accepted as a quoted expression")
	}
}

// Decoding each quoted literal of a long chain does not climb the chain
// for the version, unless an escape depends on it.
func TestQuotedLiteralsOfLongChainsSkipTheVersion(t *testing.T) {
	var src strings.Builder
	src.WriteString(`<?php $q = "\u{30}"`)
	for i := range 1950 {
		fmt.Fprintf(&src, ` . 'p%d' . "q%d"`, i, i)
	}
	file := syntax.Parse("chain.php", []byte(src.String()+";"), syntax.Options{Version: phpversion.PHP56})
	var literals []syntax.Expr
	syntax.InspectFile(file, func(n syntax.Node) bool {
		if l, ok := n.(*syntax.Literal); ok {
			literals = append(literals, l)
		}
		return true
	})
	runtime.GC()
	start := testbudget.CPU()
	for range 3 {
		for _, l := range literals {
			if _, ok := QuotedStringValue(l); !ok {
				t.Fatal("literal not decoded")
			}
		}
	}
	if d := testbudget.CPU() - start; d > testbudget.Of(20*time.Millisecond) {
		t.Errorf("decoded in %v", d)
	}
	if value, _ := QuotedStringValue(literals[0]); value != `\u{30}` {
		t.Errorf("escape decoded as %q, not under PHP 5.6", value)
	}
}
