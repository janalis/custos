// Package repeatedmembershipscan implements the native RepeatedMembershipScan inspection.
package repeatedmembershipscan

import (
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedMembershipScan" }

func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFuncCall} }
func (rule) Semantic()                {}

const message = "Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types."

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.FuncCall)
	loop, args := candidate(ctx, call)
	if loop == nil {
		return
	}
	// A haystack assigned a fixed list right before the loop stays small.
	if semanticquery.MembershipFixedLocalList(ctx, loop, args[1].Value) {
		return
	}
	ctx.ReportNode(call, message)
}

func candidate(ctx *analysis.Context, n syntax.Node) (*syntax.Foreach, []*syntax.Arg) {
	call, _ := semanticquery.GlobalCall(ctx, n.(*syntax.FuncCall), "in_array")
	if call == nil {
		return nil, nil
	}
	args := semanticquery.StrictMembershipArguments(ctx, call)
	if len(args) != 3 {
		return nil, nil
	}
	loop := loopOf(call)
	if loop != nil && conditional(loop) {
		return nil, nil
	}
	if loop == nil || loop.ByRef {
		return nil, nil
	}
	hay := astquery.BareVariableName(args[1].Value)
	if hay == "" || hay == astquery.BareVariableName(loop.Expr) || hay == astquery.BareVariableName(loop.Value) || hay == astquery.BareVariableName(loop.Key) {
		return nil, nil
	}
	condition := syntax.Node(call)
	if unary, ok := call.Parent().(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		condition = unary
	}
	if test, ok := condition.Parent().(*syntax.If); ok && test.Cond == condition {
		if statement, ok := astquery.SoleStatement(test.Body).(*syntax.ExprStmt); ok {
			if assignment, ok := statement.Expr.(*syntax.Assign); ok && astquery.BareVariableName(assignment.Value) == astquery.BareVariableName(loop.Value) {
				if destination, ok := assignment.Var.(*syntax.ArrayDimFetch); ok && destination.Dim == nil {
					return nil, nil
				}
			}
		}
	}
	// Aliases and explicit writes prevent an unchanged-haystack diagnosis.
	if !semanticquery.LoopLocalUnmodifiedExcept(ctx, loop, args[1].Value, nil) {
		return nil, nil
	}

	if !ctx.TypeOf(args[1].Value).IsArrayLike() {
		return nil, nil
	}
	return loop, args
}

func loopOf(n syntax.Node) *syntax.Foreach {
	for p := n.Parent(); p != nil && !syntax.IsFuncLike(p); p = p.Parent() {
		if l, ok := p.(*syntax.Foreach); ok {
			return l
		}
	}
	return nil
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
