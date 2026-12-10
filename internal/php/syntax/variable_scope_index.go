package syntax

type variableScopeKey struct{}

// shortClimb is how many parents a lookup climbs before it reads the index.
const shortClimb = 64

// EnclosingVariableScopeIn is EnclosingVariableScope for a node of f. A
// node nested deeper than shortClimb (in a long chain, whose parts queries
// each look up) reads an index of the file built once instead: climbing
// the whole chain for each would be quadratic. Ordinary files never build
// it. A node the index lacks (one of another file, or a scope itself)
// climbs on.
func EnclosingVariableScopeIn(f *File, n Node) Node {
	hops := 0
	for p := n.Parent(); p != nil; p = p.Parent() {
		if IsVariableScope(p) {
			return p
		}
		if hops++; hops == shortClimb && f != nil {
			index := f.Memo(variableScopeKey{}, func() any { return variableScopes(f) }).(map[Node]Node)
			if scope, ok := index[n]; ok {
				return scope
			}
		}
	}
	return nil
}

// variableScopes maps each node of f below a local scope, or in top-level
// code, to that scope (nil for top-level code). Each climb stops at the
// first node already climbed through, so the file is walked about once.
func variableScopes(f *File) map[Node]Node {
	of := map[Node]Node{}
	var path []Node
	InspectFile(f, func(n Node) bool {
		path = path[:0]
		var scope Node
		for at := n; ; {
			if known, ok := of[at]; ok {
				scope = known
				break
			}
			path = append(path, at)
			parent := at.Parent()
			if parent == nil || IsVariableScope(parent) {
				scope = parent
				break
			}
			at = parent
		}
		for _, at := range path {
			of[at] = scope
		}
		return true
	})
	return of
}
