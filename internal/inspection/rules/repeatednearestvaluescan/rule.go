// Package repeatednearestvaluescan implements the native RepeatedNearestValueScan inspection.
package repeatednearestvaluescan

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Sort nearest-value candidates once: O(n*q) scans can become O((n+q) log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the nearest-value scan inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedNearestValueScan" }
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}
func (rule) Semantic() {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func assign(s syntax.Stmt) *syntax.Assign {
	statement, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := statement.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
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

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for _, p := range params {
		if p.Var == nil || p.ByRef || p.Default != nil || p.Variadic {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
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
	loop, ok := outer.Body.(*syntax.Block)
	if !ok || len(loop.Stmts) != 4 {
		return
	}
	bestInit, distanceInit := assign(loop.Stmts[0]), assign(loop.Stmts[1])
	if bestInit == nil || distanceInit == nil {
		return
	}
	null, ok := bestInit.Value.(*syntax.ConstFetch)
	if !ok || null.Name == nil || !strings.EqualFold(null.Name.Value, "null") {
		return
	}
	if !semanticquery.ReadsGlobalConstant(ctx, distanceInit.Value, "PHP_INT_MAX") {
		return
	}
	best, distance := variable(bestInit.Var), variable(distanceInit.Var)
	inner, ok := loop.Stmts[2].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != values {
		return
	}
	value := variable(inner.Value)
	innerBody, ok := inner.Body.(*syntax.Block)
	if !ok || (len(innerBody.Stmts) != 1 && len(innerBody.Stmts) != 2) {
		return
	}
	candidate := ""
	direction := 0
	if len(innerBody.Stmts) == 2 {
		trial := assign(innerBody.Stmts[0])
		if trial == nil || absoluteDifference(ctx, trial.Value, value, query) == 0 {
			return
		}
		candidate = variable(trial.Var)
		if candidate == "" {
			return
		}
	}
	test, ok := innerBody.Stmts[len(innerBody.Stmts)-1].(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := test.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || variable(condition.Right) != distance {
		return
	}
	if candidate != "" {
		if variable(condition.Left) != candidate {
			return
		}
	} else {
		direction = absoluteDifference(ctx, condition.Left, value, query)
		if direction == 0 {
			return
		}
	}
	update, ok := test.Body.(*syntax.Block)
	if !ok || len(update.Stmts) != 2 {
		return
	}
	updateDistance, updateBest := assign(update.Stmts[0]), assign(update.Stmts[1])
	if updateDistance == nil || updateBest == nil || variable(updateDistance.Var) != distance || variable(updateBest.Var) != best || variable(updateBest.Value) != value {
		return
	}
	if candidate != "" {
		if variable(updateDistance.Value) != candidate {
			return
		}
	} else if absoluteDifference(ctx, updateDistance.Value, value, query) != direction {
		return
	}
	appendValue := assign(loop.Stmts[3])
	if appendValue == nil || variable(appendValue.Value) != best {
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
	names := []string{values, queries, out, query, best, distance, value}
	if candidate != "" {
		names = append(names, candidate)
	}
	for _, name := range names {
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

func absoluteDifference(ctx *analysis.Context, e syntax.Expr, value, query string) int {
	call, _ := semanticquery.GlobalCall(ctx, e, "abs")
	if call == nil {
		return 0
	}
	args := astquery.WrittenArguments(call.Args)
	if len(args) != 1 || args[0].Name != nil || args[0].ByRef || args[0].Unpack {
		return 0
	}
	difference, ok := args[0].Value.(*syntax.Binary)
	if !ok || difference.Op.Kind != syntax.TMinus {
		return 0
	}
	if variable(difference.Left) == value && variable(difference.Right) == query {
		return 1
	}
	if variable(difference.Left) == query && variable(difference.Right) == value {
		return 2
	}
	return 0
}
