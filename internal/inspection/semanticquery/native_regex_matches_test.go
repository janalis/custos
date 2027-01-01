package semanticquery

import (
	"reflect"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

func TestLiteralRegexMatches(t *testing.T) {
	for src, want := range map[string]regexMatches{
		`probe('/a(b)?/', 'aab');`:                           {[][]int{{0, 1, -1, -1}, {1, 3, 2, 3}}, 1, true},
		`probe('/a(b)?/', 'aab', $m, 0, 0);`:                 {[][]int{{0, 1, -1, -1}, {1, 3, 2, 3}}, 1, true},
		`probe('/a{1,2}(b)?/', 'aab');`:                      {[][]int{{0, 3, 2, 3}}, 1, true},
		`probe('/a\{,2}/', 'a{,2}');`:                        {[][]int{{0, 5}}, 0, true},
		`probe('/a(b)?/', 'aab', $m, 0, 1);`:                 {},
		`probe($p, 'aab');`:                                  {},
		`probe('/a(?:b)?/', 'aab');`:                         {},
		`probe('/a(b)?/i', 'aab');`:                          {},
		`probe('(a)', 'aab');`:                               {},
		`probe('/a\s/', 'a ');`:                              {},
		`probe('/a{,2}(b)?/', 'aab');`:                       {}, // a quantifier to recent PCRE2 only
		`probe('/a{1, 2}/', 'aab');`:                         {},
		`probe('/a/', $s);`:                                  {},
		`probe('/a/', "a\n");`:                               {},
		`probe('/a/', 'é');`:                                 {},
		`probe('/a**/', 'a');`:                               {},
		`probe('/a*/', 'a');`:                                {}, // matches the empty string
		"probe('/a/', '" + strings.Repeat("a", 1024) + "');": {},
	} {
		probeNative(t, src, func(ctx *analysis.Context, c *syntax.FuncCall) {
			for range 2 {
				matches, captures, known := LiteralRegexMatches(ctx, c)
				if got := (regexMatches{matches, captures, known}); !reflect.DeepEqual(got, want) {
					t.Errorf("%.60s: got %v, want %v", src, got, want)
				}
			}
		})
	}
}
