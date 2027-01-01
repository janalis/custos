// Package cookiedeletionscopemismatch implements the native CookieDeletionScopeMismatch inspection.
package cookiedeletionscopemismatch

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Delete the cookie using its original path and domain."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "CookieDeletionScopeMismatch" }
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
	value, vk := semanticquery.NativeString(ctx, semanticquery.CallArgument(call.Args, 1, "value"))
	expiry, ok := semanticquery.CookieSetting(ctx, call, 2, "expires")
	expires, knownExpiry := semanticquery.NativeInt(ctx, expiry)
	if !known || !vk || value != "" || !ok || !knownExpiry || expires <= 0 || expires > 1 {
		return
	}
	stmt, ok := call.Parent().(*syntax.ExprStmt)
	if !ok {
		return
	}
	prev, ok := astquery.PrevStmtNoDoc(ctx.File, stmt)
	if !ok {
		return
	}
	st, ok := prev.(*syntax.ExprStmt)
	if !ok {
		return
	}
	first, ok := st.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	firstName := semanticquery.NativeBuiltinName(ctx, first)
	if firstName != "setcookie" && firstName != "setrawcookie" {
		return
	}
	stored, sk := semanticquery.NativeString(ctx, semanticquery.CallArgument(first.Args, 0, "name"))
	content, ck := semanticquery.NativeString(ctx, semanticquery.CallArgument(first.Args, 1, "value"))
	if !sk || !ck || content == "" || stored != cookie {
		return
	}
	path, domain, scoped := scope(ctx, call)
	oldPath, oldDomain, oldScoped := scope(ctx, first)
	if !scoped || !oldScoped {
		return
	}
	if differs(path, oldPath) || differs(cookieDomain(domain), cookieDomain(oldDomain)) {
		ctx.ReportNode(call, message)
	}
}

// scope returns the path and domain of a cookie setter, empty when omitted;
// ok is false unless both are proven.
func scope(ctx *analysis.Context, c *syntax.FuncCall) (path, domain string, ok bool) {
	pathArg, pathRead := semanticquery.CookieSetting(ctx, c, 3, "path")
	domainArg, domainRead := semanticquery.CookieSetting(ctx, c, 4, "domain")
	path, pathKnown := scopePart(ctx, pathArg)
	domain, domainKnown := scopePart(ctx, domainArg)
	return path, domain, pathRead && domainRead && pathKnown && domainKnown
}

// scopePart returns the literal text of a path or domain setting; an omitted
// setting is the empty string, which PHP also treats as "not sent".
func scopePart(ctx *analysis.Context, e syntax.Expr) (string, bool) {
	if e == nil {
		return "", true
	}
	return semanticquery.NativeString(ctx, e)
}

// cookieDomain folds the spellings browsers treat as one domain.
func cookieDomain(domain string) string {
	return strings.TrimPrefix(strings.ToLower(domain), ".")
}

// differs reports two explicit, different values. An omitted value falls back
// to a request-dependent default and is never a proven mismatch.
func differs(a, b string) bool {
	return a != "" && b != "" && a != b
}
