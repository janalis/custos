// Package repeatedrangeextremum implements the native RepeatedRangeExtremum inspection.
package repeatedrangeextremum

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

const message = "Index repeated range extrema: O(n*q) slicing and scanning can become O(n+q log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the repeated range-extremum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedRangeExtremum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func assign(s syntax.Stmt) *syntax.Assign {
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

func queryIndex(e syntax.Expr, query, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != query {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 2 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if values == queries {
		return
	}
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != queries {
		return
	}
	query := variable(loop.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	statement := loop.Body
	if body, ok := statement.(*syntax.Block); ok {
		if len(body.Stmts) != 1 {
			return
		}
		statement = body.Stmts[0]
	}
	appendExpr := assign(statement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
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
	if len(slice) != 3 || variable(slice[0]) != values || !queryIndex(slice[1], query, "0") || !queryIndex(slice[2], query, "1") {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	ctx.ReportNode(loop, message, fix(ctx, fn, values, queries, operation)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, values, queries, operation string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Count," + prefix + "Value," + prefix + "Key," + prefix + "Tree," + prefix + "Leaf," + prefix + "Node," + prefix + "Child," + prefix + "Depth," + prefix + "QueryKey," + prefix + "Query," + prefix + "Offset," + prefix + "Length," + prefix + "Left," + prefix + "Right," + prefix + "Best," + prefix + "Index," + prefix + "Result);" + body[1:len(body)-1]
	better := "<"
	if operation == "max" {
		better = ">"
	}
	replacement := fmt.Sprintf(`{
%[3]sCount = \count($%[1]s);
if (%[3]sCount < 2 || \count($%[2]s) < %[3]sCount || %[3]sCount > \intdiv(\PHP_INT_MAX, 2)) {%[4]s}
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (!\is_int(%[3]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null) {%[4]s}
}
%[3]sTree = \array_fill(0, %[3]sCount * 2, 0);
%[3]sLeaf = %[3]sCount;
foreach ($%[1]s as %[3]sValue) {%[3]sTree[%[3]sLeaf] = %[3]sValue; %[3]sLeaf++;}
for (%[3]sNode = %[3]sCount - 1; %[3]sNode > 0; %[3]sNode--) {
%[3]sChild = %[3]sNode * 2;
%[3]sTree[%[3]sNode] = %[3]sTree[%[3]sChild] %[5]s %[3]sTree[%[3]sChild + 1] ? %[3]sTree[%[3]sChild] : %[3]sTree[%[3]sChild + 1];
}
%[3]sDepth = 0;
for (%[3]sNode = %[3]sCount * 2 - 1; %[3]sNode > 0; %[3]sNode = \intdiv(%[3]sNode, 2)) {%[3]sDepth++;}
%[3]sResult = array();
foreach ($%[2]s as %[3]sQueryKey => %[3]sQuery) {
if (!\is_array(%[3]sQuery) || \count(%[3]sQuery) !== 2 || !\array_key_exists(0, %[3]sQuery) || !\array_key_exists(1, %[3]sQuery) || !\is_int(%[3]sQuery[0]) || !\is_int(%[3]sQuery[1]) || %[3]sQuery[0] < 0 || %[3]sQuery[1] <= 0 || \ReflectionReference::fromArrayElement($%[2]s, %[3]sQueryKey) !== null || \ReflectionReference::fromArrayElement(%[3]sQuery, 0) !== null || \ReflectionReference::fromArrayElement(%[3]sQuery, 1) !== null) {%[4]s}
%[3]sOffset = %[3]sQuery[0];
if (%[3]sOffset >= %[3]sCount) {%[4]s}
%[3]sLength = %[3]sQuery[1];
if (%[3]sLength > %[3]sCount - %[3]sOffset) {%[3]sLength = %[3]sCount - %[3]sOffset;}
%[3]sLeft = %[3]sCount + %[3]sOffset;
%[3]sRight = %[3]sLeft + %[3]sLength;
%[3]sBest = %[3]sTree[%[3]sLeft];
if (%[3]sLength <= %[3]sDepth) {
for (%[3]sIndex = %[3]sLeft + 1; %[3]sIndex < %[3]sRight; %[3]sIndex++) {
if (%[3]sTree[%[3]sIndex] %[5]s %[3]sBest) {%[3]sBest = %[3]sTree[%[3]sIndex];}
}
} else {
while (%[3]sLeft < %[3]sRight) {
if (%[3]sLeft %% 2 !== 0) {if (%[3]sTree[%[3]sLeft] %[5]s %[3]sBest) {%[3]sBest = %[3]sTree[%[3]sLeft];} %[3]sLeft++;}
if (%[3]sRight %% 2 !== 0) {%[3]sRight--;if (%[3]sTree[%[3]sRight] %[5]s %[3]sBest) {%[3]sBest = %[3]sTree[%[3]sRight];}}
%[3]sLeft = \intdiv(%[3]sLeft, 2);
%[3]sRight = \intdiv(%[3]sRight, 2);
}
}
%[3]sResult[] = %[3]sBest;
}
return %[3]sResult;
}`, values, queries, prefix, fallback, better)
	return []diagnostic.Fix{{Title: "Index repeated integer range extrema", Risky: true, Edits: func() []diagnostic.TextEdit {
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
		prefix := "__custosRangeExtremum"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Value", "Key", "Tree", "Leaf", "Node", "Child", "Depth", "QueryKey", "Query", "Offset", "Length", "Left", "Right", "Best", "Index", "Result"} {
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
