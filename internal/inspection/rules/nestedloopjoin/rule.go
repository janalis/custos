// Package nestedloopjoin implements the native NestedLoopJoin inspection.
package nestedloopjoin

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "NestedLoopJoin" }

func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KForeach} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	outer := n.(*syntax.Foreach)
	if conditional(outer) {
		return
	}
	if outer.ByRef {
		return
	}
	inner, ok := only(outer.Body).(*syntax.Foreach)
	if !ok || inner.ByRef {
		return
	}
	first, second := variable(outer.Expr), variable(inner.Expr)
	left, right := variable(outer.Value), variable(inner.Value)
	if first == "" || second == "" || first == second || left == "" || right == "" || left == right || left == second {
		return
	}
	for _, name := range []string{variable(outer.Key), variable(inner.Key)} {
		if name != "" && (name == first || name == second || name == left || name == right) {
			return
		}
	}
	if first == left || first == right || second == left || second == right {
		return
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || len(test.ElseIfs) != 0 || test.Else != nil {
		return
	}
	eq, ok := test.Cond.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return
	}
	lhs, rhs, ok := astquery.Operands(eq, func(a, b syntax.Expr) bool {
		return field(a, left) && field(b, right)
	})
	if !ok {
		return
	}
	l, r := lhs.(*syntax.ArrayDimFetch), rhs.(*syntax.ArrayDimFetch)
	lk, ok := l.Dim.(*syntax.Literal)
	if !ok || lk.LitKind != syntax.LitString {
		return
	}
	rk, ok := r.Dim.(*syntax.Literal)
	if !ok || rk.LitKind != syntax.LitString {
		return
	}
	st, ok := only(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return
	}
	dst, ok := a.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil {
		return
	}
	out := variable(dst.Var)
	if out == "" || out == first || out == second || out == left || out == right {
		return
	}
	if out == variable(outer.Key) || out == variable(inner.Key) {
		return
	}
	pair, ok := a.Value.(*syntax.Array)
	if !ok || len(pair.Items) != 2 {
		return
	}
	for i, item := range pair.Items {
		if item == nil || item.Key != nil || item.ByRef || item.Unpack {
			return
		}
		want := left
		if i == 1 {
			want = right
		}
		if variable(item.Value) != want {
			return
		}
	}
	ctx.ReportNode(outer, "Index the inner collection into ordered buckets: O(n*m) matching can become expected O(n+m+k) with O(m) extra space; retain all k matches and strict key types.", indexedFix(ctx, outer, inner, l, r, out)...)
}

// field reports whether e reads a dimension of variable name.
func field(e syntax.Expr, name string) bool {
	d, ok := e.(*syntax.ArrayDimFetch)
	return ok && variable(d.Var) == name
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func only(body syntax.Stmt) syntax.Stmt {
	if b, ok := body.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return body
}

// Conditional fallback paths retain the original algorithm for unsupported
// values; they do not establish an indexable optimization opportunity.
func conditional(n syntax.Node) bool {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.Case:
			return true
		}
	}
	return false
}
