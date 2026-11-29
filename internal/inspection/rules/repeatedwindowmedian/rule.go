// Package repeatedwindowmedian implements the native RepeatedWindowMedian inspection.
package repeatedwindowmedian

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

const message = "Maintain rolling middle ranks: O(n*w log w) repeated sorting can become O(n log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the rolling middle-rank inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedWindowMedian" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func assignment(e syntax.Expr) *syntax.Assign {
	a, ok := e.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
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

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	for i, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if i == 1 {
			want = "int"
		}
		if !ok || !strings.EqualFold(typ.Value, want) {
			return
		}
	}
	input, width := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if input == width {
		return
	}
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == input || out == width || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return
	}
	start := assignment(loop.Init[0])
	if start == nil || !integer(start.Value, "0") {
		return
	}
	index := variable(start.Var)
	if badName(index) || index == input || index == width || index == out {
		return
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsSmallerOrEqual || variable(condition.Left) != index {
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
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return
	}
	body, ok := loop.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 3 {
		return
	}
	fresh := assign(body.Stmts[0])
	if fresh == nil {
		return
	}
	window := variable(fresh.Var)
	if badName(window) || window == input || window == width || window == index || window == out {
		return
	}
	slice := args(ctx, fresh.Value, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != input || variable(slice[1]) != index || variable(slice[2]) != width {
		return
	}
	sorted, ok := body.Stmts[1].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := sorted.Expr.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "sort", "rsort")
	if call == nil {
		return
	}
	operation := "sort"
	if descending, _ := semanticquery.GlobalCall(ctx, call, "rsort"); descending != nil {
		operation = "rsort"
	}
	sortArgs := args(ctx, call, operation, 1)
	if len(sortArgs) != 1 || variable(sortArgs[0]) != window {
		return
	}
	appendExpr := assign(body.Stmts[2])
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	middle, ok := appendExpr.Value.(*syntax.ArrayDimFetch)
	if !ok || middle.Curly || variable(middle.Var) != window {
		return
	}
	division := args(ctx, middle.Dim, "intdiv", 2)
	if len(division) != 2 || !integer(division[1], "2") {
		return
	}
	windowCount := args(ctx, division[0], "count", 1)
	if len(windowCount) != 1 || variable(windowCount[0]) != window {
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
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Count," + prefix + "Threshold," + prefix + "Probe," + prefix + "Key," + prefix + "Value," + prefix + "Values," + prefix + "Sorted," + prefix + "Distinct," + prefix + "Left," + prefix + "Right," + prefix + "Middle," + prefix + "Ranks," + prefix + "Size," + prefix + "Tree," + prefix + "Bit," + prefix + "Requested," + prefix + "Result," + prefix + "Position," + prefix + "Index," + prefix + "Step," + prefix + "Seek," + prefix + "Need," + prefix + "Next);" + body[1:len(body)-1]
	requested := "\\intdiv($" + width + ", 2) + 1"
	if operation == "rsort" {
		requested = "$" + width + " - \\intdiv($" + width + ", 2)"
	}
	replacement := fmt.Sprintf(`{
if ($%[2]s <= 0) {%[4]s}
%[3]sCount = \count($%[1]s);
if ($%[2]s > %[3]sCount) {return array();}
%[3]sThreshold = 0;
for (%[3]sProbe = %[3]sCount; %[3]sProbe > 0; %[3]sProbe = \intdiv(%[3]sProbe, 2)) {%[3]sThreshold++;}
if (%[3]sCount === \PHP_INT_MAX || $%[2]s < %[3]sThreshold) {%[4]s}
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (!\is_int(%[3]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null) {%[4]s}
}
%[3]sValues = \array_values($%[1]s);
%[3]sSorted = %[3]sValues;
\sort(%[3]sSorted);
%[3]sDistinct = array();
foreach (%[3]sSorted as %[3]sValue) {
if (%[3]sDistinct === array() || %[3]sValue !== %[3]sDistinct[\count(%[3]sDistinct) - 1]) {%[3]sDistinct[] = %[3]sValue;}
}
unset(%[3]sSorted);
%[3]sSize = \count(%[3]sDistinct);
%[3]sRanks = array();
foreach (%[3]sValues as %[3]sValue) {
%[3]sLeft = 0;
%[3]sRight = %[3]sSize;
while (%[3]sLeft < %[3]sRight) {
%[3]sMiddle = %[3]sLeft + \intdiv(%[3]sRight - %[3]sLeft, 2);
if (%[3]sDistinct[%[3]sMiddle] < %[3]sValue) {%[3]sLeft = %[3]sMiddle + 1;} else {%[3]sRight = %[3]sMiddle;}
}
%[3]sRanks[] = %[3]sLeft + 1;
}
unset(%[3]sValues);
%[3]sTree = \array_fill(0, %[3]sSize + 1, 0);
%[3]sBit = 1;
while (%[3]sBit <= \intdiv(%[3]sSize, 2)) {%[3]sBit *= 2;}
%[3]sRequested = %[5]s;
%[3]sResult = array();
for (%[3]sPosition = 0; %[3]sPosition < %[3]sCount; %[3]sPosition++) {
%[3]sIndex = %[3]sRanks[%[3]sPosition];
while (%[3]sIndex <= %[3]sSize) {
%[3]sTree[%[3]sIndex]++;
%[3]sStep = %[3]sIndex & (-%[3]sIndex);
if (%[3]sStep > %[3]sSize - %[3]sIndex) {break;}
%[3]sIndex += %[3]sStep;
}
if (%[3]sPosition >= $%[2]s) {
%[3]sIndex = %[3]sRanks[%[3]sPosition - $%[2]s];
while (%[3]sIndex <= %[3]sSize) {
%[3]sTree[%[3]sIndex]--;
%[3]sStep = %[3]sIndex & (-%[3]sIndex);
if (%[3]sStep > %[3]sSize - %[3]sIndex) {break;}
%[3]sIndex += %[3]sStep;
}
}
if (%[3]sPosition >= $%[2]s - 1) {
%[3]sSeek = 0;
%[3]sNeed = %[3]sRequested;
for (%[3]sStep = %[3]sBit; %[3]sStep > 0; %[3]sStep = \intdiv(%[3]sStep, 2)) {
if (%[3]sStep <= %[3]sSize - %[3]sSeek) {
%[3]sNext = %[3]sSeek + %[3]sStep;
if (%[3]sTree[%[3]sNext] < %[3]sNeed) {%[3]sNeed -= %[3]sTree[%[3]sNext];%[3]sSeek = %[3]sNext;}
}
}
%[3]sResult[] = %[3]sDistinct[%[3]sSeek];
}
}
return %[3]sResult;
}`, input, width, prefix, fallback, requested)
	return []diagnostic.Fix{{Title: "Maintain rolling integer order statistics", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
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
		prefix := "__custosWindowMedian"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Threshold", "Probe", "Key", "Value", "Values", "Sorted", "Distinct", "Left", "Right", "Middle", "Ranks", "Size", "Tree", "Bit", "Requested", "Result", "Position", "Index", "Step", "Seek", "Need", "Next"} {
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
