// Package repeatedrectanglesum implements the native RepeatedRectangleSum inspection.
package repeatedrectanglesum

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space."

type rule struct{}

// New constructs the repeated rectangle-sum inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRectangleSum" }
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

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

func callable(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch f := n.(type) {
	case *syntax.Function:
		return f.Body, f.Params, f.ByRef
	case *syntax.Method:
		return f.Body, f.Params, f.ByRef
	case *syntax.Closure:
		return f.Body, f.Params, f.ByRef
	}
	return nil, nil, true
}

func queryIndex(e syntax.Expr, name, raw string) bool {
	d, ok := e.(*syntax.ArrayDimFetch)
	if !ok || d.Curly || variable(d.Var) != name {
		return false
	}
	i, ok := d.Dim.(*syntax.Literal)
	return ok && i.LitKind == syntax.LitInt && i.Raw == raw
}

func loopIndex(loop *syntax.For, query, start, end string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || !queryIndex(init.Value, query, start) {
		return ""
	}
	index := variable(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TIsSmallerOrEqual || variable(cond.Left) != index || !queryIndex(cond.Right, query, end) {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return ""
	}
	return index
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || body == nil || len(body.Stmts) != 3 || len(params) != 2 {
		return
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	matrix, queries := params[0].Var.Name, params[1].Var.Name
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return
	}
	out := variable(init.Var)
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || len(queryBody.Stmts) != 3 {
		return
	}
	zero := assign(queryBody.Stmts[0])
	if zero == nil {
		return
	}
	literal, ok := zero.Value.(*syntax.Literal)
	if !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	sum := variable(zero.Var)
	rows, ok := queryBody.Stmts[1].(*syntax.For)
	if !ok {
		return
	}
	row := loopIndex(rows, query, "0", "2")
	if row == "" {
		return
	}
	cols, ok := only(rows.Body).(*syntax.For)
	if !ok {
		return
	}
	col := loopIndex(cols, query, "1", "3")
	if col == "" {
		return
	}
	addition, ok := only(cols.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	add, ok := addition.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || variable(add.Var) != sum {
		return
	}
	cell, ok := add.Value.(*syntax.ArrayDimFetch)
	if !ok || cell.Curly || variable(cell.Dim) != col {
		return
	}
	matrixRow, ok := cell.Var.(*syntax.ArrayDimFetch)
	if !ok || matrixRow.Curly || variable(matrixRow.Var) != matrix || variable(matrixRow.Dim) != row {
		return
	}
	appendValue := assign(queryBody.Stmts[2])
	if appendValue == nil || variable(appendValue.Value) != sum {
		return
	}
	destination, ok := appendValue.Var.(*syntax.ArrayDimFetch)
	if !ok || destination.Curly || destination.Dim != nil || variable(destination.Var) != out {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	roles := map[string]bool{}
	for _, name := range []string{matrix, queries, out, query, sum, row, col} {
		if name == "" || name == "this" || syntax.Superglobal(name) || roles[name] {
			return
		}
		roles[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil || roles[use.Var.Name] {
				return
			}
		}
	}
	ctx.ReportNode(outer, message)
}
