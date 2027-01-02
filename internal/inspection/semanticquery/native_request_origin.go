package semanticquery

import (
	"net/url"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// requestWritesKey memoizes, per scope, where its request tables may first
// have been replaced or checked.
type requestWritesKey struct{ scope syntax.Node }

// requestWrites holds the start of the first write that may reach each
// table; anyTable is the entry of what may write all of them.
type requestWrites struct {
	first    map[string]uint32
	complete bool
}

const anyTable = ""

func (w *requestWrites) add(name string, at uint32) {
	if first, known := w.first[name]; !known || at < first {
		w.first[name] = at
	}
}

// NativeRequestUnwritten reports that source, an element of a request
// superglobal, still holds what the client sent: nothing before it in its
// scope may have replaced or checked the request. Flow cannot answer this, as
// it keeps the request origin of a superglobal through every write to it.
func NativeRequestUnwritten(ctx *analysis.Context, source *syntax.ArrayDimFetch) bool {
	root, ok := source.Var.(*syntax.Variable)
	if !ok {
		return false
	}
	scope := syntax.EnclosingVariableScopeIn(ctx.File, source)
	writes := ctx.File.Memo(requestWritesKey{scope}, func() any {
		return requestWritesIn(ctx, scope)
	}).(*requestWrites)
	if !writes.complete {
		return false
	}
	for _, name := range []string{anyTable, "GLOBALS", root.Name} {
		if first, known := writes.first[name]; known && first < source.Span().Start {
			return false
		}
	}
	return true
}

func requestWritesIn(ctx *analysis.Context, scope syntax.Node) *requestWrites {
	writes := &requestWrites{first: map[string]uint32{}, complete: true}
	count := 0
	visit := func(n syntax.Node) bool {
		count++
		if count > 4096 {
			writes.complete = false
			return false
		}
		if n != scope && syntax.IsVariableScope(n) {
			return false
		}
		var targets []syntax.Expr
		switch x := n.(type) {
		case *syntax.New:
			args := x.Args
			if class, ok := x.Class.(*syntax.ClassLike); ok {
				args = class.Args
			}
			if resultUnused(x) || mentionsRequest(args) {
				writes.add(anyTable, x.Span().End)
			}
		case *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall:
			if mayCleanRequest(ctx, n.(syntax.Expr)) {
				writes.add(anyTable, x.Span().End)
			}
		case *syntax.Include, *syntax.Eval:
			writes.add(anyTable, x.Span().End)
		case *syntax.Assign:
			targets = append(targets, x.Var)
			if x.ByRef {
				targets = append(targets, x.Value)
			}
		case *syntax.Foreach:
			targets = append(targets, x.Key, x.Value)
			if x.ByRef {
				targets = append(targets, x.Expr)
			}
		case *syntax.IncDec:
			targets = append(targets, x.Var)
		case *syntax.Unset:
			targets = x.Vars
		}
		for _, target := range targets {
			syntax.Inspect(target, func(n syntax.Node) bool {
				if v, ok := n.(*syntax.Variable); ok && v.Name != "" {
					writes.add(v.Name, v.Span().Start)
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
	return writes
}

// mayCleanRequest reports a call that may replace or check request data: one
// that is handed some, or application code run for its effects.
func mayCleanRequest(ctx *analysis.Context, call syntax.Expr) bool {
	c, ok := call.(*syntax.FuncCall)
	if !ok {
		if handedRequest(call) {
			return true
		}
		method, ok := call.(*syntax.MethodCall)
		if ok {
			_, ok = builtinMethod(ctx, method)
		}
		return resultUnused(call) && !ok
	}
	switch NativeBuiltinName(ctx, c) {
	case "strlen", "is_string", "ctype_alnum", "ctype_digit", "in_array":
		return false
	case "call_user_func", "call_user_func_array", "extract", "parse_str", "mb_parse_str":
		return true
	case "":
		return resultUnused(call) || mentionsRequest(c.Args)
	}
	return mentionsRequest(c.Args)
}

// resultUnused reports an expression evaluated only for its effects.
func resultUnused(e syntax.Expr) bool {
	_, statement := e.Parent().(*syntax.ExprStmt)
	return statement
}

// mentionsRequest reports a request superglobal or $GLOBALS passed in args,
// which are nil in a construction without parentheses.
func mentionsRequest(args *syntax.ArgList) bool {
	return args != nil && handedRequest(args)
}

// handedRequest reports a request superglobal or $GLOBALS written in n.
func handedRequest(n syntax.Node) bool {
	found := false
	syntax.Inspect(n, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			switch v.Name {
			case "_GET", "_POST", "_REQUEST", "_COOKIE", "_SERVER", "GLOBALS":
				found = true
			}
		}
		return !found
	})
	return found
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
