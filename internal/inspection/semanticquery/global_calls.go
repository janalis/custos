package semanticquery

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// GlobalCall returns e as a plain function call that resolves to one of the
// global functions names (lower-case; compared case-insensitively, as PHP
// does, and only when the call reaches the global function rather than a
// same-named namespaced or imported one), plus that lower-case name.
func GlobalCall(ctx *analysis.Context, e syntax.Node, names ...string) (*syntax.FuncCall, string) {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return nil, ""
	}
	g := ctx.GlobalFunctionName(call)
	if g == "" {
		return nil, ""
	}
	for _, n := range names {
		if g == n {
			if declaration := ctx.Types().ResolveFunction(call); declaration != nil && !declaration.Builtin {
				return nil, ""
			}
			return call, n
		}
	}
	return nil, ""
}

// NativeBuiltinName returns a resolved available builtin's canonical name.
// Unlike lexical name matching, this excludes application declarations and
// APIs unavailable at the selected language version.
func NativeBuiltinName(ctx *analysis.Context, call *syntax.FuncCall) string {
	name := ctx.GlobalFunctionName(call)
	declaration := ctx.Types().ResolveFunction(call)
	if declaration == nil || !declaration.Builtin || !declaration.Avail.In(ctx.PHP) {
		return ""
	}
	return name
}

// NativeBuiltin proves that a call targets the available named builtin and
// yields its result: a partial application (`f(?, 1)`, PHP 8.6) only builds
// a closure, so it does not count even when a rule traced a value back to it.
func NativeBuiltin(ctx *analysis.Context, call *syntax.FuncCall, name string) bool {
	// Most subscribed rules reject this call by name. Only a matching name
	// needs the available declaration, rather than one lookup per rule.
	return ctx.GlobalFunctionName(call) == name && !call.Args.Partial() && NativeBuiltinName(ctx, call) == name
}

// GlobalCallArgs returns the argument values of e when it is a call to the
// global function name (see GlobalCall) written with exactly n plain
// positional arguments: no names, unpacking or by-reference markers. It
// returns nil for anything else.
func GlobalCallArgs(ctx *analysis.Context, e syntax.Node, name string, n int) []syntax.Expr {
	call, _ := GlobalCall(ctx, e, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != n {
		return nil
	}
	values := make([]syntax.Expr, n)
	for i, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || arg.Value == nil {
			return nil
		}
		values[i] = arg.Value
	}
	return values
}
