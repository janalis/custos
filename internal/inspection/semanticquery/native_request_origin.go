package semanticquery

import (
	"net/url"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

type (
	nativeRequestWritesKey struct{ scope syntax.Node }
	nativeRequestWrites    struct {
		first    map[string]uint32
		complete bool
	}
)

// NativeRequestUnwritten excludes explicit mutations and reference escapes of
// a request superglobal before the source read. Only syntax facts are cached.
func NativeRequestUnwritten(ctx *analysis.Context, source *syntax.ArrayDimFetch) bool {
	root, ok := source.Var.(*syntax.Variable)
	if !ok {
		return false
	}
	scope := syntax.EnclosingVariableScopeIn(ctx.File, source)
	facts := ctx.File.Memo(nativeRequestWritesKey{scope}, func() any {
		facts := nativeRequestWrites{first: map[string]uint32{}, complete: true}
		count := 0
		visit := func(n syntax.Node) bool {
			count++
			if count > 4096 {
				facts.complete = false
				return false
			}
			if n != scope && syntax.IsVariableScope(n) {
				return false
			}
			var targets []syntax.Expr
			switch x := n.(type) {
			case *syntax.New:
				if first, known := facts.first["@constructor"]; !known || x.Span().Start < first {
					facts.first["@constructor"] = x.Span().Start
				}
			case *syntax.Assign:
				targets = append(targets, x.Var)
				if x.ByRef {
					targets = append(targets, x.Value)
				}
			case *syntax.IncDec:
				targets = append(targets, x.Var)
			case *syntax.Unset:
				targets = x.Vars
			}
			for _, target := range targets {
				syntax.Inspect(target, func(n syntax.Node) bool {
					if v, ok := n.(*syntax.Variable); ok {
						if first, known := facts.first[v.Name]; !known || v.Span().Start < first {
							facts.first[v.Name] = v.Span().Start
						}
					}
					return true
				})
			}
			return true
		}
		if scope == nil {
			syntax.InspectFile(ctx.File, visit)
		} else {
			syntax.Inspect(scope, visit)
		}
		return facts
	}).(nativeRequestWrites)
	if !facts.complete {
		return false
	}
	if first, known := facts.first["@constructor"]; known && first < source.Span().Start {
		return false
	}
	if first, known := facts.first["GLOBALS"]; known && first < source.Span().Start {
		return false
	}
	if first, known := facts.first[root.Name]; known && first < source.Span().Start {
		return false
	}
	for _, call := range ctx.Flow().Calls(scope) {
		if call.Node.Span().End > source.Span().Start {
			continue
		}
		c, ok := call.Node.(*syntax.FuncCall)
		if !ok {
			return false
		}
		switch NativeBuiltinName(ctx, c) {
		case "strlen", "is_string", "ctype_alnum", "ctype_digit", "in_array":
		default:
			return false
		}
	}
	return true
}

// RequestKey returns the known key of a read from a request superglobal
// (`$_GET`, `$_POST`, `$_REQUEST`, `$_COOKIE` or `$_SERVER`) that e holds,
// when nothing earlier in its callable writes that superglobal.
func RequestKey(ctx *analysis.Context, e syntax.Expr) (string, bool) {
	x, ok := NativeValue(ctx, e).(*syntax.ArrayDimFetch)
	if !ok {
		return "", false
	}
	v, ok := x.Var.(*syntax.Variable)
	if !ok {
		return "", false
	}
	switch v.Name {
	case "_GET", "_POST", "_REQUEST", "_COOKIE", "_SERVER":
	default:
		return "", false
	}
	if !NativeRequestUnwritten(ctx, x) {
		return "", false
	}
	return NativeString(ctx, x.Dim)
}

// ParseStrPairs decodes the query string text the way `parse_str` names its
// keys (dots and spaces become underscores) and returns its key-value pairs.
// It gives up on any part without `=`, an undecodable part, a key holding
// brackets or a NUL byte or starting with whitespace, and a repeated key.
func ParseStrPairs(text string) (map[string]string, bool) {
	pairs := map[string]string{}
	for _, part := range strings.Split(text, "&") {
		pieces := strings.SplitN(part, "=", 2)
		if len(pieces) != 2 {
			return nil, false
		}
		key, err := url.QueryUnescape(pieces[0])
		if err != nil || strings.ContainsAny(key, "[]\x00") || strings.TrimLeft(key, " \t\r\n") != key {
			return nil, false
		}
		normalized := strings.NewReplacer(".", "_", " ", "_").Replace(key)
		if _, duplicate := pairs[normalized]; duplicate {
			return nil, false
		}
		value, err := url.QueryUnescape(pieces[1])
		if err != nil {
			return nil, false
		}
		pairs[normalized] = value
	}
	return pairs, true
}
