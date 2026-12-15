package contentdispositionfilenameneedsquoting

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestEdges(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   int
	}{
		{"header('Content-Disposition: attachment; filename=a b');", 1},
		{"strlen('x');", 0},
		{"header('Content-Disposition: attachment');", 0},
		{"header('Content-Disposition: attachment; filename=a; filename=b');", 0},
		{"header('Content-Disposition: attachment; filename=');", 0},
		{"header('Content-Disposition: attachment; filename=\"a b\"');", 0},
		{"header('Content-Disposition: attachment; filename=a.txt');", 0},
		{"$h='Content-Disposition: attachment; filename=a b';header($h);", 1},
		{"header('Content-Disposition: form-data; name=\"a; filename=b c\"');", 0},
		{"header('Content-Disposition: form-data; name=\"a\\\\\"; filename=b c\"');", 0},
		{"header('Content-Disposition: form-data; name=\"a; filename=b c');", 0},
		{"header('Content-Disposition: form-data; name=\"a;\\\\');", 0},
		{"header('Content-Disposition: form-data; name=\"a; b\"; filename=b c');", 1},
		{"header('Content-Disposition: attachment; filename=my \"big\" file.pdf');", 1},
	} {
		t.Run(tc.source, func(t *testing.T) {
			e := ruletest.Engine(t, New(), 0)
			got := e.Analyze(syntax.Parse("edge.php", []byte("<?php "+tc.source), syntax.Options{}))
			if len(got) != tc.want {
				t.Fatalf("got %d want %d: %+v", len(got), tc.want, got)
			}
		})
	}
}
