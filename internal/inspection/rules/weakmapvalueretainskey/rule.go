// Package weakmapvalueretainskey implements the native WeakMapValueRetainsKey inspection.
package weakmapvalueretainskey

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Store a value that does not retain the WeakMap key."

type rule struct{}

// New returns the WeakMapValueRetainsKey inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "WeakMapValueRetainsKey" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KAssign} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	// WeakMap exists from PHP 8.0; older targets cannot run this code.
	if ctx.PHP.Below(phpversion.PHP80) || !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	a := n.(*syntax.Assign)
	slot, ok := a.Var.(*syntax.ArrayDimFetch)
	if !ok || semanticquery.NativeConstruction(ctx, slot.Var, "WeakMap") == nil {
		return
	}
	retained := semanticquery.NativeSameValue(ctx, slot.Dim, a.Value)
	if arr := semanticquery.NativeArray(ctx, a.Value); arr != nil {
		for _, item := range arr.Items {
			if item != nil && semanticquery.NativeSameValue(ctx, slot.Dim, item.Value) {
				retained = true
			}
		}
	}
	if retained {
		ctx.ReportNode(a, message)
	}
}
