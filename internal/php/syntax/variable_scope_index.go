package syntax

// climbKind names where a climb stops, and the index of the file kept for
// it: at a variable scope, or at the end of an expression.
type climbKind uint8

const (
	toVariableScope climbKind = iota
	toExprTop
)

// shortClimb is how many parents a lookup climbs before it reads the index.
const shortClimb = 64

// EnclosingVariableScopeIn is EnclosingVariableScope for a node of f. A
// node nested deeper than shortClimb (in a long chain, whose parts queries
// each look up) reads an index of the file built once instead: climbing
// the whole chain for each would be quadratic. Ordinary files never build
// it. A node the index lacks, one of another file, climbs on.
func EnclosingVariableScopeIn(f *File, n Node) Node {
	return climbTop(f, toVariableScope, n).Parent()
}

// ExprTopIn returns the outermost expression n is part of: n itself, or the
// highest node reached from it through parents that are expressions and
// not function-likes. Its parent holds no expression of n's (a statement,
// a function-like, the file). Deep nodes read an index of f, as in
// EnclosingVariableScopeIn.
func ExprTopIn(f *File, n Node) Node {
	return climbTop(f, toExprTop, n)
}

// stops reports whether a climb of kind k stops below p.
func (k climbKind) stops(p Node) bool {
	if IsVariableScope(p) {
		return true
	}
	if k == toExprTop {
		_, expr := p.(Expr)
		return !expr
	}
	return false
}

// climbTop climbs from n while the parent is not one kind stops at, and
// returns where it stopped: n, an ancestor of n whose parent kind stops at,
// or the root. Past shortClimb parents it reads the index of f kept for
// kind.
func climbTop(f *File, kind climbKind, n Node) Node {
	at, hops := n, 0
	for p := n.Parent(); p != nil && !kind.stops(p); p = p.Parent() {
		at = p
		if hops++; hops == shortClimb && f != nil {
			index := f.Memo(kind, func() any { return climbTops(f, kind) }).(map[Node]Node)
			if top, ok := index[n]; ok {
				return top
			}
		}
	}
	return at
}

// climbTops maps each node of f to where climbTop stops for it. Each climb
// stops at the first node already climbed through, so the file is walked
// about once.
func climbTops(f *File, kind climbKind) map[Node]Node {
	of := map[Node]Node{}
	var path []Node
	InspectFile(f, func(n Node) bool {
		path = path[:0]
		var top Node
		for at := n; ; {
			if known, ok := of[at]; ok {
				top = known
				break
			}
			path = append(path, at)
			p := at.Parent()
			if p == nil || kind.stops(p) {
				top = at
				break
			}
			at = p
		}
		for _, at := range path {
			of[at] = top
		}
		return true
	})
	return of
}
