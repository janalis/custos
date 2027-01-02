package semanticquery

import (
	"strconv"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/flow"
)

// CurlWrite is one option set on a cURL handle.
type CurlWrite struct {
	Call *syntax.FuncCall
	// Option is the option as written, an argument or an array key, nil for
	// an array item without a key; Name is the builtin constant it reads, ""
	// when it is anything else and may then be any option.
	Option syntax.Expr
	Name   string
	Value  syntax.Expr
	// Order grows with each write of a handle (see NativeCurlWrites): an
	// array of options may be written before the calls that precede its use.
	Order int
	// Must reports that the write happens whenever the handle is used.
	Must bool
}

// CurlWrites returns the options c sets through curl_setopt() or
// curl_setopt_array(), in the order they take effect. ok is false when c
// calls something else or its options cannot be listed: an array that is
// not a known literal, or a missing argument.
func CurlWrites(ctx *analysis.Context, c *syntax.FuncCall) (writes []CurlWrite, ok bool) {
	args, known := ctx.Types().Native().BuiltinArguments(c)
	if !known {
		return nil, false
	}
	switch NativeBuiltinName(ctx, c) {
	case "curl_setopt":
		return []CurlWrite{{Call: c, Option: args[1], Name: BuiltinConstName(ctx, args[1]), Value: args[2]}}, true
	case "curl_setopt_array":
		options := NativeArray(ctx, args[1])
		if options == nil {
			return nil, false
		}
		at := map[string]int{}
		for _, item := range options.Items {
			w := CurlWrite{Call: c, Option: item.Key, Name: BuiltinConstName(ctx, item.Key), Value: item.Value}
			if i, again := at[w.Name]; again && w.Name != "" {
				// A repeated key keeps its first place and its last value.
				writes[i].Value = item.Value
				continue
			}
			at[w.Name] = len(writes)
			writes = append(writes, w)
		}
		return writes, true
	}
	return nil, false
}

// BuiltinConstName returns the name of the builtin constant e reads, "" when
// it reads none.
func BuiltinConstName(ctx *analysis.Context, e syntax.Expr) string {
	c, ok := syntax.UnwrapParens(e).(*syntax.ConstFetch)
	if !ok {
		return ""
	}
	name := GlobalConstName(ctx, c)
	if constant := ctx.Index().Constant(name, ctx.PHP); constant == nil || !constant.Builtin || !constant.Avail.In(ctx.PHP) {
		return ""
	}
	return name
}

// NativeCurlWrites returns the options set before at on a handle curl_init()
// created in the same scope, in the order they take effect. known is false
// when other code may have set options too: the handle escapes, or a call
// takes it that sets options that cannot be listed or named.
func NativeCurlWrites(ctx *analysis.Context, at syntax.Node, handle syntax.Expr) (writes []CurlWrite, known bool) {
	value := ctx.Flow().Value(handle)
	if !value.Complete || value.Identity == 0 || !handleUnescaped(ctx, handle, at) {
		return nil, false
	}
	origin, resolved := ctx.Flow().Resolve(handle)
	init, ok := origin.(*syntax.FuncCall)
	if !resolved || !ok || !NativeBuiltin(ctx, init, "curl_init") {
		return nil, false
	}
	return handleCurlWrites(ctx, at, value.Identity)
}

// handleCurlWrites is NativeCurlWrites for the handle of a known identity.
func handleCurlWrites(ctx *analysis.Context, at syntax.Node, identity uint32) (writes []CurlWrite, known bool) {
	for _, call := range curlCalls(ctx, syntax.EnclosingVariableScopeIn(ctx.File, at))[identity] {
		if call.Node.Span().Start >= at.Span().Start {
			continue
		}
		c, ok := call.Node.(*syntax.FuncCall)
		if !ok {
			return nil, false
		}
		set, ok := CurlWrites(ctx, c)
		if !ok {
			return nil, false
		}
		must := NativeDominates(c, at)
		for _, w := range set {
			if w.Name == "" {
				return nil, false
			}
			w.Order, w.Must = len(writes), must
			writes = append(writes, w)
		}
	}
	return writes, true
}

// curlCalls returns the calls of scope by the identity of their arguments.
func curlCalls(ctx *analysis.Context, scope syntax.Node) map[uint32][]flow.Call {
	key := "curl.calls:global"
	if scope != nil {
		key = "curl.calls:" + strconv.FormatUint(uint64(scope.Span().Start), 10)
	}
	return ctx.Memo(key, func() any {
		out := map[uint32][]flow.Call{}
		for _, call := range ctx.Flow().Calls(scope) {
			seen := map[uint32]bool{}
			for _, arg := range call.Arguments {
				if arg.Identity != 0 && !seen[arg.Identity] {
					out[arg.Identity] = append(out[arg.Identity], call)
					seen[arg.Identity] = true
				}
			}
		}
		return out
	}).(map[uint32][]flow.Call)
}

// NativeCurlWrite returns the write that leaves option as it is at at.
// Unknown updates, conditional setters and escapes invalidate the proof.
func NativeCurlWrite(ctx *analysis.Context, at syntax.Node, handle syntax.Expr, option string) (last CurlWrite, known bool) {
	writes, complete := NativeCurlWrites(ctx, at, handle)
	if !complete {
		return CurlWrite{}, false
	}
	for _, w := range writes {
		if !w.Must {
			return CurlWrite{}, false
		}
		if w.Name == option {
			last, known = w, true
		}
	}
	return last, known
}

// NativeCurlOption returns the value NativeCurlWrite finds for option.
func NativeCurlOption(ctx *analysis.Context, at syntax.Node, handle syntax.Expr, option string) (syntax.Expr, bool) {
	w, known := NativeCurlWrite(ctx, at, handle, option)
	return w.Value, known
}

// CurlSetting returns the value c sets for the cURL option constant option,
// through curl_setopt() or a literal curl_setopt_array(); nil otherwise.
func CurlSetting(ctx *analysis.Context, c *syntax.FuncCall, option string) syntax.Expr {
	writes, _ := CurlWrites(ctx, c)
	for _, w := range writes {
		if w.Name == option {
			return w.Value
		}
	}
	return nil
}
