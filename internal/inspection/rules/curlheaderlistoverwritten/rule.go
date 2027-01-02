// Package curlheaderlistoverwritten implements the native CurlHeaderListOverwritten inspection.
package curlheaderlistoverwritten

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Combine HTTP headers before setting the final list."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "CurlHeaderListOverwritten" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	c := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, c, "curl_exec") {
		return
	}
	h := semanticquery.CallArgument(c.Args, 0, "handle")
	writes, known := semanticquery.NativeCurlWrites(ctx, c, h)
	if !known {
		return
	}
	var earlier, latest syntax.Expr
	for _, w := range writes {
		if !w.Must {
			return
		}
		if w.Name == "CURLOPT_HTTPHEADER" {
			earlier, latest = latest, w.Value
		}
	}
	auth, known := authorization(ctx, latest)
	if !known || auth {
		return
	}
	auth, known = authorization(ctx, earlier)
	if known && auth {
		ctx.ReportNode(latest, message)
	}
}

func authorization(ctx *analysis.Context, e syntax.Expr) (bool, bool) {
	entries, known := semanticquery.NativeArrayEntries(ctx, e)
	if !known || len(entries) == 0 {
		return false, false
	}
	found := false
	for _, value := range entries {
		s, known := semanticquery.NativeString(ctx, value)
		if !known {
			return false, false
		}
		parts := strings.SplitN(s, ":", 2)
		if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), "Authorization") {
			found = true
		}
	}
	return found, true
}
