// Package contentrangelengthmismatch implements the native ContentRangeLengthMismatch inspection.
package contentrangelengthmismatch

import (
	"regexp"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Match the body to the inclusive byte range."

type rule struct{}

// New returns the ContentRangeLengthMismatch inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "ContentRangeLengthMismatch" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.FuncCall)
	key, value, _, known := semanticquery.LiteralHeader(ctx, c)
	if !known || key != "content-range" {
		return
	}
	m := byteRange.FindStringSubmatch(value)
	if len(m) == 0 {
		return
	}
	a, ak := semanticquery.ParseDecimalLength(m[1])
	b, bk := semanticquery.ParseDecimalLength(m[2])
	total, tk := semanticquery.ParseDecimalLength(m[3])
	if !ak || !bk || !tk || a > b || b >= total {
		return
	}
	response := semanticquery.ResponseStateAt(ctx, c)
	if response.Final && response.Status == 206 && response.BodyKnown && response.BodyLength != b-a+1 {
		ctx.ReportNode(c, message)
	}
}

var byteRange = regexp.MustCompile(`(?i)^bytes (\d+)-(\d+)/(\d+)$`)
