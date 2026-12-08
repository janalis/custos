// Package filepermissionfailurepassespolicy implements the native FilePermissionFailurePassesPolicy inspection.
package filepermissionfailurepassespolicy

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
)

const message = "Reject permission lookup failure before checking bits."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "FilePermissionFailurePassesPolicy" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KBinary} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	b := n.(*syntax.Binary)
	if b.Op.Kind != syntax.TIsIdentical && b.Op.Kind != syntax.TIsEqual {
		return
	}
	var mask *syntax.Binary
	if _, _, ok := astquery.Operands(b, func(masked, constant syntax.Expr) bool {
		zero, k := semanticquery.NativeInt(ctx, constant)
		var ok bool
		mask, ok = syntax.UnwrapParens(masked).(*syntax.Binary)
		return k && zero == 0 && ok && mask.Op.Kind == syntax.TAmpersand
	}); !ok {
		return
	}
	// `$perms & 0002` or `0002 & $perms`: the mask is commutative.
	perms, _, ok := astquery.Operands(mask, func(_, bitsExpr syntax.Expr) bool {
		bits, known := semanticquery.NativeInt(ctx, bitsExpr)
		return known && bits != 0
	})
	if !ok || !semanticquery.UnaliasedLocal(ctx, perms, n) {
		return
	}
	c, ck := semanticquery.NativeLocalBuiltinResult(ctx, perms, "false", "fileperms").(*syntax.FuncCall)
	if !ck || !semanticquery.NativeBuiltin(ctx, c, "fileperms") || semanticquery.NativeFailureExcludedSingle(ctx, perms, types.Of("int", "false"), "false") {
		return
	}
	branch, ok := b.Parent().(*syntax.If)
	if ok && semanticquery.TerminalOutcome(ctx, branch.Body, true) {
		ctx.ReportNode(b, message)
	}
}
