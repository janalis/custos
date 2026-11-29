package complexity

import "github.com/janalis/custos/internal/php/syntax"

// LoopInvariantStringReplacement identifies repeated replacement of unchanged input.
const LoopInvariantStringReplacement ScanKind = "LoopInvariantStringReplacement"

func (m *scanModel) invariantReplacementInputs(c *scanCallable, call *syntax.FuncCall) ([]syntax.Expr, string, bool) {
	args := scanArgs(call.Args)
	if len(args) != 3 || !m.builtin(c, call, "str_replace") {
		return nil, "", false
	}
	search, valid := growthLiteralString(args[0])
	if !valid || search == "" {
		return nil, "", false
	}
	if _, valid := growthLiteralString(args[1]); !valid {
		return nil, "", false
	}
	return []syntax.Expr{args[2]}, "str_replace", true
}
