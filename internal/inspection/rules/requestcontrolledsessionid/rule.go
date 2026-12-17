// Package requestcontrolledsessionid implements the native RequestControlledSessionId inspection.
package requestcontrolledsessionid

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Generate session identifiers independently of request data."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RequestControlledSessionId" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, call, "session_id") {
		return
	}
	value := semanticquery.CallArgument(call.Args, 0, "id")
	if _, ok := semanticquery.RequestKey(ctx, value); ok {
		ctx.ReportNode(call, message)
	}
}
