package semanticquery

import (
	"slices"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// CookieSetting returns the expression that sets one attribute of a
// setcookie() or setrawcookie() call: name (lower case) in its options
// array, or the argument at pos in the scalar form (negative for an
// attribute only the array can set). A nil expression with ok true is an
// attribute left at its default; ok is false when the form of the call, or
// a key of its array, is not proven.
func CookieSetting(ctx *analysis.Context, c *syntax.FuncCall, pos int, name string) (value syntax.Expr, ok bool) {
	third, state := CallArgumentBinding(c.Args, 2, "expires_or_options")
	if state == ArgumentUnknown {
		return nil, false
	}
	if options := NativeArray(ctx, third); options != nil {
		return cookieOption(ctx, options, name)
	}
	if third != nil && !scalarCookieCall(ctx, c, third) {
		return nil, false
	}
	switch {
	case pos < 0:
		return nil, true
	case pos == 2:
		return third, true
	}
	value, state = CallArgumentBinding(c.Args, pos, name)
	return value, state != ArgumentUnknown
}

// scalarCookieCall reports a third argument that is an expiry: a known
// integer, or anything next to a later argument, which PHP refuses beside an
// options array.
func scalarCookieCall(ctx *analysis.Context, c *syntax.FuncCall, third syntax.Expr) bool {
	for i, name := range []string{"path", "domain", "secure", "httponly"} {
		if CallArgument(c.Args, 3+i, name) != nil {
			return true
		}
	}
	_, known := NativeInt(ctx, third)
	return known
}

// cookieOption reads one option as PHP does: it walks the array and compares
// names without regard to case, so the last spelling in array order decides.
// A key written twice keeps its first place and takes its last value.
func cookieOption(ctx *analysis.Context, options *syntax.Array, name string) (syntax.Expr, bool) {
	entries, ok := NativeArrayEntries(ctx, options)
	if !ok {
		return nil, false
	}
	var spellings []string
	for _, item := range options.Items {
		if item.Key == nil {
			continue
		}
		key, _ := NativeArrayKey(ctx, item.Key) // known: the entries are
		if strings.ToLower(key) == "s:"+name && !slices.Contains(spellings, key) {
			spellings = append(spellings, key)
		}
	}
	if len(spellings) == 0 {
		return nil, true
	}
	return entries[spellings[len(spellings)-1]], true
}
