// Package sortusedformultisetcomparison implements the native SortUsedForMultisetComparison inspection.
package sortusedformultisetcomparison

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Compare integer frequencies: sorting both arrays can become expected O(n+m) time with O(n) auxiliary space; preserve duplicate multiplicities."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForMultisetComparison" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	call, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	ctx.ReportNode(call, message)
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func sortCall(ctx *analysis.Context, s syntax.Stmt, input string) (*syntax.FuncCall, string) {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil, ""
	}
	call, name := semanticquery.GlobalCall(ctx, st.Expr, "sort", "rsort")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return nil, ""
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != input {
		return nil, ""
	}
	return call, name
}

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.FuncCall, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) || hasTicks(ctx.File) {
		return nil, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
			return nil, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return nil, false
		}
	}
	left, right := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if left == right {
		return nil, false
	}
	first, direction := sortCall(ctx, fn.Body.Stmts[0], left)
	if first == nil {
		return nil, false
	}
	second, other := sortCall(ctx, fn.Body.Stmts[1], right)
	if second == nil || direction != other {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok {
		return nil, false
	}
	eq, ok := ret.Expr.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return nil, false
	}
	a, b := variable(eq.Left), variable(eq.Right)
	if !((a == left && b == right) || (a == right && b == left)) {
		return nil, false
	}
	return first, true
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
