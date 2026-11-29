// Package repeatedwindowsum implements the native RepeatedWindowSum inspection.
package repeatedwindowsum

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

const message = "Maintain a rolling window total: O(n*w) repeated slicing and summing can become O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the window-sum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedWindowSum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func literal(e syntax.Expr, raw string) bool {
	v, ok := e.(*syntax.Literal)
	return ok && v.LitKind == syntax.LitInt && v.Raw == raw
}

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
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

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.Op.Kind != syntax.TEqual || a.ByRef {
		return nil
	}
	return a
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	widthParam := fn.Params[1]
	if widthParam.ByRef || widthParam.Variadic || widthParam.Default != nil || widthParam.Var == nil {
		return
	}
	widthType, ok := widthParam.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(widthType.Value, "int") {
		return
	}
	width := widthParam.Var.Name
	input := p.Var.Name
	if superglobal(input) || superglobal(width) || width == input {
		return
	}
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if out == "" || out == input || out == width || superglobal(out) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start, ok := loop.Init[0].(*syntax.Assign)
	if !ok || start.ByRef || start.Op.Kind != syntax.TEqual || !literal(start.Value, "0") {
		return
	}
	counter := variable(start.Var)
	if counter == "" || counter == input || counter == out || counter == width || superglobal(counter) {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || variable(condition.Left) != counter {
		return
	}
	bound, ok := condition.Right.(*syntax.Binary)
	if !ok || bound.Op.Kind != syntax.TMinus || variable(bound.Right) != width {
		return
	}
	count := args(ctx, bound.Left, "count", 1)
	if len(count) != 1 || variable(count[0]) != input {
		return
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != counter {
		return
	}
	appendExpr := assign(only(loop.Body))
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	sum := args(ctx, appendExpr.Value, "array_sum", 1)
	if len(sum) != 1 {
		return
	}
	slice := args(ctx, sum[0], "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != input || variable(slice[1]) != counter || variable(slice[2]) != width {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message, fix(ctx, fn, input, width)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input, width string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil
	}
	for _, tok := range ctx.File.Tokens {
		if tok.Kind == syntax.TDeclare {
			return nil
		}
	}
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	old := body[1 : len(body)-1]
	prefix := "__custosWindow"
	for strings.Contains(string(ctx.File.Src[fn.Span().Start:fn.Span().End]), "$"+prefix) {
		prefix += "_"
	}
	prefix = "$" + prefix
	fallback := "unset(" + prefix + "Value," + prefix + "Key," + prefix + "Total," + prefix + "Count," + prefix + "Values," + prefix + "Sum," + prefix + "Result," + prefix + "Index);" + old
	replacement := fmt.Sprintf(`{
if ($%[2]s <= 0) {%[4]s}
%[3]sCount = \count($%[1]s);
if ($%[2]s > %[3]sCount) {return array();}
%[3]sTotal = 0;
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (!\is_int(%[3]sValue) || %[3]sValue < 0 || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null || %[3]sValue > \PHP_INT_MAX - %[3]sTotal) {%[4]s}
%[3]sTotal += %[3]sValue;
}
%[3]sValues = \array_values($%[1]s);
%[3]sSum = 0;
for (%[3]sIndex = 0; %[3]sIndex < $%[2]s; %[3]sIndex++) {%[3]sSum += %[3]sValues[%[3]sIndex];}
%[3]sResult = array(%[3]sSum);
for (%[3]sIndex = $%[2]s; %[3]sIndex < %[3]sCount; %[3]sIndex++) {
%[3]sSum -= %[3]sValues[%[3]sIndex - $%[2]s];
%[3]sSum += %[3]sValues[%[3]sIndex];
%[3]sResult[] = %[3]sSum;
}
return %[3]sResult;
}`, input, width, prefix, fallback)
	return []diagnostic.Fix{{Title: "Maintain a checked rolling window total", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}

func superglobal(name string) bool { return syntax.Superglobal(name) }
