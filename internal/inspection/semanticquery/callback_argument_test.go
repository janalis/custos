package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestCallbackArgument(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{`array_map('f', $a);`, `'f'`},
		{`ARRAY_FILTER($a, 'f');`, `'f'`},
		{`array_filter(callback: 'f', array: $a);`, `'f'`},
		{`array_reduce($a, initial: 'x', callback: 'f');`, `'f'`},
		{`call_user_func('f', ...$a);`, `'f'`},
		{`array_filter(...$a, callback: 'f');`, `'f'`},
		{`array_filter(...$a);`, ""},
		{`array_filter(...$a, ...$b);`, ""},
		{`array_filter($a);`, ""},
		{`array_filter($a, mode: 'f');`, ""},
		{`array_filter(?, 'f');`, `'f'`},
		{`array_filter($a, ?);`, ""},
		{`array_filter($a, callback: ?);`, ""},
		{`array_map(...);`, ""},
		{`usort($a, 'f');`, ""},
	} {
		t.Run(tc.src, func(t *testing.T) {
			ran := false
			probeCallables(t, phpversion.PHP86, `<?php function f($a, $b) { `+tc.src+` }`, func(ctx *analysis.Context, n syntax.Node) {
				call := n.(*syntax.Function).Body.Stmts[0].(*syntax.ExprStmt).Expr.(*syntax.FuncCall)
				ran = true
				got := ""
				if value := CallbackArgument(ctx, call); value != nil {
					got = string(ctx.File.Src[value.Span().Start:value.Span().End])
				}
				if got != tc.want {
					t.Errorf("got %s, want %s", got, tc.want)
				}
			})
			if !ran {
				t.Fatal("no answer")
			}
		})
	}
}
