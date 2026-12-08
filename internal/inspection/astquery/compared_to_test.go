package astquery

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
)

func TestComparedTo(t *testing.T) {
	null := syntax.IsNullConst
	for src, want := range map[string]string{
		"$x === null;":   "$x",
		"null === $x;":   "$x",
		"null !== null;": "null",
		"$x === $y;":     "",
		"f() !== null;":  "f()",
	} {
		f := syntax.Parse("t.php", []byte("<?php "+src), syntax.Options{})
		b := f.Stmts[0].(*syntax.ExprStmt).Expr.(*syntax.Binary)
		got, ok := ComparedTo(b, null)
		if want == "" {
			if ok {
				t.Errorf("%s: matched %T", src, got)
			}
			continue
		}
		span := got.Span()
		if text := string(f.Src[span.Start:span.End]); !ok || text != want {
			t.Errorf("%s: got %q (%v), want %q", src, text, ok, want)
		}
	}
}

func TestOperands(t *testing.T) {
	fetchFirst := func(first, second syntax.Expr) bool {
		_, ok := first.(*syntax.ArrayDimFetch)
		return ok
	}
	for src, want := range map[string]string{
		"$row['id'] === $key;": "$row['id'] $key",
		"$key === $row['id'];": "$row['id'] $key",
		"$a === $b;":           "",
	} {
		f := syntax.Parse("t.php", []byte("<?php "+src), syntax.Options{})
		b := f.Stmts[0].(*syntax.ExprStmt).Expr.(*syntax.Binary)
		first, second, ok := Operands(b, fetchFirst)
		if want == "" {
			if ok {
				t.Errorf("%s: matched", src)
			}
			continue
		}
		s1, s2 := first.Span(), second.Span()
		if got := string(f.Src[s1.Start:s1.End]) + " " + string(f.Src[s2.Start:s2.End]); !ok || got != want {
			t.Errorf("%s: got %q (%v), want %q", src, got, ok, want)
		}
	}
}
