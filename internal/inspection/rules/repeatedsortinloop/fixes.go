package repeatedsortinloop

import (
	"strconv"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func source(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func fresh(ctx *analysis.Context, scope syntax.Node) string {
	names := map[string]bool{}
	syntax.Inspect(scope, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for i := 0; ; i++ {
		p := "__custos"
		if i > 0 {
			p += strconv.Itoa(i)
		}
		taken := false
		for _, suffix := range []string{"Cache", "Result"} {
			if names[p+suffix] {
				taken = true
				break
			}
		}
		if !taken {
			return "$" + p
		}
	}
}

func indexedFix(ctx *analysis.Context, loop *syntax.Foreach, target syntax.Expr, call *syntax.FuncCall) []diagnostic.Fix {
	if call, _ := semanticquery.GlobalCall(ctx, call, "sort", "rsort", "asort", "arsort"); call == nil {
		return nil
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		return nil
	}
	if _, ok := loop.Parent().(*syntax.Block); !ok {
		return nil
	}
	scope := syntax.EnclosingVariableScope(loop)
	if scope == nil || astquery.HasComment(ctx.File, call.Span()) {
		return nil
	}
	p := fresh(ctx, scope)
	operand := source(ctx, target)
	original := source(ctx, call)
	key := "$k"
	if operand == key {
		key = "$i"
	}
	ind := astquery.LineIndent(ctx.File.Src, call.Span().Start)
	unit := astquery.StepIndent(ctx.File, call, ind)
	replacement := p + "Cache ?? ((" + p + "Result = " + original + ") && !\\array_filter(\n" +
		ind + unit + "\\array_keys(" + operand + "),\n" +
		ind + unit + "static fn (" + key + ") => !\\is_int(" + operand + "[" + key + "]) || \\ReflectionReference::fromArrayElement(" + operand + ", " + key + ")\n" +
		ind + ") ? " + p + "Cache = " + p + "Result : " + p + "Result)"
	if _, bare := call.Parent().(*syntax.ExprStmt); !bare {
		replacement = "(" + replacement + ")"
	}
	text := p + "Cache = null;\n" + astquery.LineIndent(ctx.File.Src, loop.Span().Start) + string(ctx.File.Src[loop.Span().Start:call.Span().Start]) + replacement + string(ctx.File.Src[call.Span().End:loop.Span().End])
	return []diagnostic.Fix{{Title: "Cache the first unchanged sort result (guarded integer arrays)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: loop.Span(), NewText: text}} }}}
}
