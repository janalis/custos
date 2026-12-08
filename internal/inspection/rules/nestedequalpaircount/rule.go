// Package nestedequalpaircount implements the native NestedEqualPairCount inspection.
package nestedequalpaircount

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Count right-side frequencies: O(n*m) strict comparisons become expected O(n+m) time with O(m) auxiliary space; retain full Cartesian duplicate multiplicities."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "NestedEqualPairCount" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	loop, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		ctx.ReportNode(loop, message)
		return
	}
	p := freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + p + "Counts," + p + "Key," + p + "Value," + p + "Hash," + p + "Prior," + p + "Total);" + body[1:len(body)-1]
	template := `{
foreach (@LEFT@ as @P@Key => @P@Value) {if ((!\is_int(@P@Value) && !\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@LEFT@, @P@Key) !== null) {@FALLBACK@}}
foreach (@RIGHT@ as @P@Key => @P@Value) {if ((!\is_int(@P@Value) && !\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@RIGHT@, @P@Key) !== null) {@FALLBACK@}}
@P@Counts = array();
foreach (@RIGHT@ as @P@Value) {
@P@Hash = (\is_int(@P@Value) ? 'i:' : 's:') . @P@Value;
@P@Counts[@P@Hash] = isset(@P@Counts[@P@Hash]) ? @P@Counts[@P@Hash] + 1 : 1;
}
@P@Total = 0;
foreach (@LEFT@ as @P@Value) {
@P@Hash = (\is_int(@P@Value) ? 'i:' : 's:') . @P@Value;
@P@Prior = isset(@P@Counts[@P@Hash]) ? @P@Counts[@P@Hash] : 0;
if (@P@Prior > \PHP_INT_MAX - @P@Total) {@FALLBACK@}
@P@Total += @P@Prior;
}
return @P@Total;
}`
	text := strings.NewReplacer("@LEFT@", "$"+fn.Params[0].Var.Name, "@RIGHT@", "$"+fn.Params[1].Var.Name, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	ctx.ReportNode(loop, message, diagnostic.Fix{Title: "Count Cartesian equal pairs (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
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

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.Foreach, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) || hasTicks(ctx.File) {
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
	st, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return nil, false
	}
	init, ok := st.Expr.(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual {
		return nil, false
	}
	zero, ok := init.Value.(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return nil, false
	}
	total := variable(init.Var)
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != fn.Params[0].Var.Name {
		return nil, false
	}
	inner, ok := sole(outer.Body).(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != fn.Params[1].Var.Name {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{total, fn.Params[0].Var.Name, fn.Params[1].Var.Name, variable(outer.Value), variable(inner.Value)} {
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
		return variable(first) == variable(outer.Value) && variable(second) == variable(inner.Value)
	}); !ok {
		return nil, false
	}
	increment, ok := sole(test.Body).(*syntax.ExprStmt)
	if !ok {
		return nil, false
	}
	inc, ok := increment.Expr.(*syntax.IncDec)
	if !ok || inc.Op.Kind != syntax.TInc || variable(inc.Var) != total {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != total {
		return nil, false
	}
	return outer, true
}

func freshPrefix(fn *syntax.Function) string {
	names := map[string]bool{}
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosNestedPairs"
		if candidate > 0 {
			prefix += strconv.Itoa(candidate)
		}
		taken := false
		for _, suffix := range []string{"Counts", "Key", "Value", "Hash", "Prior", "Total"} {
			if names[prefix+suffix] {
				taken = true
				break
			}
		}
		if !taken {
			return "$" + prefix
		}
	}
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
