package semanticquery

import (
	"fmt"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// TestLocalsReadByName: each construct reading locals by name is told
// apart, with the names compact() gives when they are all known.
func TestLocalsReadByName(t *testing.T) {
	for _, tc := range []struct {
		src  string
		php  phpversion.Version
		want string
	}{
		{"echo $a;", 0, "[]"},
		{"eval($a);", 0, "[2 []]"},
		{"include 'a.php';", 0, "[3 []]"},
		{"echo $$a;", 0, "[2 []]"},
		{"echo A::$$a;", 0, "[]"},
		{"get_defined_vars();", 0, "[2 []]"},
		{"compact('a', ['b', [\"c\"]]);", 0, "[1 [a b c]]"},
		{"compact();", 0, "[1 []]"},
		{"compact($a);", 0, "[2 []]"},
		{"compact(['a', $b]);", 0, "[2 []]"},
		{"compact(...$a);", 0, "[2 []]"},
		{"func_get_args();", phpversion.PHP84, "[4 []]"},
		{"func_get_arg(0);", phpversion.PHP56, "[]"},
		{"strlen('a');", 0, "[]"},
	} {
		got := "[]"
		// The probe runs on the last call; the constructs come before it.
		p := nativeProbe{check: func(ctx *analysis.Context, c *syntax.FuncCall) {
			if name, ok := c.Name.(*syntax.Name); !ok || name.Value != "strrev" {
				return
			}
			syntax.InspectFile(ctx.File, func(n syntax.Node) bool {
				if read, names := LocalsReadByName(ctx, n); read != ReadsNoName {
					got = fmt.Sprint([]any{read, names})
				}
				return true
			})
		}}
		e, err := analysis.NewEngine([]analysis.Rule{p}, analysis.Config{PHP: tc.php, Only: []string{p.ID()}})
		if err != nil {
			t.Fatal(err)
		}
		f := syntax.Parse("test.php", []byte("<?php "+tc.src+" strrev('x');"), syntax.Options{Version: phpversion.PHP84})
		e.Analyze(f)
		if got != tc.want {
			t.Errorf("%s: %s, want %s", tc.src, got, tc.want)
		}
	}
}
