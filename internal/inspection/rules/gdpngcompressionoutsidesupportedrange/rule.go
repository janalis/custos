// Package gdpngcompressionoutsidesupportedrange implements the native GdPngCompressionOutsideSupportedRange inspection.
package gdpngcompressionoutsidesupportedrange

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Supply PNG compression between zero and nine."

type rule struct{}

// New returns the GdPngCompressionOutsideSupportedRange inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "GdPngCompressionOutsideSupportedRange" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	c := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, c, "imagepng") {
		return
	}
	arg := semanticquery.CallArgument(c.Args, 2, "quality")
	v, known := semanticquery.NativeContractInt(ctx, arg)
	if known && (v < -1 || v > 9) {
		ctx.ReportNode(n, message)
	}
}
