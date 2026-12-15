package repeatedmembershipfilter

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

func checkRegion(ctx *analysis.Context, call *syntax.FuncCall) {
	if filter, _ := semanticquery.GlobalCall(ctx, call, "array_filter"); filter != nil {
		checkArrow(ctx, filter)
		return
	}
	if filterLoopCandidate(ctx, call) == nil {
		return
	}
	ctx.ReportNode(call, message)
}

func filterLoopCandidate(ctx *analysis.Context, call *syntax.FuncCall) *syntax.Foreach {
	args := semanticquery.StrictMembershipArguments(ctx, call)
	if len(args) != 3 || !ctx.TypeOf(args[1].Value).IsArrayLike() {
		return nil
	}
	var loop *syntax.Foreach
	for p := call.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if x, ok := p.(*syntax.Foreach); ok {
			loop = x
			break
		}
	}
	if loop == nil || loop.ByRef {
		return nil
	}
	for p := loop.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		switch p.(type) {
		case *syntax.If, *syntax.ElseIf, *syntax.Else, *syntax.Case:
			return nil
		}
	}

	// The original canonical function dispatch owns its existing finding.
	if fn, ok := syntax.EnclosingVariableScopeIn(ctx.File, loop).(*syntax.Function); ok {
		if old, yes := recognize(ctx, fn); yes && old == loop {
			return nil
		}
	}
	cond := syntax.Node(call)
	if unary, ok := call.Parent().(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		cond = unary
	}
	test, ok := cond.Parent().(*syntax.If)
	if !ok || test.Cond != cond || len(test.ElseIfs) != 0 || test.Else != nil {
		return nil
	}
	addition := astquery.PlainAssignStmt(astquery.SoleStatement(test.Body))
	if addition == nil || astquery.BareVariableName(addition.Value) != astquery.BareVariableName(loop.Value) {
		return nil
	}
	dst, ok := addition.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || astquery.BareVariableName(dst.Var) == "" {
		return nil
	}
	hay := astquery.BareVariableName(args[1].Value)
	if hay == "" || hay == astquery.BareVariableName(loop.Value) || hay == astquery.BareVariableName(loop.Key) || hay == astquery.BareVariableName(loop.Expr) || hay == astquery.BareVariableName(dst.Var) {
		return nil
	}
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, args[1].Value, nil) {
		return nil
	}
	if semanticquery.MembershipFixedLocalList(ctx, loop, args[1].Value) {
		return nil
	}
	return loop
}

func checkArrow(ctx *analysis.Context, filter *syntax.FuncCall) {
	outer := astquery.WrittenArguments(filter.Args)
	if len(outer) != 2 {
		return
	}
	for _, arg := range outer {
		if arg.Name != nil || arg.Unpack || arg.ByRef {
			return
		}
	}
	callback := outer[1].Value
	params := syntax.FuncLikeParams(callback)
	if len(params) != 1 || params[0].Var == nil || params[0].ByRef {
		return
	}
	var expr syntax.Expr
	switch fn := callback.(type) {
	case *syntax.ArrowFunction:
		if fn.ByRef {
			return
		}
		expr = fn.Expr
	case *syntax.Closure:
		if fn.ByRef || fn.Body == nil {
			return
		}
		ret, ok := astquery.SoleStatement(fn.Body).(*syntax.Return)
		if !ok || ret.Expr == nil {
			return
		}
		expr = ret.Expr
	}
	if unary, ok := expr.(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		expr = unary.Expr
	}
	member, ok := expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	args := semanticquery.StrictMembershipArguments(ctx, member)
	if len(args) != 3 || astquery.BareVariableName(args[1].Value) == "" || !ctx.TypeOf(args[1].Value).IsArrayLike() {
		return
	}
	for parent := filter.Parent(); parent != nil && !syntax.IsFuncLike(parent); parent = parent.Parent() {
		if statement, ok := parent.(syntax.Stmt); ok {
			if semanticquery.MembershipFixedLocalList(ctx, statement, args[1].Value) {
				return
			}
			break
		}
	}
	ctx.ReportNode(member, message)
}
