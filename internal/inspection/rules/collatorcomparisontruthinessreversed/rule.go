// Package collatorcomparisontruthinessreversed implements the native CollatorComparisonTruthinessReversed inspection.
package collatorcomparisontruthinessreversed

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Compare collation results explicitly."

type rule struct{}

// New returns the CollatorComparisonTruthinessReversed inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "CollatorComparisonTruthinessReversed" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KMethodCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if !flowquery.Reachable(ctx.File, n, syntax.EnclosingVariableScopeIn(ctx.File, n)) {
		return
	}
	c := n.(*syntax.MethodCall)
	if !semanticquery.NativeMethod(ctx, c, "Collator", "compare") {
		return
	}
	if semanticquery.DirectCondition(c) {
		ctx.ReportNode(c, message)
		return
	}
	p, _ := astquery.ParentSkipParens(c)
	if b, ok := p.(*syntax.Binary); ok && (b.Op.Kind == syntax.TIsEqual || b.Op.Kind == syntax.TIsIdentical) {
		// The call is one operand; the constant may sit on either side.
		if isTrue(b.Left) || isTrue(b.Right) {
			ctx.ReportNode(b, message)
		}
	}
}

func isTrue(e syntax.Node) bool {
	truth, known := astquery.BoolConst(e)
	return known && truth
}
