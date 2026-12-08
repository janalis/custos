// Package umasksetterreturnmisread implements the native UmaskSetterReturnMisread inspection.
package umasksetterreturnmisread

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Read the new mask with a separate umask call."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "UmaskSetterReturnMisread" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KBinary} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	b := n.(*syntax.Binary)
	if b.Op.Kind != syntax.TIsNotIdentical {
		return
	}
	if _, _, ok := astquery.Operands(b, func(call, mask syntax.Expr) bool {
		c, ok := syntax.UnwrapParens(call).(*syntax.FuncCall)
		if !ok || !semanticquery.NativeBuiltin(ctx, c, "umask") {
			return false
		}
		set, k := semanticquery.NativeInt(ctx, semanticquery.CallArgument(c.Args, 0, "mask"))
		expected, ek := semanticquery.NativeInt(ctx, mask)
		return k && ek && set != 0 && set == expected
	}); !ok {
		return
	}
	branch, ok := b.Parent().(*syntax.If)
	if ok && semanticquery.TerminalOutcome(ctx, branch.Body, false) {
		ctx.ReportNode(b, message)
	}
}
