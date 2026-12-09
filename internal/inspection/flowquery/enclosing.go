package flowquery

import "github.com/janalis/custos/internal/php/syntax"

type funcLikeKey struct{}

// enclosingFuncLike is syntax.EnclosingFuncLike for a variable of f, read from an index of the file built once: the variables of a long
// chain, each looked up by the queries about each part of the chain, would
// otherwise each climb the whole chain again.
func enclosingFuncLike(f *syntax.File, n syntax.Node) syntax.Node {
	if f == nil {
		return syntax.EnclosingFuncLike(n)
	}
	index := f.Memo(funcLikeKey{}, func() any { return funcLikes(f) }).(map[syntax.Node]syntax.Node)
	if scope, ok := index[n]; ok {
		return scope
	}
	return syntax.EnclosingFuncLike(n)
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
