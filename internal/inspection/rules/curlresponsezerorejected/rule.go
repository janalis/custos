// Package curlresponsezerorejected implements the native
// CurlResponseZeroRejected inspection.
package curlresponsezerorejected

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Compare cURL transport failure strictly with false."

type rule struct{}

// New returns the CurlResponseZeroRejected inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "CurlResponseZeroRejected" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	c, ok := n.(*syntax.FuncCall)
	if !ok || !semanticquery.NativeBuiltin(ctx, c, "curl_exec") || semanticquery.FailureBranch(c) == nil {
		return
	}
	if curlResponseReturned(ctx, c, semanticquery.CallArgument(c.Args, 0, "handle")) {
		ctx.ReportNode(c, message)
	}
}

// curlResponseReturned replays every dominating option write on the handle in
// source order. Only a state whose last relevant write is a truthy
// RETURNTRANSFER proves that curl_exec() yields the body.
func curlResponseReturned(ctx *analysis.Context, at syntax.Node, handle syntax.Expr) bool {
	proven := false
	for _, event := range semanticquery.ScopeCallEvents(ctx, at) {
		c, ok := event.(*syntax.FuncCall)
		if !ok || c.Span().End >= at.Span().Start || !semanticquery.SameStableLocal(ctx, semanticquery.CallArgument(c.Args, 0, "handle"), handle) {
			continue
		}
		if !semanticquery.NativeDominates(c, at) {
			return false
		}
		switch semanticquery.NativeBuiltinName(ctx, c) {
		case "curl_setopt", "curl_setopt_array":
		default:
			return false
		}
		writes, listed := semanticquery.CurlWrites(ctx, c)
		proven = proven && listed
		for _, w := range writes {
			proven = curlResponseWrite(ctx, proven, w)
		}
	}
	return proven
}

// curlResponseWrite applies one option write. An option that is not a builtin
// constant may be anything, and a replaced write sink makes curl_exec() return
// a boolean again.
func curlResponseWrite(ctx *analysis.Context, proven bool, w semanticquery.CurlWrite) bool {
	switch w.Name {
	case "CURLOPT_RETURNTRANSFER":
		enabled, known := semanticquery.NativeTruth(ctx, w.Value)
		return known && enabled
	case "", "CURLOPT_FILE", "CURLOPT_WRITEFUNCTION":
		return false
	}
	return proven
}
