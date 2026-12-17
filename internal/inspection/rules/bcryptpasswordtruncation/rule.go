// Package bcryptpasswordtruncation implements the native BcryptPasswordTruncation inspection.
package bcryptpasswordtruncation

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Keep bcrypt input within its supported byte length."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "BcryptPasswordTruncation" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.PHP.Below(phpversion.PHP55) {
		return
	}
	call := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, call, "password_hash") || semanticquery.InTestContext(ctx, call) { // E3
		return
	}
	algorithm, ok := syntax.UnwrapParens(semanticquery.CallArgument(call.Args, 1, "algo")).(*syntax.ConstFetch)
	if !ok || semanticquery.GlobalConstName(ctx, algorithm) != "PASSWORD_BCRYPT" {
		return
	}
	password := semanticquery.CallArgument(call.Args, 0, "password")
	size, known := semanticquery.NativeByteLength(ctx, password)
	if known && size > 72 {
		ctx.ReportNode(password, message)
	}
}
