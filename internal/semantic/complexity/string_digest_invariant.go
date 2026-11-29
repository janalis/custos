package complexity

import "github.com/janalis/custos/internal/php/syntax"

// LoopInvariantStringDigest identifies repeated digests of unchanged strings.
const LoopInvariantStringDigest ScanKind = "LoopInvariantStringDigest"

func (m *scanModel) digestInputs(c *scanCallable, call *syntax.FuncCall) ([]syntax.Expr, string, bool) {
	args := scanArgs(call.Args)
	if len(args) != 1 {
		return nil, "", false
	}
	for _, name := range []string{"md5", "sha1"} {
		if m.builtin(c, call, name) {
			return args, name, true
		}
	}
	return nil, "", false
}
