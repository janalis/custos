package astquery

import "github.com/janalis/custos/internal/php/syntax"

// IsFuncNamed is the case-sensitive IsFuncNamedFold the tests read.
func IsFuncNamed(e syntax.Node, part string) (*syntax.FuncCall, bool) {
	return funcNamed(e, part, false)
}
