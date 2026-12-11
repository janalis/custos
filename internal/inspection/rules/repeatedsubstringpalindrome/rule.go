// Package repeatedsubstringpalindrome implements the native RepeatedSubstringPalindrome inspection.
package repeatedsubstringpalindrome

import (
	"strings"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const message = "Index substring palindrome radii: repeated slicing and reversal can become O(n+q) time with O(n) auxiliary space."

type rule struct{}

// New constructs the rolling middle-rank inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSubstringPalindrome" }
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
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func assignment(e syntax.Expr) *syntax.Assign {
	a, ok := e.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
}

func args(ctx *analysis.Context, e syntax.Expr, name string, n int) []syntax.Expr {
	call, ok := e.(*syntax.FuncCall)
	if !ok {
		return nil
	}
	call, _ = semanticquery.GlobalCall(ctx, call, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != n {
		return nil
	}
	out := make([]syntax.Expr, 0, n)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return nil
		}
		out = append(out, a.Value)
	}
	return out
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for i, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if i == 0 {
			want = "string"
		}
		if !ok || !strings.EqualFold(typ.Value, want) {
			return
		}
	}
	input, width := params[0].Var.Name, params[1].Var.Name
	if input == width {
		return
	}
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == input || out == width || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != width {
		return
	}
	index := variable(loop.Value)
	if badName(index) || index == input || index == width || index == out {
		return
	}
	loopBody, ok := loop.Body.(*syntax.Block)
	if !ok || len(loopBody.Stmts) != 2 {
		return
	}
	fresh := assign(loopBody.Stmts[0])
	if fresh == nil {
		return
	}
	window := variable(fresh.Var)
	if badName(window) || window == input || window == width || window == index || window == out {
		return
	}
	slice := args(ctx, fresh.Value, "substr", 3)
	if len(slice) != 3 || variable(slice[0]) != input || !queryIndex(slice[1], index, "0") || !queryIndex(slice[2], index, "1") {
		return
	}
	appendExpr := assign(loopBody.Stmts[1])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	comparison, ok := appendExpr.Value.(*syntax.Binary)
	if !ok || comparison.Op.Kind != syntax.TIsIdentical {
		return
	}
	if _, _, ok := astquery.Operands(comparison, func(first, second syntax.Expr) bool {
		reverse := args(ctx, second, "strrev", 1)
		return variable(first) == window && len(reverse) == 1 && variable(reverse[0]) == window
	}); !ok {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{input, width, out, index, window} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(loop, message)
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
	return ok && !d.Curly && variable(d.Var) == name && integer(d.Dim, raw)
}
