// Package sortusedfortopk implements the native SortUsedForTopK inspection.
package sortusedfortopk

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage."

type rule struct{}

// New constructs the sorted-prefix inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForTopK" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func positiveCount(e syntax.Expr) (int64, bool) {
	lit, ok := e.(*syntax.Literal)
	if !ok || lit.LitKind != syntax.LitInt || lit.Raw == "" || len(lit.Raw) > 19 || lit.Raw[0] < '1' || lit.Raw[0] > '9' {
		return 0, false
	}
	for _, c := range lit.Raw {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(lit.Raw, 10, 64)
	return v, err == nil
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 2 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	st, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := st.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if call == nil {
		return
	}
	operation := "sort"
	if descending, _ := semanticquery.GlobalCall(ctx, call, "rsort"); descending != nil {
		operation = "rsort"
	}
	sortArgs := semanticquery.GlobalCallArgs(ctx, call, operation, 1)
	if len(sortArgs) != 1 || astquery.BareVariableName(sortArgs[0]) != input {
		return
	}
	ret, ok := fn.Body.Stmts[1].(*syntax.Return)
	if !ok {
		return
	}
	slice := semanticquery.GlobalCallArgs(ctx, ret.Expr, "array_slice", 3)
	if len(slice) != 3 || astquery.BareVariableName(slice[0]) != input {
		return
	}
	zero, ok := slice[1].(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return
	}
	if _, ok := positiveCount(slice[2]); !ok {
		return
	}
	ctx.ReportNode(call, message)
}
