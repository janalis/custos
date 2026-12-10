// Package transferencodingwithcontentlength implements the native TransferEncodingWithContentLength inspection.
package transferencodingwithcontentlength

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Choose a single HTTP message framing mechanism."

type rule struct{}

// New returns the TransferEncodingWithContentLength inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "TransferEncodingWithContentLength" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.FuncCall)
	key, _, _, known := semanticquery.LiteralHeader(ctx, c)
	if !known || (key != "content-length" && key != "transfer-encoding") {
		return
	}
	response := semanticquery.ResponseStateAt(ctx, c)
	if response.HasLength && response.HasTransfer {
		ctx.ReportNode(c, message)
	}
}
