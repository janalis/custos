// Package repeateddeduplicationscan implements the native RepeatedDeduplicationScan inspection.
package repeateddeduplicationscan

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

const message = "Track seen values: O(n²) strict deduplication becomes expected O(n) with O(n) auxiliary space; preserve first occurrence order and strict types."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedDeduplicationScan" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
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
	p := "$__custosDeduplication"
	source := string(ctx.File.Src[fn.Span().Start:fn.Span().End])
	for strings.Contains(source, p) {
		p += "_"
	}
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + p + "Seen," + p + "Result," + p + "Key," + p + "Value," + p + "Index);" + body[1:len(body)-1]
	input := "$" + fn.Params[0].Var.Name
	text := fmt.Sprintf(`{
%sSeen = array();
%sResult = array();
foreach (%s as %sKey => %sValue) {
if ((!\is_int(%sValue) && !\is_string(%sValue)) || \ReflectionReference::fromArrayElement(%s, %sKey) !== null) {%s}
%sIndex = (\is_int(%sValue) ? 'i:' : 's:') . %sValue;
if (!isset(%sSeen[%sIndex])) {%sSeen[%sIndex] = true; %sResult[] = %sValue;}
}
return %sResult;
}`, p, p, input, p, p, p, p, input, p, fallback, p, p, p, p, p, p, p, p, p, p)
	ctx.ReportNode(loop, message, diagnostic.Fix{Title: "Index seen values (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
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
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil, false
	}
	p := fn.Params[0]
	if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
		return nil, false
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return nil, false
	}
	for _, tok := range ctx.File.Tokens {
		if tok.Kind == syntax.TDeclare {
			return nil, false
		}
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
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != p.Var.Name {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{output, p.Var.Name, variable(loop.Value)} {
		if name == "" || names[name] || syntax.Superglobal(name) {
			return nil, false
		}
		names[name] = true
	}
	test, ok := sole(loop.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return nil, false
	}
	not, ok := test.Cond.(*syntax.Unary)
	if !ok || not.Op.Kind != syntax.TExclaim {
		return nil, false
	}
	call, _ := semanticquery.GlobalCall(ctx, not.Expr, "in_array")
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
	if !ok || !strings.EqualFold(string(ctx.File.Src[strict.Span().Start:strict.Span().End]), "true") || variable(args[0].Value) != variable(loop.Value) || variable(args[1].Value) != output {
		return nil, false
	}
	append := assignment(sole(test.Body))
	if append == nil || variable(append.Value) != variable(loop.Value) {
		return nil, false
	}
	dst, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || variable(dst.Var) != output {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return nil, false
	}
	return loop, true
}
