// Package quadraticduplicatesearch implements the native QuadraticDuplicateSearch inspection.
package quadraticduplicatesearch

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "QuadraticDuplicateSearch" }

func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KForeach} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	outer := n.(*syntax.Foreach)
	if conditional(outer) {
		return
	}
	if outer.ByRef {
		return
	}
	inner, ok := astquery.SoleStatement(outer.Body).(*syntax.Foreach)
	if !ok || inner.ByRef {
		return
	}
	source := astquery.BareVariableName(outer.Expr)
	if source == "" || astquery.BareVariableName(inner.Expr) != source {
		return
	}
	left, right := astquery.BareVariableName(outer.Value), astquery.BareVariableName(inner.Value)
	k1, k2 := astquery.BareVariableName(outer.Key), astquery.BareVariableName(inner.Key)
	if source == left || source == right || source == k1 || source == k2 {
		return
	}
	if left == "" || right == "" || left == right || k1 == "" || k2 == "" || k1 == k2 || k1 == left || k1 == right || k2 == left || k2 == right {
		return
	}
	test, ok := astquery.SoleStatement(inner.Body).(*syntax.If)
	if !ok || len(test.ElseIfs) != 0 || test.Else != nil {
		return
	}
	and, ok := test.Cond.(*syntax.Binary)
	if !ok || and.Op.Kind != syntax.TBooleanAnd {
		return
	}
	keys, ok := and.Left.(*syntax.Binary)
	if !ok || keys.Op.Kind != syntax.TIsNotIdentical || !compares(keys, k1, k2) {
		return
	}
	eq, ok := and.Right.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical || !compares(eq, left, right) {
		return
	}
	ret, ok := astquery.SoleStatement(test.Body).(*syntax.Return)
	if !ok || ret.Expr == nil || !strings.EqualFold(string(ctx.File.Src[ret.Expr.Span().Start:ret.Expr.Span().End]), "true") {
		return
	}
	ctx.ReportNode(outer, "Track previously seen values: O(n²) duplicate searching can become expected O(n) with O(n) extra space for indexable scalar values.")
}

// compares reports whether comparison cmp has variables a and b as operands,
// written in either order.
func compares(cmp *syntax.Binary, a, b string) bool {
	_, _, ok := astquery.Operands(cmp, func(first, second syntax.Expr) bool {
		return astquery.BareVariableName(first) == a && astquery.BareVariableName(second) == b
	})
	return ok
}

// conditional reports whether n sits on a conditional path of its callable;
// such loops are not reported.
func conditional(n syntax.Node) bool {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.Case:
			return true
		}
	}
	return false
}
