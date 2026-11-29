// Package sortusedfortopk implements the native SortUsedForTopK inspection.
package sortusedfortopk

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage."

type rule struct{}

// New constructs the sorted-prefix inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "SortUsedForTopK" }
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

func positiveCount(e syntax.Expr) (int64, bool) {
	lit, ok := e.(*syntax.Literal)
	if !ok || lit.LitKind != syntax.LitInt || lit.Raw == "" || len(lit.Raw) > 19 || lit.Raw[0] < '1' || lit.Raw[0] > '9' {
		return 0, false
	}
	for _, c := range lit.Raw {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(lit.Raw, 10, 64)
	return v, err == nil
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 2 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || syntax.Superglobal(p.Var.Name) || p.Var.Name == "this" {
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
	slice := args(ctx, ret.Expr, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != input {
		return
	}
	zero, ok := slice[1].(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return
	}
	count, ok := positiveCount(slice[2])
	if !ok {
		return
	}
	ctx.ReportNode(call, message, fix(ctx, fn, input, operation, count)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input, operation string, count int64) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Count," + prefix + "Value," + prefix + "Key," + prefix + "Heap," + prefix + "Size," + prefix + "Hole," + prefix + "Parent," + prefix + "Temp," + prefix + "Child);" + body[1:len(body)-1]
	better, worse, ordered := "<", ">", ">="
	if operation == "rsort" {
		better, worse, ordered = ">", "<", "<="
	}
	replacement := fmt.Sprintf(`{
%[3]sCount = \count($%[1]s);
if (%[3]sCount <= %[2]d) {%[4]s}
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (!\is_int(%[3]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null) {%[4]s}
}
%[3]sHeap = array();
%[3]sSize = 0;
foreach ($%[1]s as %[3]sValue) {
if (%[3]sSize < %[2]d) {
%[3]sHole = %[3]sSize;
%[3]sHeap[] = %[3]sValue;
%[3]sSize++;
while (%[3]sHole > 0) {
%[3]sParent = \intdiv(%[3]sHole - 1, 2);
if (%[3]sHeap[%[3]sHole] %[5]s %[3]sHeap[%[3]sParent]) {
%[3]sTemp = %[3]sHeap[%[3]sHole];
%[3]sHeap[%[3]sHole] = %[3]sHeap[%[3]sParent];
%[3]sHeap[%[3]sParent] = %[3]sTemp;
%[3]sHole = %[3]sParent;
} else {break;}
}
} elseif (%[3]sValue %[6]s %[3]sHeap[0]) {
%[3]sHeap[0] = %[3]sValue;
%[3]sHole = 0;
while (%[3]sHole < \intdiv(%[3]sSize, 2)) {
%[3]sChild = %[3]sHole * 2 + 1;
if (%[3]sChild + 1 < %[3]sSize && %[3]sHeap[%[3]sChild + 1] %[5]s %[3]sHeap[%[3]sChild]) {%[3]sChild++;}
if (%[3]sHeap[%[3]sHole] %[7]s %[3]sHeap[%[3]sChild]) {break;}
%[3]sTemp = %[3]sHeap[%[3]sHole];
%[3]sHeap[%[3]sHole] = %[3]sHeap[%[3]sChild];
%[3]sHeap[%[3]sChild] = %[3]sTemp;
%[3]sHole = %[3]sChild;
}
}
}
\%[8]s(%[3]sHeap);
return %[3]sHeap;
}`, input, count, prefix, fallback, worse, better, ordered, operation)
	return []diagnostic.Fix{{Title: "Retain the integer prefix with a bounded heap", Risky: true, Edits: func() []diagnostic.TextEdit {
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
		prefix := "__custosTopK"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Value", "Key", "Heap", "Size", "Hole", "Parent", "Temp", "Child"} {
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
