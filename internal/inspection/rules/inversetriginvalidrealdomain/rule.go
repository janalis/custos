// Package inversetriginvalidrealdomain implements the native InverseTrigInvalidRealDomain inspection.
package inversetriginvalidrealdomain

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Keep the inverse trigonometric argument within minus one and one."

type rule struct{}

// New returns the InverseTrigInvalidRealDomain inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "InverseTrigInvalidRealDomain" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.FuncCall)
	name := semanticquery.NativeBuiltinName(ctx, c)
	if name != "asin" && name != "acos" {
		return
	}
	arg := semanticquery.CallArgument(c.Args, 0, "num")
	value, known := semanticquery.NativeNumber(ctx, arg)
	if known && (value < -1 || value > 1) {
		ctx.ReportNode(c, message)
	}
}
