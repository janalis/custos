// Package sortusedforordercheck implements the native SortUsedForOrderCheck inspection.
package sortusedforordercheck

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Check adjacent integers: sorting a copy can become an O(n) order check with O(1) auxiliary space."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForOrderCheck" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
		return
	}
	input := p.Var.Name
	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	copied := variable(init.Var)
	if copied == "" || copied == input || syntax.Superglobal(copied) || syntax.Superglobal(input) || variable(init.Value) != input {
		return
	}
	statement, ok := fn.Body.Stmts[1].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := statement.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	global, _ := semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if global == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || variable(arg.Value) != copied {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok {
		return
	}
	comparison, ok := ret.Expr.(*syntax.Binary)
	if !ok || comparison.Op.Kind != syntax.TIsIdentical {
		return
	}
	left, right := variable(comparison.Left), variable(comparison.Right)
	if !((left == copied && right == input) || (left == input && right == copied)) {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || ticks(ctx.File) {
		return
	}
	ctx.ReportNode(call, message)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func assignment(s syntax.Stmt) *syntax.Assign {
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

type ticksKey struct{}

func ticks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
