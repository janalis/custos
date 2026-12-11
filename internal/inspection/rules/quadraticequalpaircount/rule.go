// Package quadraticequalpaircount implements the native QuadraticEqualPairCount inspection.
package quadraticequalpaircount

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Count prior occurrences: O(n²) strict pair comparisons become expected O(n) time with O(n) auxiliary space; count each unordered equal pair once."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "QuadraticEqualPairCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	loop, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	ctx.ReportNode(loop, message)
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func integer(n syntax.Node, raw string) bool {
	v, ok := n.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func sole(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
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

func counter(loop *syntax.For, bound string) (string, syntax.Expr) {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return "", nil
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return "", nil
	}
	name := variable(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if name == "" || !ok || cond.Op.Kind != syntax.TLess || variable(cond.Left) != name || variable(cond.Right) != bound {
		return "", nil
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != name {
		return "", nil
	}
	return name, init.Value
}

func cell(n syntax.Node, input, index string) bool {
	c, ok := n.(*syntax.ArrayDimFetch)
	return ok && !c.Curly && variable(c.Var) == input && variable(c.Dim) == index
}

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.For, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 4 || astquery.HasComment(ctx.File, fn.Body.Span()) || hasTicks(ctx.File) {
		return nil, false
	}
	p := fn.Params[0]
	if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
		return nil, false
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return nil, false
	}
	total := assignment(fn.Body.Stmts[0])
	if total == nil || !integer(total.Value, "0") {
		return nil, false
	}
	size := assignment(fn.Body.Stmts[1])
	if size == nil {
		return nil, false
	}
	call, _ := semanticquery.GlobalCall(ctx, size.Value, "count")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return nil, false
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != p.Var.Name {
		return nil, false
	}
	outer, ok := fn.Body.Stmts[2].(*syntax.For)
	if !ok {
		return nil, false
	}
	i, start := counter(outer, variable(size.Var))
	if i == "" || !integer(start, "0") {
		return nil, false
	}
	inner, ok := sole(outer.Body).(*syntax.For)
	if !ok {
		return nil, false
	}
	j, start := counter(inner, variable(size.Var))
	if j == "" {
		return nil, false
	}
	plus, ok := start.(*syntax.Binary)
	if !ok || plus.Op.Kind != syntax.TPlus || variable(plus.Left) != i || !integer(plus.Right, "1") {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{p.Var.Name, variable(total.Var), variable(size.Var), i, j} {
		if name == "" || names[name] || syntax.Superglobal(name) || name == "this" {
			return nil, false
		}
		names[name] = true
	}
	test, ok := sole(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return nil, false
	}
	eq, ok := test.Cond.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return nil, false
	}
	if _, _, ok := astquery.Operands(eq, func(first, second syntax.Expr) bool {
		return cell(first, p.Var.Name, i) && cell(second, p.Var.Name, j)
	}); !ok {
		return nil, false
	}
	st, ok := sole(test.Body).(*syntax.ExprStmt)
	if !ok {
		return nil, false
	}
	inc, ok := st.Expr.(*syntax.IncDec)
	if !ok || inc.Op.Kind != syntax.TInc || variable(inc.Var) != variable(total.Var) {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != variable(total.Var) {
		return nil, false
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
