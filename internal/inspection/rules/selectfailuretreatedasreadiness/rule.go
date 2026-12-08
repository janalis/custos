// Package selectfailuretreatedasreadiness implements the native SelectFailureTreatedAsReadiness inspection.
package selectfailuretreatedasreadiness

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
)

const message = "Handle selection failure before processing ready streams."

type rule struct{}

// New returns the SelectFailureTreatedAsReadiness inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SelectFailureTreatedAsReadiness" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KBinary} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	b := n.(*syntax.Binary)
	if b.Op.Kind != syntax.TIsNotIdentical {
		return
	}
	result, _, ok := astquery.Operands(b, func(result, constant syntax.Expr) bool {
		value, ok := semanticquery.NativeInt(ctx, constant)
		if !ok || value != 0 {
			return false
		}
		call, ok := semanticquery.NativeValue(ctx, result).(*syntax.FuncCall)
		return ok && semanticquery.NativeBuiltin(ctx, call, "stream_select")
	})
	if !ok || failureExcluded(ctx, result) {
		return
	}
	ctx.ReportNode(b, message)
}

// failureExcluded reports whether a test of the same stored result already
// ruled failure out before the readiness comparison runs.
// Direct calls never qualify: a second call is a different result.
func failureExcluded(ctx *analysis.Context, result syntax.Expr) bool {
	if _, ok := syntax.UnwrapParens(result).(*syntax.Variable); !ok {
		return false
	}
	return semanticquery.NativeFailureExcluded(ctx, result, types.Of("int", "false"), "false")
}
