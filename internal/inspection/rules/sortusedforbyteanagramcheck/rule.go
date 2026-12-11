// Package sortusedforbyteanagramcheck implements the native SortUsedForByteAnagramCheck inspection.
package sortusedforbyteanagramcheck

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

type rule struct{}

// New constructs the byte-anagram histogram inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "SortUsedForByteAnagramCheck" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func variable(n syntax.Expr) string {
	if v, ok := n.(*syntax.Variable); ok && v.NameExpr == nil {
		return v.Name
	}
	return ""
}

func args(ctx *analysis.Context, n syntax.Expr, name string, count int) []syntax.Expr {
	c, _ := semanticquery.GlobalCall(ctx, n, name)
	if c == nil || c.Args == nil || len(c.Args.Args) != count {
		return nil
	}
	out := make([]syntax.Expr, count)
	for i, p := range c.Args.Args {
		a, ok := p.(*syntax.Arg)
		if !ok || a.Name != nil || a.Unpack || a.ByRef {
			return nil
		}
		out[i] = a.Value
	}
	return out
}

func assignment(s syntax.Stmt) *syntax.Assign {
	e, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := e.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body := syntax.FuncLikeBody(n)
	params := syntax.FuncLikeParams(n)
	if body == nil || len(body.Stmts) != 5 || len(params) != 2 {
		return
	}
	switch f := n.(type) {
	case *syntax.Function:
		if f.ByRef {
			return
		}
	case *syntax.Method:
		if f.ByRef {
			return
		}
	case *syntax.Closure:
		if f.ByRef {
			return
		}
		for _, c := range f.Uses {
			if c.ByRef {
				return
			}
		}
	}
	for _, p := range params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil || p.Type == nil {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "string") {
			return
		}
	}
	left, right := params[0].Var.Name, params[1].Var.Name
	a, b := assignment(body.Stmts[0]), assignment(body.Stmts[1])
	if a == nil || b == nil {
		return
	}
	names := []string{left, right, variable(a.Var), variable(b.Var)}
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || name == "this" || syntax.Superglobal(name) || seen[name] {
			return
		}
		seen[name] = true
	}
	for i, pair := range []*syntax.Assign{a, b} {
		split := args(ctx, pair.Value, "str_split", 1)
		if len(split) != 1 || variable(split[0]) != names[i] {
			return
		}
		st, ok := body.Stmts[i+2].(*syntax.ExprStmt)
		if !ok {
			return
		}
		sort := args(ctx, st.Expr, "sort", 2)
		if len(sort) != 2 || variable(sort[0]) != names[i+2] || !semanticquery.ReadsGlobalConstant(ctx, sort[1], "SORT_STRING") {
			return
		}
	}
	ret, ok := body.Stmts[4].(*syntax.Return)
	if !ok {
		return
	}
	eq, ok := ret.Expr.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return
	}
	x, y := variable(eq.Left), variable(eq.Right)
	if !((x == names[2] && y == names[3]) || (x == names[3] && y == names[2])) {
		return
	}
	if c, ok := n.(*syntax.Closure); ok {
		for _, u := range c.Uses {
			if u.Var == nil || seen[u.Var.Name] {
				return
			}
		}
	}
	if astquery.HasComment(ctx.File, body.Span()) || sourceObservable(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		in := astquery.LineIndent(ctx.File.Src, body.Span().Start)
		text := "{\n" + in + astquery.StepIndent(ctx.File, body, in) + "return \\count_chars($" + left + ", 1) === \\count_chars($" + right + ", 1);\n" + in + "}"
		fixes = []diagnostic.Fix{{Title: "Compare byte histograms", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
	}
	ctx.ReportNode(body.Stmts[2], "Compare byte histograms: splitting and sorting anagrams can become O(n+m) time with fixed-alphabet auxiliary space.", fixes...)
}

type sourceKey struct{}

func sourceObservable(f *syntax.File) bool {
	return f.Memo(sourceKey{}, func() any {
		found := false
		syntax.Inspect(f, func(n syntax.Node) bool {
			if m, ok := n.(*syntax.MagicConst); ok && m.Token.Kind == syntax.TLine {
				found = true
			}
			if d, ok := n.(*syntax.Declare); ok {
				for _, v := range d.Items {
					if v != nil && v.Key != nil && strings.EqualFold(v.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
