// Package jsonforceobjectchangesnestedlists implements the native JsonForceObjectChangesNestedLists inspection.
package jsonforceobjectchangesnestedlists

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Preserve nested list representation during JSON encoding."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "JsonForceObjectChangesNestedLists" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	if !semanticquery.NativeBuiltin(ctx, call, "json_encode") {
		return
	}
	flags := semanticquery.CallArgument(call.Args, 1, "flags")
	yes, known := semanticquery.NativeFlag(ctx, flags, 16)
	if !known || !yes {
		return
	}
	if nested(ctx, semanticquery.CallArgument(call.Args, 0, "value"), false, 0) {
		ctx.ReportNode(flags, message)
	}
}

func nested(ctx *analysis.Context, e syntax.Expr, child bool, depth int) bool {
	if depth > 16 {
		return false
	}
	entries, known := semanticquery.NativeArrayEntries(ctx, e)
	if !known {
		return false
	}
	if child && isList(ctx, semanticquery.NativeArray(ctx, e)) {
		return true
	}
	for _, item := range entries {
		if nested(ctx, item, true, depth+1) {
			return true
		}
	}
	return false
}

// isList reports whether the literal builds a nonempty array whose keys are
// 0..n-1 in insertion order, which is what json_encode emits as a JSON array.
// An overwrite keeps the position of the first occurrence of its key, so
// every key must be either the next unused index or an already inserted one.
func isList(ctx *analysis.Context, a *syntax.Array) bool {
	next := int64(0)
	for _, item := range a.Items {
		if item.Key != nil {
			key, _ := semanticquery.NativeArrayKey(ctx, item.Key)
			if !strings.HasPrefix(key, "i:") {
				return false
			}
			n, _ := strconv.ParseInt(key[2:], 10, 64)
			if n < 0 || n > next {
				return false
			}
			if n < next {
				continue
			}
		}
		next++
	}
	return next > 0
}
