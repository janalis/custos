package flowquery

import "github.com/janalis/custos/internal/php/syntax"

type funcLikeKey struct{}

// shortClimb is how many parents a lookup climbs before it reads the index.
const shortClimb = 64

// enclosingFuncLike is syntax.EnclosingFuncLike for a variable of f. A
// variable nested deeper than shortClimb (in a long chain, whose parts the
// queries each look up) reads an index of the file built once instead:
// climbing the whole chain for each would be quadratic. Ordinary files
// never build it.
func enclosingFuncLike(f *syntax.File, n syntax.Node) syntax.Node {
	hops := 0
	for p := n.Parent(); p != nil; p = p.Parent() {
		if syntax.IsFuncLike(p) {
			return p
		}
		if hops++; hops == shortClimb && f != nil {
			index := f.Memo(funcLikeKey{}, func() any { return funcLikes(f) }).(map[syntax.Node]syntax.Node)
			if scope, ok := index[n]; ok {
				return scope
			}
		}
	}
	return nil
}

// funcLikes maps each variable of f to its enclosing
// function-like, nil in top-level code. Each climb stops at the first
// node already climbed through, so the file is walked about once.
func funcLikes(f *syntax.File) map[syntax.Node]syntax.Node {
	of := map[syntax.Node]syntax.Node{}
	var path []syntax.Node
	syntax.InspectFile(f, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.Variable); !ok {
			return true
		}
		path = path[:0]
		var scope syntax.Node
		for at := n; ; {
			if known, ok := of[at]; ok {
				scope = known
				break
			}
			path = append(path, at)
			parent := at.Parent()
			if parent == nil || syntax.IsFuncLike(parent) {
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
