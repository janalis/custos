// Package repeatedgroupedextremum implements the native RepeatedGroupedExtremum inspection.
package repeatedgroupedextremum

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedGroupedExtremum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	outer, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	ctx.ReportNode(outer, "Find extrema by group once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; preserve strict groups and empty-match exceptions.")
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func sole(n syntax.Stmt) syntax.Stmt {
	if b, ok := n.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return n
}

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.Foreach, bool) {
	file := ctx.File
	var no *syntax.Foreach
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(file, fn.Body.Span()) {
		return no, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return no, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return no, false
		}
	}
	if hasTicks(file) {
		return no, false
	}
	observable := false
	syntax.Inspect(fn.Body, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && syntax.Superglobal(v.Name) {
			observable = true
		}
		return !observable
	})
	if observable {
		return no, false
	}
	init, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	assign, ok := init.Expr.(*syntax.Assign)
	if !ok || assign.ByRef || assign.Op.Kind != syntax.TEqual {
		return no, false
	}
	empty, ok := assign.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return no, false
	}
	out := variable(assign.Var)
	if out == "" {
		return no, false
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != fn.Params[0].Var.Name {
		return no, false
	}
	outerBody, ok := outer.Body.(*syntax.Block)
	if !ok || len(outerBody.Stmts) != 3 {
		return no, false
	}
	countInit, ok := outerBody.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	countAssign, ok := countInit.Expr.(*syntax.Assign)
	if !ok || countAssign.ByRef || countAssign.Op.Kind != syntax.TEqual {
		return no, false
	}
	counter := variable(countAssign.Var)
	matchInit, ok := countAssign.Value.(*syntax.Array)
	if !ok || len(matchInit.Items) != 0 {
		return no, false
	}

	inner, ok := outerBody.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != fn.Params[1].Var.Name {
		return no, false
	}
	seen := map[string]bool{}
	for _, name := range []string{out, counter, fn.Params[0].Var.Name, fn.Params[1].Var.Name, variable(outer.Value), variable(inner.Value)} {
		if name == "" || seen[name] {
			return no, false
		}
		seen[name] = true
	}
	test, ok := sole(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return no, false
	}
	eq, ok := test.Cond.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return no, false
	}
	read, _, ok := astquery.Operands(eq, func(_, second syntax.Expr) bool { return variable(second) == variable(outer.Value) })
	if !ok {
		return no, false
	}
	fetch, ok := read.(*syntax.ArrayDimFetch)
	if !ok || variable(fetch.Var) != variable(inner.Value) {
		return no, false
	}
	if field, ok := fetch.Dim.(*syntax.Literal); !ok || field.LitKind != syntax.LitString {
		return no, false
	}
	stmt, ok := sole(test.Body).(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	add, ok := stmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TEqual {
		return no, false
	}
	appendTarget, ok := add.Var.(*syntax.ArrayDimFetch)
	if !ok || appendTarget.Dim != nil || variable(appendTarget.Var) != counter {
		return no, false
	}

	amountFetch, ok := add.Value.(*syntax.ArrayDimFetch)
	if !ok || variable(amountFetch.Var) != variable(inner.Value) {
		return no, false
	}
	if amount, ok := amountFetch.Dim.(*syntax.Literal); !ok || amount.LitKind != syntax.LitString {
		return no, false
	}

	output, ok := outerBody.Stmts[2].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	outputAssign, ok := output.Expr.(*syntax.Assign)
	if !ok || outputAssign.ByRef || outputAssign.Op.Kind != syntax.TEqual {
		return no, false
	}
	call, _ := semanticquery.GlobalCall(ctx, outputAssign.Value, "min", "max")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return no, false
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != counter {
		return no, false
	}
	group, ok := outputAssign.Var.(*syntax.ArrayDimFetch)
	if !ok || variable(group.Var) != out || variable(group.Dim) != variable(outer.Value) {
		return no, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return no, false
	}
	return outer, true
}

type ticksKey struct{}

func hasTicks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
