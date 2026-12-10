// Package csvdelimiterinvalidbytelength implements the native CsvDelimiterInvalidByteLength inspection.
package csvdelimiterinvalidbytelength

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Use a one-byte CSV separator."

type rule struct{}

// New returns the CsvDelimiterInvalidByteLength inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "CsvDelimiterInvalidByteLength" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall, syntax.KMethodCall} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	args, pos, name, ok := semanticquery.NativeCSVSignature(ctx, n)
	if !ok {
		return
	}
	value, known := semanticquery.NativeString(ctx, semanticquery.CallArgument(args, pos, name))
	if known && len(value) != 1 {
		ctx.ReportNode(n, message)
	}
}
