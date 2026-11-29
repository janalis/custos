package repeatedsortinloop

import (
	"strconv"
	"strings"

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
		p := "__custosSort"
		if i > 0 {
			p += strconv.Itoa(i)
		}
		taken := false
		for _, suffix := range []string{"Cache", "Key", "Value"} {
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
	template := `(@P@Cache ?? (static function () use (&@TARGET@, &@P@Cache) {
 if (!\is_array(@TARGET@)) {return @ORIGINAL@;}
 foreach (@TARGET@ as @P@Key => @P@Value) {
 if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@TARGET@, @P@Key) !== null) {return @ORIGINAL@;}
 }
 return @P@Cache = @ORIGINAL@;
 })())`
	replacement := strings.NewReplacer("@P@", p, "@TARGET@", operand, "@ORIGINAL@", original).Replace(template)
	text := p + "Cache = null;\n" + string(ctx.File.Src[loop.Span().Start:call.Span().Start]) + replacement + string(ctx.File.Src[call.Span().End:loop.Span().End])
	return []diagnostic.Fix{{Title: "Cache the first unchanged sort result (guarded integer arrays)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: loop.Span(), NewText: text}} }}}
}
