package semanticquery

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

// callbackPositions gives, for the global functions that call back the
// function named by one of their arguments, the position of that argument.
// Each of them names its parameter `callback`.
var callbackPositions = map[string]int{
	"call_user_func":       0,
	"call_user_func_array": 0,
	"array_map":            0,
	"array_filter":         1,
	"array_reduce":         1,
	"array_walk":           1,
	"array_walk_recursive": 1,
}

// CallbackArgument returns the argument call binds to the callback parameter
// of one of those functions, by position or by name; nil when call targets
// another function, passes none, or hides it in an unpacked argument.
// Most of the functions are variadic, which BuiltinArguments does not bind.
func CallbackArgument(ctx *analysis.Context, call *syntax.FuncCall) syntax.Expr {
	position, ok := callbackPositions[ctx.GlobalFunctionName(call)]
	if !ok || call.Args == nil {
		return nil
	}
	next, unpacked := 0, false
	for _, node := range call.Args.Args {
		// A placeholder of a partial application takes a position too.
		var name *syntax.Identifier
		var value syntax.Expr
		switch arg := node.(type) {
		case *syntax.ArgPlaceholder:
			name = arg.Name
		case *syntax.Arg:
			if arg.Unpack {
				unpacked = true
				continue
			}
			name, value = arg.Name, arg.Value
		}
		if name != nil {
			if name.Value == "callback" {
				return value
			}
			continue
		}
		if next == position && !unpacked {
			return value
		}
		next++
	}
	return nil
}
