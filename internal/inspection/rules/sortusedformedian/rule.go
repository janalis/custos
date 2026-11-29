// Package sortusedformedian implements the native SortUsedForMedian inspection.
package sortusedformedian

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

const message = "Select the middle value directly: O(n log n) full sorting can become worst-case O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the middle-order-statistic inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForMedian" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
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
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 2 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Var.Name == "" || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	st, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return
	}
	call, ok := st.Expr.(*syntax.FuncCall)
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
	if len(sortArgs) != 1 || variable(sortArgs[0]) != input {
		return
	}
	ret, ok := fn.Body.Stmts[1].(*syntax.Return)
	if !ok {
		return
	}
	dim, ok := ret.Expr.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != input {
		return
	}
	division := args(ctx, dim.Dim, "intdiv", 2)
	if len(division) != 2 {
		return
	}
	two, ok := division[1].(*syntax.Literal)
	if !ok || two.LitKind != syntax.LitInt || two.Raw != "2" {
		return
	}
	count := args(ctx, division[0], "count", 1)
	if len(count) != 1 || variable(count[0]) != input {
		return
	}
	ctx.ReportNode(call, message, fix(ctx, fn, input, operation)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input, operation string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Count," + prefix + "Value," + prefix + "Key," + prefix + "Select);" + body[1:len(body)-1]
	rank := "\\intdiv(" + prefix + "Count, 2)"
	if operation == "rsort" {
		rank = prefix + "Count - 1 - \\intdiv(" + prefix + "Count, 2)"
	}
	replacement := fmt.Sprintf(`{
%[2]sCount = \count($%[1]s);
if (%[2]sCount === 0) {%[3]s}
foreach ($%[1]s as %[2]sKey => %[2]sValue) {
if (!\is_int(%[2]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[2]sKey) !== null) {%[3]s}
}
%[2]sSelect = static function (%[2]sSelf, array %[2]sItems, int %[2]sRank) {
while (true) {
%[2]sCount = \count(%[2]sItems);
if (%[2]sCount <= 5) {\sort(%[2]sItems);return %[2]sItems[%[2]sRank];}
%[2]sMedians = array();
%[2]sGroup = array();
foreach (%[2]sItems as %[2]sValue) {
%[2]sGroup[] = %[2]sValue;
if (\count(%[2]sGroup) === 5) {\sort(%[2]sGroup);%[2]sMedians[] = %[2]sGroup[2];%[2]sGroup = array();}
}
if (%[2]sGroup !== array()) {\sort(%[2]sGroup);%[2]sMedians[] = %[2]sGroup[\intdiv(\count(%[2]sGroup), 2)];}
%[2]sPivot = %[2]sSelf(%[2]sSelf, %[2]sMedians, \intdiv(\count(%[2]sMedians), 2));
unset(%[2]sMedians, %[2]sGroup);
%[2]sLess = array();
%[2]sGreater = array();
%[2]sEqual = 0;
foreach (%[2]sItems as %[2]sValue) {
if (%[2]sValue < %[2]sPivot) {%[2]sLess[] = %[2]sValue;} elseif (%[2]sValue > %[2]sPivot) {%[2]sGreater[] = %[2]sValue;} else {%[2]sEqual++;}
}
%[2]sLessCount = \count(%[2]sLess);
if (%[2]sRank < %[2]sLessCount) {%[2]sItems = %[2]sLess;unset(%[2]sLess, %[2]sGreater);continue;}
if (%[2]sRank < %[2]sLessCount + %[2]sEqual) {unset(%[2]sLess, %[2]sGreater);return %[2]sPivot;}
%[2]sRank -= %[2]sLessCount + %[2]sEqual;
%[2]sItems = %[2]sGreater;
unset(%[2]sLess, %[2]sGreater);
}
};
return %[2]sSelect(%[2]sSelect, \array_values($%[1]s), %[4]s);
}`, input, prefix, fallback, rank)
	return []diagnostic.Fix{{Title: "Select the integer middle value without full sorting", Risky: true, Edits: func() []diagnostic.TextEdit {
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
		prefix := "__custosMedian"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Value", "Key", "Select", "Self", "Items", "Rank", "Medians", "Group", "Pivot", "Less", "Greater", "Equal", "LessCount"} {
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
