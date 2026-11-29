package nestedloopjoin

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// completeFunction confines rewritten locals and evaluation timing to a pure
// recognized function body. Other scopes keep their diagnostic without a fix.
func completeFunction(ctx *analysis.Context, loop *syntax.Foreach, params, statements int) *syntax.Function {
	body, ok := loop.Parent().(*syntax.Block)
	if !ok {
		return nil
	}
	fn, ok := body.Parent().(*syntax.Function)
	if !ok || fn.Body != body || fn.ByRef || len(fn.Params) != params || len(body.Stmts) != statements {
		return nil
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
			return nil
		}
	}
	if astquery.HasComment(ctx.File, body.Span()) {
		return nil
	}
	// Ticks can observe the changed instruction sequence.
	for _, tok := range ctx.File.Tokens {
		if tok.Kind == syntax.TDeclare {
			return nil
		}
	}
	observable := false
	syntax.Inspect(fn.Body, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && syntax.Superglobal(v.Name) {
			observable = true
		}
		return !observable
	})
	if observable {
		return nil
	}
	return fn
}

func source(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func fallback(ctx *analysis.Context, fn *syntax.Function) string {
	s := source(ctx, fn.Body)
	prefix := fresh(ctx, fn)
	cleanup := "unset(" + prefix + "Seen," + prefix + "Key," + prefix + "Value," + prefix + "Buckets," + prefix + "Row," + prefix + "Result," + prefix + "Left," + prefix + "Right," + prefix + "Field," + prefix + "Probe);"
	return cleanup + s[1:len(s)-1]
}

func fresh(ctx *analysis.Context, fn *syntax.Function) string {
	prefix := "__custosComplexity"
	for strings.Contains(source(ctx, fn), "$"+prefix) {
		prefix += "_"
	}
	return "$" + prefix
}

func replacementFix(body *syntax.Block, text string) []diagnostic.Fix {
	return []diagnostic.Fix{{Title: "Optimize the collection algorithm (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}

func indexedFix(ctx *analysis.Context, outer, inner *syntax.Foreach, l, r *syntax.ArrayDimFetch, out string) []diagnostic.Fix {
	fn := completeFunction(ctx, outer, 2, 3)
	if fn == nil || fn.Body.Stmts[1] != outer {
		return nil
	}
	if variable(outer.Expr) != fn.Params[0].Var.Name || variable(inner.Expr) != fn.Params[1].Var.Name {
		return nil
	}
	init, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := init.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual || variable(a.Var) != out {
		return nil
	}
	empty, ok := a.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return nil
	}
	p := fresh(ctx, fn)
	old := fallback(ctx, fn)
	xs, ys := source(ctx, outer.Expr), source(ctx, inner.Expr)
	lk, rk := source(ctx, l.Dim), source(ctx, r.Dim)
	text := fmt.Sprintf("{\nif (!\\is_array(%s) || !\\is_array(%s)) {%s}\n%sBuckets = array();\nforeach (%s as %sRow) {\nif (!\\is_array(%sRow) || !\\array_key_exists(%s, %sRow) || (!\\is_int(%sRow[%s]) && !\\is_string(%sRow[%s]))) {%s}\n%sKey = (\\is_int(%sRow[%s]) ? 'i:' : 's:') . %sRow[%s];\n%sBuckets[%sKey][] = %sRow;\n}\n%sResult = array();\nforeach (%s as %sLeft) {\nif (!\\is_array(%sLeft) || !\\array_key_exists(%s, %sLeft) || (!\\is_int(%sLeft[%s]) && !\\is_string(%sLeft[%s]))) {%s}\n%sKey = (\\is_int(%sLeft[%s]) ? 'i:' : 's:') . %sLeft[%s];\nif (isset(%sBuckets[%sKey])) {foreach (%sBuckets[%sKey] as %sRight) {%sResult[] = array(%sLeft, %sRight);}}\n}\nreturn %sResult;\n}", xs, ys, old, p, ys, p, p, rk, p, p, rk, p, rk, old, p, p, rk, p, rk, p, p, p, p, xs, p, p, lk, p, p, lk, p, lk, old, p, p, lk, p, lk, p, p, p, p, p, p, p, p, p)
	for _, row := range []string{"Row", "Left"} {
		needle := p + "Key = (\\is_int(" + p + row + "["
		guard := fmt.Sprintf("foreach (%s%s as %sField) { if (!\\is_scalar(%sField) && %sField !== null) {%s} }\n", p, row, p, p, p, old)
		text = strings.Replace(text, needle, guard+needle, 1)
	}
	return replacementFix(fn.Body, text)
}
