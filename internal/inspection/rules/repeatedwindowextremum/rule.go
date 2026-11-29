// Package repeatedwindowextremum implements the native RepeatedWindowExtremum inspection.
package repeatedwindowextremum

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

const message = "Maintain a monotonic window queue: O(n*w) repeated slicing and extremum scans can become amortized O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the window-extremum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedWindowExtremum" }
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
	extCall, ok := appendExpr.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	extCall, _ = semanticquery.GlobalCall(ctx, extCall, "min", "max")
	if extCall == nil {
		return
	}
	operation := "min"
	if maximum, _ := semanticquery.GlobalCall(ctx, extCall, "max"); maximum != nil {
		operation = "max"
	}
	sum := args(ctx, appendExpr.Value, operation, 1)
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
	ctx.ReportNode(loop, message, fix(ctx, fn, input, width, operation)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input, width, operation string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	old := body[1 : len(body)-1]
	prefix := "$" + freshPrefix(fn)
	fallback := "unset(" + prefix + "Value," + prefix + "Key," + prefix + "Count," + prefix + "Values," + prefix + "Queue," + prefix + "Head," + prefix + "Tail," + prefix + "Result," + prefix + "Index);" + old
	dominated := ">="
	if operation == "max" {
		dominated = "<="
	}
	replacement := fmt.Sprintf(`{
if ($%[2]s <= 0) {%[4]s}
%[3]sCount = \count($%[1]s);
if ($%[2]s > %[3]sCount) {return array();}
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (!\is_int(%[3]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null) {%[4]s}
}
%[3]sValues = \array_values($%[1]s);
%[3]sQueue = array();
%[3]sHead = 0;
%[3]sTail = 0;
%[3]sResult = array();
for (%[3]sIndex = 0; %[3]sIndex < %[3]sCount; %[3]sIndex++) {
while (%[3]sHead < %[3]sTail && %[3]sQueue[%[3]sHead] <= %[3]sIndex - $%[2]s) {
unset(%[3]sQueue[%[3]sHead]);
%[3]sHead++;
}
while (%[3]sHead < %[3]sTail && %[3]sValues[%[3]sQueue[%[3]sTail - 1]] %[5]s %[3]sValues[%[3]sIndex]) {
%[3]sTail--;
unset(%[3]sQueue[%[3]sTail]);
}
%[3]sQueue[%[3]sTail] = %[3]sIndex;
%[3]sTail++;
if (%[3]sIndex >= $%[2]s - 1) {%[3]sResult[] = %[3]sValues[%[3]sQueue[%[3]sHead]];}
}
return %[3]sResult;
}`, input, width, prefix, fallback, dominated)
	return []diagnostic.Fix{{Title: "Maintain a monotonic integer window queue", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}

func superglobal(name string) bool { return syntax.Superglobal(name) }

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if declaration, ok := n.(*syntax.Declare); ok {
				for _, item := range declaration.Items {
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

func freshPrefix(fn *syntax.Function) string {
	names := make(map[string]bool)
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosWindowExtremum"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Value", "Key", "Count", "Values", "Queue", "Head", "Tail", "Result", "Index"} {
			if names[prefix+suffix] {
				collision = true
				break
			}
		}
		if !collision {
			return prefix
		}
	}
}
