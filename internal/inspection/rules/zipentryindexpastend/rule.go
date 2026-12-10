// Package zipentryindexpastend implements the native ZipEntryIndexPastEnd inspection.
package zipentryindexpastend

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Use an existing ZIP entry index."

type rule struct{}

// New returns the ZipEntryIndexPastEnd inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "ZipEntryIndexPastEnd" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KMethodCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.MethodCall)
	valid := false
	for _, method := range []string{"getNameIndex", "statIndex", "getFromIndex", "deleteIndex", "getStreamIndex"} {
		valid = valid || semanticquery.NativeMethod(ctx, c, "ZipArchive", method)
	}
	if !valid {
		return
	}
	arg := semanticquery.CallArgument(c.Args, 0, "index")
	if v, ok := semanticquery.NativeInt(ctx, arg); ok && v < 0 && stableIndex(ctx, arg) {
		ctx.ReportNode(c, message)
		return
	}
	property, ok := syntax.UnwrapParens(arg).(*syntax.PropertyFetch)
	if !ok || !semanticquery.SameStableExpr(ctx, property.Var, c.Var) {
		return
	}
	name, ok := property.Name.(*syntax.Identifier)
	if ok && name.Value == "numFiles" {
		ctx.ReportNode(c, message)
	}
}

// stableIndex reports whether the value resolved for an index expression can
// be trusted. Value resolution reads a property as its declared default, so a
// property is not proof of the value passed at the call; a local must keep
// its resolved value (see semanticquery.StableLocalValue).
func stableIndex(ctx *analysis.Context, arg syntax.Expr) bool {
	switch syntax.UnwrapParens(arg).(type) {
	case *syntax.PropertyFetch, *syntax.StaticPropertyFetch:
		return false
	}
	return semanticquery.StableLocalValue(ctx, arg, semanticquery.LocalStability{})
}
