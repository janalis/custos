// Package samesitenonewithoutsecure implements the native SameSiteNoneWithoutSecure inspection.
package samesitenonewithoutsecure

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Use a Secure cookie with SameSite None."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SameSiteNoneWithoutSecure" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	c := n.(*syntax.FuncCall)
	name := semanticquery.NativeBuiltinName(ctx, c)
	if name != "setcookie" || ctx.PHP.Below(phpversion.PHP73) {
		return
	}
	option, _ := semanticquery.CookieSetting(ctx, c, -1, "samesite")
	site, known := semanticquery.NativeString(ctx, option)
	if !known || !strings.EqualFold(site, "none") {
		return
	}
	// Only the options array sets SameSite, so every key of it is known.
	if secure, _ := semanticquery.CookieSetting(ctx, c, 5, "secure"); secure != nil {
		if truth, known := semanticquery.NativeTruth(ctx, secure); !known || truth {
			return
		}
	}
	ctx.ReportNode(c, message)
}
