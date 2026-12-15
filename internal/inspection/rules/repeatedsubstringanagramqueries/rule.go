// Package repeatedsubstringanagramqueries implements the native RepeatedSubstringAnagramQueries inspection.
package repeatedsubstringanagramqueries

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index substring byte counts: repeated anagram queries can become O(n + sigma q log n) time with O(n + sigma) auxiliary space."

type rule struct{}

// New constructs the substring anagram-query inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSubstringAnagramQueries" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := astquery.FunctionParts(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for index, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if index == 0 {
			want = "string"
		}
		if !ok || !strings.EqualFold(typ.Value, want) {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
	if values == queries {
		return
	}
	init := astquery.PlainAssignStmt(body.Stmts[0])
	if init == nil {
		return
	}
	out := astquery.BareVariableName(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || astquery.BareVariableName(outer.Expr) != queries {
		return
	}
	query := astquery.BareVariableName(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	locals := [2]string{}
	var materialized [2]syntax.Expr
	appendStatement := astquery.SoleStatement(outer.Body)
	if block, ok := outer.Body.(*syntax.Block); ok && len(block.Stmts) == 3 {
		for index := 0; index < 2; index++ {
			local := astquery.PlainAssignStmt(block.Stmts[index])
			if local == nil {
				return
			}
			name := astquery.BareVariableName(local.Var)
			if badName(name) || name == values || name == queries || name == out || name == query || (index == 1 && name == locals[0]) {
				return
			}
			locals[index] = name
			materialized[index] = local.Value
		}
		appendStatement = block.Stmts[2]
	}
	appendExpr := astquery.PlainAssignStmt(appendStatement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || astquery.BareVariableName(dst.Var) != out {
		return
	}
	equal, ok := syntax.UnwrapParens(appendExpr.Value).(*syntax.Binary)
	if !ok || equal.Op.Kind != syntax.TIsIdentical {
		return
	}
	side := func(index int, expr syntax.Expr) bool {
		counts := semanticquery.GlobalCallArgs(ctx, expr, "count_chars", 2)
		if len(counts) != 2 {
			return false
		}
		mode, ok := counts[1].(*syntax.Literal)
		if !ok || mode.LitKind != syntax.LitInt || mode.Raw != "1" {
			return false
		}
		sliceExpr := counts[0]
		if locals[0] != "" {
			if astquery.BareVariableName(sliceExpr) != locals[index] {
				return false
			}
			sliceExpr = materialized[index]
		}
		slice := semanticquery.GlobalCallArgs(ctx, sliceExpr, "substr", 3)
		offset := "0"
		if index == 1 {
			offset = "1"
		}
		return len(slice) == 3 && astquery.BareVariableName(slice[0]) == values && astquery.LiteralIndex(slice[1], query, offset) && astquery.LiteralIndex(slice[2], query, "2")
	}
	if _, _, ok := astquery.Operands(equal, func(first, second syntax.Expr) bool { return side(0, first) && side(1, second) }); !ok {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || astquery.BareVariableName(ret.Expr) != out {
		return
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{values, queries, out, query, locals[0], locals[1]} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(outer, message)
}
