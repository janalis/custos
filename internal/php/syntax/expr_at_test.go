package syntax

import (
	"strings"
	"testing"
)

func TestExprAt(t *testing.T) {
	src := "<?php\nf($a->b(1));\n\n"
	f := Parse("t.php", []byte(src), Options{})
	for marker, want := range map[string]string{"f(": "f($a->b(1))", "$a": "$a", "b(": "$a->b(1)", "1)": "1", "\n\n": ""} {
		offset := uint32(strings.Index(src, marker))
		if marker == "\n\n" {
			offset++
		}
		got := ""
		if e := ExprAt(f, offset); e != nil {
			got = src[e.Span().Start:e.Span().End]
		}
		if got != want {
			t.Errorf("%q: %q, want %q", marker, got, want)
		}
	}
	if path := PathAt(f, uint32(strings.Index(src, "1)"))); len(path) < 4 || path[len(path)-1].Span().End-path[len(path)-1].Span().Start != 1 {
		t.Fatalf("path: %v", path)
	}
}

func TestAssignmentOf(t *testing.T) {
	src := "<?php\n$a = $b;\n$o->p = 1;\n"
	f := Parse("t.php", []byte(src), Options{})
	a := ExprAt(f, uint32(strings.Index(src, "$a")))
	b := ExprAt(f, uint32(strings.Index(src, "$b")))
	if got := AssignmentOf(f, a); got == nil || got.Var != a {
		t.Fatalf("target: %v", got)
	}
	if got := AssignmentOf(f, b); got != nil {
		t.Fatalf("value: %v", got)
	}
	// A property keeps its declared type.
	if got := AssignmentOf(f, ExprAt(f, uint32(strings.Index(src, "p =")))); got != nil {
		t.Fatalf("property: %v", got)
	}
}
