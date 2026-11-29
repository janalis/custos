// Package sortusedformultisetcomparison implements the native SortUsedForMultisetComparison inspection.
package sortusedformultisetcomparison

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

const message = "Compare integer frequencies: sorting both arrays can become expected O(n+m) time with O(n) auxiliary space; preserve duplicate multiplicities."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForMultisetComparison" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	call, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		ctx.ReportNode(call, message)
		return
	}
	p := freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + p + "Counts," + p + "Key," + p + "Value);" + body[1:len(body)-1]
	template := `{
foreach (@LEFT@ as @P@Key => @P@Value) {if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@LEFT@, @P@Key) !== null) {@FALLBACK@}}
foreach (@RIGHT@ as @P@Key => @P@Value) {if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@RIGHT@, @P@Key) !== null) {@FALLBACK@}}
if (\count(@LEFT@) !== \count(@RIGHT@)) {return false;}
@P@Counts = array();
foreach (@LEFT@ as @P@Value) {@P@Counts[@P@Value] = isset(@P@Counts[@P@Value]) ? @P@Counts[@P@Value] + 1 : 1;}
foreach (@RIGHT@ as @P@Value) {
if (!isset(@P@Counts[@P@Value]) || @P@Counts[@P@Value] === 0) {return false;}
--@P@Counts[@P@Value];
}
return true;
}`
	text := strings.NewReplacer("@LEFT@", "$"+fn.Params[0].Var.Name, "@RIGHT@", "$"+fn.Params[1].Var.Name, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	ctx.ReportNode(call, message, diagnostic.Fix{Title: "Compare integer frequencies (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func sortCall(ctx *analysis.Context, s syntax.Stmt, input string) (*syntax.FuncCall, string) {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil, ""
	}
	call, name := semanticquery.GlobalCall(ctx, st.Expr, "sort", "rsort")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return nil, ""
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != input {
		return nil, ""
	}
	return call, name
}

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.FuncCall, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) || hasTicks(ctx.File) {
		return nil, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
			return nil, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return nil, false
		}
	}
	left, right := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if left == right {
		return nil, false
	}
	first, direction := sortCall(ctx, fn.Body.Stmts[0], left)
	if first == nil {
		return nil, false
	}
	second, other := sortCall(ctx, fn.Body.Stmts[1], right)
	if second == nil || direction != other {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok {
		return nil, false
	}
	eq, ok := ret.Expr.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return nil, false
	}
	a, b := variable(eq.Left), variable(eq.Right)
	if !((a == left && b == right) || (a == right && b == left)) {
		return nil, false
	}
	return first, true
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
		prefix := "__custosMultiset"
		if candidate > 0 {
			prefix += strconv.Itoa(candidate)
		}
		taken := false
		for _, suffix := range []string{"Counts", "Key", "Value"} {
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
