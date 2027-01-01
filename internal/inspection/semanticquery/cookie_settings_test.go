package semanticquery

import (
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// TestCookieSetting: the order of spellings was checked against the headers
// PHP 8.6 sends.
func TestCookieSetting(t *testing.T) {
	const unproven, unset = "(unproven)", "(unset)"
	for _, tc := range []struct{ src, path, samesite, expires string }{
		{`probe('a', 'v');`, unset, unset, unset},
		{`probe('a', 'v', 0);`, unset, unset, "0"},
		{`probe('a', 'v', 0, '/app');`, "'/app'", unset, "0"},
		{`probe('a', 'v', time() + 3600, '/app');`, "'/app'", unset, "time() + 3600"},
		{`probe('a', 'v', $t, httponly: true);`, unset, unset, "$t"},
		{`probe('a', 'v', path: '/app');`, "'/app'", unset, unset},
		{`probe('a', 'v', time() + 3600);`, unproven, unproven, unproven},
		{`probe('a', 'v', $options);`, unproven, unproven, unproven},
		{`probe('a', ...$rest);`, unproven, unproven, unproven},
		{`probe('a', 'v', 0, ...$rest);`, unproven, unproven, unproven},
		{`probe('a', 'v', []);`, unset, unset, unset},
		{`probe('a', 'v', ['x', 'Path' => '/', 'SAMESITE' => 'None']);`, "'/'", "'None'", unset},
		{`probe('a', 'v', ['path' => '/app', 'Path' => '/', 'expires' => 1]);`, "'/'", unset, "1"},
		{`probe('a', 'v', ['Path' => '/', 'path' => '/app']);`, "'/app'", unset, unset},
		{`probe('a', 'v', ['path' => '/a', 'PATH' => '/b', 'path' => '/c']);`, "'/b'", unset, unset},
		{`probe('a', 'v', [$k => '/', 'path' => '/app']);`, unproven, unproven, unproven},
		{`probe('a', 'v', [...$o, 'path' => '/app']);`, unproven, unproven, unproven},
	} {
		probeNative(t, tc.src, func(ctx *analysis.Context, c *syntax.FuncCall) {
			read := func(pos int, name string) string {
				e, ok := CookieSetting(ctx, c, pos, name)
				switch {
				case !ok:
					return unproven
				case e == nil:
					return unset
				}
				return ctx.Text(e)
			}
			if p, s, e := read(3, "path"), read(-1, "samesite"), read(2, "expires"); p != tc.path || s != tc.samesite || e != tc.expires {
				t.Errorf("%s: path %s, samesite %s, expires %s; want %s, %s, %s", tc.src, p, s, e, tc.path, tc.samesite, tc.expires)
			}
		})
	}
}
