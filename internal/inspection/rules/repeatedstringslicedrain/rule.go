// Package repeatedstringslicedrain implements the native RepeatedStringSliceDrain inspection.
package repeatedstringslicedrain

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Split the string into bytes once: O(n²) repeated suffix copying can become O(n) time."

type rule struct{}

// New constructs the byte-draining inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedStringSliceDrain" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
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

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	if ctx.PHP.Below(phpversion.PHP80) {
		return
	}
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "string") {
		return
	}
	input := p.Var.Name
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == input || syntax.Superglobal(out) || out == "this" || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.While)
	if !ok {
		return
	}
	condition, ok := loop.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsNotIdentical {
		return
	}
	if subject, ok := astquery.ComparedTo(condition, emptyString); !ok || variable(subject) != input {
		return
	}
	body, ok := loop.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 2 {
		return
	}
	appendExpr := assign(body.Stmts[0])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	first, ok := appendExpr.Value.(*syntax.ArrayDimFetch)
	if !ok || first.Curly || variable(first.Var) != input || !integer(first.Dim, "0") {
		return
	}
	drain := assign(body.Stmts[1])
	if drain == nil || variable(drain.Var) != input {
		return
	}
	call, ok := drain.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "substr")
	if call == nil || call.Args == nil || len(call.Args.Args) != 2 {
		return
	}
	args := make([]syntax.Expr, 0, 2)
	for _, packed := range call.Args.Args {
		a, ok := packed.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return
		}
		args = append(args, a.Value)
	}
	if variable(args[0]) != input || !integer(args[1], "1") {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	var fixes []diagnostic.Fix
	if !astquery.HasComment(ctx.File, fn.Body.Span()) && !fileHasTicks(ctx.File) {
		replacement := fmt.Sprintf("return $%s === '' ? [] : \\str_split($%s);", input, input)
		span := syntax.Span{Start: fn.Body.Stmts[0].Span().Start, End: fn.Body.Stmts[2].Span().End}
		fixes = []diagnostic.Fix{{Title: "Split the string into bytes once", Edits: func() []diagnostic.TextEdit {
			return []diagnostic.TextEdit{{Span: span, NewText: replacement}}
		}}}
	}
	ctx.ReportNode(loop, message, fixes...)
}

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

// emptyString reports whether e is the literal empty string.
func emptyString(e syntax.Expr) bool {
	end, ok := e.(*syntax.Literal)
	return ok && end.LitKind == syntax.LitString && (end.Raw == "''" || end.Raw == "\"\"")
}
