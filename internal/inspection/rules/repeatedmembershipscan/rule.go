// Package repeatedmembershipscan implements the native RepeatedMembershipScan inspection.
package repeatedmembershipscan

import (
	"github.com/janalis/custos/internal/inspection/analysis"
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
	fixes := indexedFix(ctx, loop, args[1].Value)
	if len(fixes) == 0 && semanticquery.MembershipFixedLocalList(ctx, loop, args[1].Value) {
		return
	}
	if len(fixes) == 0 {
		if fix, ok := semanticquery.MembershipLoopIndexFix(ctx, loop, call, message, func(site *syntax.FuncCall) bool {
			other, args := candidate(ctx, site)
			return other == loop && !semanticquery.MembershipFixedLocalList(ctx, loop, args[1].Value)
		}); ok {
			fixes = append(fixes, fix)
		}
	}
	ctx.ReportNode(call, message, fixes...)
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
	hay := variable(args[1].Value)
	if hay == "" || hay == variable(loop.Expr) || hay == variable(loop.Value) || hay == variable(loop.Key) {
		return nil, nil
	}
	condition := syntax.Node(call)
	if unary, ok := call.Parent().(*syntax.Unary); ok && unary.Op.Kind == syntax.TExclaim {
		condition = unary
	}
	if test, ok := condition.Parent().(*syntax.If); ok && test.Cond == condition {
		if statement, ok := only(test.Body).(*syntax.ExprStmt); ok {
			if assignment, ok := statement.Expr.(*syntax.Assign); ok && variable(assignment.Value) == variable(loop.Value) {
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
