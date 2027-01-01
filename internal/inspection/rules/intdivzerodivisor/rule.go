// Package intdivzerodivisor implements the native IntdivZeroDivisor inspection.
package intdivzerodivisor

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Supply a nonzero integer divisor."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "IntdivZeroDivisor" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	c := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, c, "intdiv") {
		return
	}
	divisor := semanticquery.CallArgument(c.Args, 1, "num2")
	v, k := semanticquery.NativeInt(ctx, divisor)
	if k && v == 0 {
		ctx.ReportNode(c, message)
	}
}
