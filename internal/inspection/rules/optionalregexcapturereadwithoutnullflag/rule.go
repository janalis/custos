// Package optionalregexcapturereadwithoutnullflag implements the native OptionalRegexCaptureReadWithoutNullFlag inspection.
package optionalregexcapturereadwithoutnullflag

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
)

const message = "Guard the unmatched optional capture or request null placeholders."

type rule struct{}

// New returns the OptionalRegexCaptureReadWithoutNullFlag inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "OptionalRegexCaptureReadWithoutNullFlag" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KArrayDimFetch} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fetch := n.(*syntax.ArrayDimFetch)
	if !astquery.StableArrayRead(ctx.File, fetch) {
		return
	}
	variable, ok := fetch.Var.(*syntax.Variable)
	if !ok {
		return
	}
	index, known := semanticquery.NativeInt(ctx, fetch.Dim)
	if !known || index < 1 || guarded(ctx, fetch) {
		return
	}
	c := semanticquery.PriorRegexMatch(ctx, fetch, variable, "preg_match")
	if c == nil {
		return
	}
	flags := semanticquery.CallArgument(c.Args, 3, "flags")
	if flags != nil {
		value, known := semanticquery.NativeInt(ctx, flags)
		if !known || value != 0 {
			return
		}
	}
	matches, captures, known := semanticquery.LiteralRegexMatches(ctx, c)
	if !known || len(matches) == 0 || index > int64(captures) {
		return
	}
	indices := matches[0]
	if indices[index*2] != -1 {
		return
	}
	for i := int(index + 1); i <= captures; i++ {
		if indices[i*2] != -1 {
			return
		}
	}
	ctx.ReportNode(fetch, message)
}

// guarded reports reads that cannot observe the absent capture: existence
// probes, by-reference binds, and reads only evaluated once a test has
// established the capture (its narrowed type, with null standing for the
// absent capture, rules null out).
func guarded(ctx *analysis.Context, fetch *syntax.ArrayDimFetch) bool {
	for child, p := syntax.Node(fetch), fetch.Parent(); p != nil; child, p = p, p.Parent() {
		switch x := p.(type) {
		case *syntax.Isset, *syntax.Empty:
			return true
		case *syntax.Assign:
			if x.ByRef && x.Value == child {
				return true
			}
		case *syntax.ArrayItem:
			// Only the value is bound; a key is read as usual.
			if x.ByRef && x.Value == child {
				return true
			}
		case *syntax.Binary:
			if x.Left == child && x.Op.Kind == syntax.TCoalesce {
				return true
			}
		}
		if _, ok := p.(syntax.Stmt); ok {
			break
		}
	}
	return semanticquery.NativeNarrowedExcludes(ctx, fetch, types.Of("string", "null"), "null")
}
