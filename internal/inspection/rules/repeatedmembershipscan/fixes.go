package repeatedmembershipscan

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// completeFunction confines rewritten locals and evaluation timing to a pure
// recognized function body. Other scopes keep their diagnostic without a fix.
func completeFunction(ctx *analysis.Context, loop *syntax.Foreach, params, statements int) *syntax.Function {
	if semanticquery.MembershipSourceLineSensitive(ctx.File) {
		return nil
	}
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

func indexedFix(ctx *analysis.Context, loop *syntax.Foreach, hay syntax.Expr) []diagnostic.Fix {
	fn := completeFunction(ctx, loop, 2, 2)
	if fn == nil || fn.Body.Stmts[0] != loop {
		return nil
	}
	xs, hs := variable(loop.Expr), variable(hay)
	if xs != fn.Params[0].Var.Name || hs != fn.Params[1].Var.Name {
		return nil
	}
	ret, ok := fn.Body.Stmts[1].(*syntax.Return)
	if !ok || ret.Expr == nil || !strings.EqualFold(source(ctx, ret.Expr), "false") {
		return nil
	}
	test, ok := only(loop.Body).(*syntax.If)
	if !ok || test.Cond == nil || len(test.ElseIfs) != 0 || test.Else != nil {
		return nil
	}
	hit, ok := only(test.Body).(*syntax.Return)
	if !ok || hit.Expr == nil {
		return nil
	}
	call, ok := test.Cond.(*syntax.FuncCall)
	if !ok {
		return nil
	}
	args := astquery.WrittenArguments(call.Args)
	if len(args) != 3 || variable(args[0].Value) != variable(loop.Value) {
		return nil
	}
	if !strings.EqualFold(source(ctx, hit.Expr), "true") {
		return nil
	}
	x, h := source(ctx, loop.Expr), source(ctx, hay)
	p := fresh(ctx, fn)
	old := fallback(ctx, fn)
	text := fmt.Sprintf("{\nif (!\\is_array(%s) || !\\is_array(%s)) {%s}\n%sSeen = array();\nforeach (%s as %sValue) {\nif (!\\is_int(%sValue) && !\\is_string(%sValue)) {%s}\n%sKey = (\\is_int(%sValue) ? 'i:' : 's:') . %sValue;\n%sSeen[%sKey] = true;\n}\nforeach (%s as %sValue) {\nif (!\\is_int(%sValue) && !\\is_string(%sValue)) {%s}\n%sKey = (\\is_int(%sValue) ? 'i:' : 's:') . %sValue;\nif (isset(%sSeen[%sKey])) {return true;}\n}\nreturn false;\n}", x, h, old, p, h, p, p, p, old, p, p, p, p, p, x, p, p, p, old, p, p, p, p, p)
	return replacementFix(fn.Body, text)
}
