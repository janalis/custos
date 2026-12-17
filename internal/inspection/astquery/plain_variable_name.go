package astquery

import "github.com/janalis/custos/internal/php/syntax"

// PlainVariableName returns the name of a simple `$name` variable.
func PlainVariableName(e syntax.Node) (string, bool) {
	v, ok := e.(*syntax.Variable)
	if !ok || v.NameExpr != nil || v.Name == "" {
		return "", false
	}
	return v.Name, true
}

// VariableName is PlainVariableName through parentheses: the name of a
// simple `$name` variable, "" for anything else.
func VariableName(e syntax.Node) string {
	if x, ok := e.(syntax.Expr); ok {
		e = syntax.UnwrapParens(x)
	}
	name, _ := PlainVariableName(e)
	return name
}

// OrdinaryLocalName reports whether name, the written name of a simple
// variable, can be an ordinary local: not empty (a dynamic or malformed
// variable), not `$this` and not a superglobal such as `$_GET`.
func OrdinaryLocalName(name string) bool {
	return name != "" && name != "this" && !syntax.Superglobal(name)
}
