// Package repeatedrangepredecessorscan implements the native RepeatedRangePredecessorScan inspection.
package repeatedrangepredecessorscan

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space."

type rule struct{}

// New constructs the repeated range-predecessor inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangePredecessorScan" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func queryIndex(e syntax.Expr, query, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != query {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
	if values == queries {
		return
	}
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || (len(queryBody.Stmts) != 3 && len(queryBody.Stmts) != 4) {
		return
	}
	statements := queryBody.Stmts
	zero := assign(statements[0])
	innerAt, appendAt := 1, 2
	materialized := ""
	var sliceExpr syntax.Expr
	if len(statements) == 4 {
		first, second := assign(statements[0]), assign(statements[1])
		if first == nil || second == nil {
			return
		}
		local := first
		zero = second
		if syntax.IsNullConst(first.Value) {
			zero, local = first, second
		}
		materialized = variable(local.Var)
		if badName(materialized) {
			return
		}
		sliceExpr = local.Value
		innerAt, appendAt = 2, 3
	}
	if zero == nil {
		return
	}
	counter := variable(zero.Var)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !syntax.IsNullConst(zero.Value) {
		return
	}
	inner, ok := statements[innerAt].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	if materialized != "" {
		if variable(inner.Expr) != materialized {
			return
		}
	} else {
		sliceExpr = inner.Expr
	}
	slice := args(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != values || !queryIndex(slice[1], query, "0") || !queryIndex(slice[2], query, "1") {
		return
	}
	value := variable(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter {
		return
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := syntax.UnwrapParens(test.Cond).(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TBooleanAnd {
		return
	}
	threshold, ok := syntax.UnwrapParens(condition.Left).(*syntax.Binary)
	if !ok || threshold.Op.Kind != syntax.TIsSmallerOrEqual || variable(threshold.Left) != value || !queryIndex(threshold.Right, query, "2") {
		return
	}
	choice, ok := syntax.UnwrapParens(condition.Right).(*syntax.Binary)
	if !ok || choice.Op.Kind != syntax.TBooleanOr {
		return
	}
	null, ok := syntax.UnwrapParens(choice.Left).(*syntax.Binary)
	if !ok || null.Op.Kind != syntax.TIsIdentical {
		return
	}
	if unset, ok := astquery.ComparedTo(null, syntax.IsNullConst); !ok || variable(unset) != counter {
		return
	}
	less, ok := syntax.UnwrapParens(choice.Right).(*syntax.Binary)
	if !ok || less.Op.Kind != syntax.TGreater || variable(less.Left) != value || variable(less.Right) != counter {
		return
	}
	save := assign(only(test.Body))
	if save == nil || variable(save.Var) != counter || variable(save.Value) != value {
		return
	}
	appendExpr := assign(statements[appendAt])
	if appendExpr == nil || variable(appendExpr.Value) != counter {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	if materialized != "" {
		for _, role := range []string{values, queries, out, query, counter, value} {
			if materialized == role {
				return
			}
		}
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{values, queries, out, query, counter, value, materialized} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(outer, message)
}

func callable(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch fn := n.(type) {
	case *syntax.Function:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Method:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Closure:
		return fn.Body, fn.Params, fn.ByRef
	}
	return nil, nil, true
}

func args(ctx *analysis.Context, e syntax.Expr, name string, n int) []syntax.Expr {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return nil
	}
	call, _ = semanticquery.GlobalCall(ctx, call, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != n {
		return nil
	}
	out := make([]syntax.Expr, 0, n)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return nil
		}
		out = append(out, a.Value)
	}
	return out
}
