package complexity

import "github.com/janalis/custos/internal/php/syntax"

const (
	GrowingStringSplit      ScanKind = "GrowingStringSplit"
	GrowingCollectionFilter ScanKind = "GrowingCollectionFilter"
)

func stringGrowthConsumer(kind ScanKind) bool {
	return kind == GrowingStringRescan || kind == GrowingStringTransform || kind == GrowingStringSplit || kind == GrowingStringReplacement
}

func (g *growthModel) growingSplitInput(c *scanCallable, call *syntax.FuncCall) (syntax.Expr, string, bool) {
	args := scanArgs(call.Args)
	if len(args) >= 2 && len(args) <= 3 && g.scan.builtin(c, call, "explode") {
		separator, ok := growthLiteralString(args[0])
		if !ok || separator == "" {
			return nil, "", false
		}
		if len(args) == 3 {
			limit, ok := splitInt(args[2])
			if !ok || limit < 2 {
				return nil, "", false
			}
		}
		return args[1], "explode", true
	}
	if len(args) >= 1 && len(args) <= 2 && g.scan.builtin(c, call, "str_split") {
		if len(args) == 2 {
			chunk, ok := splitInt(args[1])
			if !ok || chunk <= 0 {
				return nil, "", false
			}
		}
		return args[0], "str_split", true
	}
	return nil, "", false
}

func (g *growthModel) checkSplitFilter(c *scanCallable, n syntax.Node, s growthState, loop syntax.Node, publish bool) {
	call, ok := n.(*syntax.FuncCall)
	if !ok {
		return
	}
	if input, name, valid := g.growingSplitInput(c, call); valid && !g.collectionWriteback(n, input) {
		g.processConsumer(c, n, g.collectionValue(c, input, s), loop, publish, GrowingStringSplit, name)
	}
	args := scanArgs(call.Args)
	if len(args) == 1 && g.scan.builtin(c, call, "array_filter") && !g.collectionWriteback(n, args[0]) {
		g.processConsumer(c, n, g.collectionValue(c, args[0], s), loop, publish, GrowingCollectionFilter, "array_filter")
	}
}

func scalarCollection(parts []growthPart) bool {
	for _, part := range parts {
		if part.arrayOnly && !part.conditional && !part.consumerUnsafe && part.location == "" && part.elements[part.path].scalar {
			return true
		}
	}
	return false
}

func (g *growthModel) splitFilterReadOnly(c *scanCallable, e syntax.Expr, s growthState) bool {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return false
	}
	if input, _, valid := g.growingSplitInput(c, call); valid {
		for _, part := range g.collectionValue(c, input, s) {
			if part.stringOnly && !part.conditional && !part.consumerUnsafe && part.location == "" {
				return true
			}
		}
	}
	args := scanArgs(call.Args)
	return len(args) == 1 && g.scan.builtin(c, call, "array_filter") && scalarCollection(g.collectionValue(c, args[0], s))
}
