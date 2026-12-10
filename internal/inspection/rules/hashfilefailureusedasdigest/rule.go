// Package hashfilefailureusedasdigest implements the native
// HashFileFailureUsedAsDigest inspection.
package hashfilefailureusedasdigest

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/types"
)

const message = "Reject file hashing failure before using the digest."

type rule struct{}

// New returns the HashFileFailureUsedAsDigest inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "HashFileFailureUsedAsDigest" }
func (rule) Semantic()                {}
func (rule) Flow()                    {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall, syntax.KBinary} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	check(ctx, n, message)
}

// check reports n when it consumes a digest hash_file() may have failed to
// make: an operand from hash_file() whose false the flow facts, or the
// conditions guarding the read, do not exclude.
func check(ctx *analysis.Context, n syntax.Node, message string) {
	if ctx.File.Recovered() || !semanticquery.NativeCallbackReachable(ctx, n) {
		return
	}
	var inputs []syntax.Expr
	switch c := n.(type) {
	case *syntax.FuncCall:
		if !semanticquery.NativeBuiltin(ctx, c, "file_put_contents") {
			return
		}
		inputs = []syntax.Expr{semanticquery.CallArgument(c.Args, 1, "data")}
	case *syntax.Binary:
		if c.Op.Kind != syntax.TIsIdentical && c.Op.Kind != syntax.TIsNotIdentical {
			return
		}
		if _, ok := semanticquery.NativeString(ctx, c.Right); ok {
			inputs = append(inputs, c.Left)
		}
		if _, ok := semanticquery.NativeString(ctx, c.Left); ok {
			inputs = append(inputs, c.Right)
		}
	}
	for _, e := range inputs {
		if semanticquery.OriginCall(ctx, e, "hash_file") != nil && !semanticquery.NativeFailureExcluded(ctx, e, types.Of("string", "false"), "false") {
			ctx.ReportNode(n, message)
			return
		}
	}
}
