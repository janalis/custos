// Package authenticationcookieallowsscriptaccess implements the native AuthenticationCookieAllowsScriptAccess inspection.
package authenticationcookieallowsscriptaccess

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Enable HttpOnly for the authentication cookie."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "AuthenticationCookieAllowsScriptAccess" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	name := semanticquery.NativeBuiltinName(ctx, call)
	if name != "setcookie" && name != "setrawcookie" {
		return
	}
	cookie, known := semanticquery.NativeString(ctx, semanticquery.CallArgument(call.Args, 0, "name"))
	if !known {
		return
	}
	auth := false
	for _, name := range ctx.List("authenticationCookies") {
		if name == cookie {
			auth = true
		}
	}
	if !auth {
		return
	}
	http, ok := semanticquery.CookieSetting(ctx, call, 6, "httponly")
	if !ok || http == nil {
		return
	}
	value, known := semanticquery.NativeTruth(ctx, http)
	if known && !value {
		ctx.ReportNode(http, message)
	}
}
