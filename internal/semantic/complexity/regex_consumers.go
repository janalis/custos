package complexity

import (
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
)

// regexPropertyConsumers follows captured collection writes into a resolved
// class property traversed by a preg consumer. Virtual calls contribute only
// captured, indexed subclass implementations, as conditional return paths.
func regexPropertyConsumers(m *scanModel, scopes []*regexScope, consumed map[string]bool) {
	roots := map[string]bool{}
	for _, scope := range scopes {
		for _, sink := range scope.sinks {
			root := scanRoot(sink)
			for parent := sink.Parent(); parent != nil && parent != scope.node; parent = parent.Parent() {
				if loop, ok := parent.(*syntax.Foreach); ok && scanRoot(loop.Value) == root {
					root = scanRoot(loop.Expr)
				}
			}
			if key := regexProperty(m, scope.call, root); key != "" {
				roots[key] = true
			}
		}
	}
	for _, scope := range scopes {
		for _, a := range scope.appends {
			if a.ByRef || a.Op.Kind != syntax.TEqual {
				continue
			}
			dst := a.Var
			if dim, ok := dst.(*syntax.ArrayDimFetch); ok && !dim.Curly && dim.Dim == nil {
				dst = dim.Var
			}
			key := regexProperty(m, scope.call, scanRoot(dst))
			if key != "" && roots[key] {
				regexConsumed(m, scope.call, a.Value, consumed)
				regexVirtualConsumed(m, scope.call, a.Value, consumed)
			}
		}
	}
}

func regexProperty(m *scanModel, c *scanCallable, root string) string {
	if c.class == "" || !strings.HasPrefix(root, "$this->") {
		return ""
	}
	property := m.findProperty(c, c.class, strings.TrimPrefix(root, "$this->"))
	if !property.ok {
		return ""
	}
	return strings.ToLower(property.class + "::$" + property.name)
}

func regexVirtualConsumed(m *scanModel, c *scanCallable, e syntax.Expr, consumed map[string]bool) {
	call, ok := e.(*syntax.MethodCall)
	if !ok || scanRoot(call.Var) != "$this" || c.class == "" {
		return
	}
	name, ok := call.Name.(*syntax.Identifier)
	if !ok {
		return
	}
	if !m.findMethod(c, c.class, name.Value).ok {
		return
	}
	owners := append([]string{c.class}, m.subclasses(c, c.class)...)
	if len(owners) > 128 {
		return
	}
	for _, owner := range owners {
		if m.classDecls(c, owner) != 1 {
			continue
		}
		method := m.findMethod(c, owner, name.Value)
		if method.ok {
			key := strings.ToLower(method.class + "::" + method.name)
			if len(m.calls[key]) == 1 {
				consumed[key] = true
			}
		}
	}
}
