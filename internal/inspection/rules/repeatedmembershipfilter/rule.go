// Package repeatedmembershipfilter implements the native RepeatedMembershipFilter inspection.
package repeatedmembershipfilter

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index membership once: O(n*m) strict filtering becomes expected O(n+m) with O(m) auxiliary space; preserve left duplicates and first-to-last order."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedMembershipFilter" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction, syntax.KFuncCall} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if call, ok := n.(*syntax.FuncCall); ok {
		checkRegion(ctx, call)
		return
	}
	if loop, ok := recognize(ctx, n.(*syntax.Function)); ok {
		ctx.ReportNode(loop, message)
	}
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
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

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.Foreach, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return nil, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return nil, false
		}
	}
	if hasDeclare(ctx.File) {
		return nil, false
	}

	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return nil, false
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil, false
	}
	output := variable(init.Var)
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != fn.Params[0].Var.Name {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{output, fn.Params[0].Var.Name, fn.Params[1].Var.Name, variable(loop.Value)} {
		if name == "" || names[name] || syntax.Superglobal(name) {
			return nil, false
		}
		names[name] = true
	}
	test, ok := sole(loop.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return nil, false
	}
	condition := test.Cond
	if not, ok := condition.(*syntax.Unary); ok {
		if not.Op.Kind != syntax.TExclaim {
			return nil, false
		}
		condition = not.Expr
	}
	append := assignment(sole(test.Body))
	if append == nil || variable(append.Value) != variable(loop.Value) {
		return nil, false
	}
	dst, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || variable(dst.Var) != output {
		return nil, false
	}
	call, _ := semanticquery.GlobalCall(ctx, condition, "in_array")
	if call == nil || call.Args == nil || len(call.Args.Args) != 3 {
		return nil, false
	}
	args := make([]*syntax.Arg, 3)
	for i, n := range call.Args.Args {
		arg, ok := n.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
			return nil, false
		}
		args[i] = arg
	}
	strict, ok := args[2].Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(string(ctx.File.Src[strict.Span().Start:strict.Span().End]), "true") || variable(args[0].Value) != variable(loop.Value) || variable(args[1].Value) != fn.Params[1].Var.Name {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return nil, false
	}
	return loop, true
}

type declareKey struct{}

func hasDeclare(file *syntax.File) bool {
	return file.Memo(declareKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if decl, ok := n.(*syntax.Declare); ok {
				for _, item := range decl.Items {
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
