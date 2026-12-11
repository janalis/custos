// Package repeatedgroupeddistinctcount implements the native RepeatedGroupedDistinctCount inspection.
package repeatedgroupeddistinctcount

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
func (rule) ID() string               { return "RepeatedGroupedDistinctCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	shape, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	ctx.ReportNode(shape.outer, "Index distinct values by group: repeated row and membership scans can become expected O(n+m) time with O(m) auxiliary space; preserve strict values and zero counts.")
}

type groupedDistinct struct {
	outer *syntax.Foreach
	field *syntax.Literal
	value *syntax.Literal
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

func recognize(ctx *analysis.Context, fn *syntax.Function) (groupedDistinct, bool) {
	file := ctx.File
	no := groupedDistinct{}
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
	both, ok := test.Cond.(*syntax.Binary)
	if !ok || both.Op.Kind != syntax.TBooleanAnd {
		return no, false
	}
	eq, ok := both.Left.(*syntax.Binary)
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
	field, ok := fetch.Dim.(*syntax.Literal)
	if !ok || field.LitKind != syntax.LitString {
		return no, false
	}
	not, ok := both.Right.(*syntax.Unary)
	if !ok || not.Op.Kind != syntax.TExclaim {
		return no, false
	}
	member, _ := semanticquery.GlobalCall(ctx, not.Expr, "in_array")
	if member == nil || member.Args == nil || len(member.Args.Args) != 3 {
		return no, false
	}
	var args [3]*syntax.Arg
	for i, item := range member.Args.Args {
		arg, ok := item.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
			return no, false
		}
		args[i] = arg
	}
	strict, ok := args[2].Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(string(file.Src[strict.Span().Start:strict.Span().End]), "true") || variable(args[1].Value) != counter {
		return no, false
	}
	valueFetch, ok := args[0].Value.(*syntax.ArrayDimFetch)
	if !ok || variable(valueFetch.Var) != variable(inner.Value) {
		return no, false
	}
	value, ok := valueFetch.Dim.(*syntax.Literal)
	if !ok || value.LitKind != syntax.LitString {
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

	appended, ok := add.Value.(*syntax.ArrayDimFetch)
	if !ok || variable(appended.Var) != variable(inner.Value) {
		return no, false
	}
	appendedField, ok := appended.Dim.(*syntax.Literal)
	if !ok || appendedField.LitKind != syntax.LitString || appendedField.Raw != value.Raw {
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
	call, _ := semanticquery.GlobalCall(ctx, outputAssign.Value, "count")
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
	return groupedDistinct{outer, field, value}, true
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
