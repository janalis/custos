// Package gdjpegqualityoutsidesupportedrange implements the native GdJpegQualityOutsideSupportedRange inspection.
package gdjpegqualityoutsidesupportedrange

import (
	"github.com/janalis/custos/internal/inspection/analysis"

	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Supply JPEG quality between zero and 100."

type rule struct{}

// New returns the GdJpegQualityOutsideSupportedRange inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "GdJpegQualityOutsideSupportedRange" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	c := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, c, "imagejpeg") {
		return
	}
	quality := semanticquery.CallArgument(c.Args, 2, "quality")
	v, known := semanticquery.NativeContractInt(ctx, quality)
	if known && (v < -1 || v > 100) {
		ctx.ReportNode(n, message)
	}
}
