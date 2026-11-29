// Package quadraticinversioncount implements the native QuadraticInversionCount inspection.
package quadraticinversioncount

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

const message = "Count earlier larger ranks: O(n²) pair comparisons can become O(n log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the inversion-count inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "QuadraticInversionCount" }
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

func stmtAssignment(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	return assignment(st.Expr)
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

func header(loop *syntax.For, index, bound string) bool {
	if len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return false
	}
	condition, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TLess || variable(condition.Left) != index || variable(condition.Right) != bound {
		return false
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	return ok && step.Op.Kind == syntax.TInc && variable(step.Var) == index
}

func indexed(e syntax.Expr, input, index string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	return ok && !dim.Curly && variable(dim.Var) == input && variable(dim.Dim) == index
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 4 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	zero := stmtAssignment(fn.Body.Stmts[0])
	if zero == nil || !integer(zero.Value, "0") {
		return
	}
	total := variable(zero.Var)
	if badName(total) || total == input {
		return
	}
	size := stmtAssignment(fn.Body.Stmts[1])
	if size == nil {
		return
	}
	bound := variable(size.Var)
	if badName(bound) || bound == input || bound == total {
		return
	}
	call, ok := size.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	call, _ = semanticquery.GlobalCall(ctx, call, "count")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != input {
		return
	}
	outer, ok := fn.Body.Stmts[2].(*syntax.For)
	if !ok || len(outer.Init) != 1 {
		return
	}
	outerStart := assignment(outer.Init[0])
	if outerStart == nil || !integer(outerStart.Value, "0") {
		return
	}
	i := variable(outerStart.Var)
	if badName(i) || i == input || i == total || i == bound || !header(outer, i, bound) {
		return
	}
	inner, ok := only(outer.Body).(*syntax.For)
	if !ok || len(inner.Init) != 1 {
		return
	}
	innerStart := assignment(inner.Init[0])
	if innerStart == nil {
		return
	}
	j := variable(innerStart.Var)
	if badName(j) || j == input || j == total || j == bound || j == i || !header(inner, j, bound) {
		return
	}
	next, ok := innerStart.Value.(*syntax.Binary)
	if !ok || next.Op.Kind != syntax.TPlus || variable(next.Left) != i || !integer(next.Right, "1") {
		return
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	greater, ok := test.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || !indexed(greater.Left, input, i) || !indexed(greater.Right, input, j) {
		return
	}
	increment, ok := only(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	step, ok := increment.Expr.(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != total {
		return
	}
	ret, ok := fn.Body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != total {
		return
	}
	ctx.ReportNode(outer, message, fix(ctx, fn, input)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Count," + prefix + "Position," + prefix + "Key," + prefix + "Value," + prefix + "Sorted," + prefix + "Distinct," + prefix + "Size," + prefix + "Tree," + prefix + "Processed," + prefix + "Total," + prefix + "Left," + prefix + "Right," + prefix + "Middle," + prefix + "Rank," + prefix + "Prefix," + prefix + "Index," + prefix + "Step," + prefix + "Larger);" + body[1:len(body)-1]
	replacement := fmt.Sprintf(`{
%[2]sCount = \count($%[1]s);
if (%[2]sCount < 2 || %[2]sCount === \PHP_INT_MAX) {%[3]s}
%[2]sPosition = 0;
foreach ($%[1]s as %[2]sKey => %[2]sValue) {
if (%[2]sKey !== %[2]sPosition || !\is_int(%[2]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[2]sKey) !== null) {%[3]s}
%[2]sPosition++;
}
%[2]sSorted = $%[1]s;
\sort(%[2]sSorted);
%[2]sDistinct = array();
foreach (%[2]sSorted as %[2]sValue) {
if (%[2]sDistinct === array() || %[2]sValue !== %[2]sDistinct[\count(%[2]sDistinct) - 1]) {%[2]sDistinct[] = %[2]sValue;}
}
unset(%[2]sSorted);
%[2]sSize = \count(%[2]sDistinct);
%[2]sTree = \array_fill(0, %[2]sSize + 1, 0);
%[2]sProcessed = 0;
%[2]sTotal = 0;
foreach ($%[1]s as %[2]sValue) {
%[2]sLeft = 0;
%[2]sRight = %[2]sSize;
while (%[2]sLeft < %[2]sRight) {
%[2]sMiddle = %[2]sLeft + \intdiv(%[2]sRight - %[2]sLeft, 2);
if (%[2]sDistinct[%[2]sMiddle] < %[2]sValue) {%[2]sLeft = %[2]sMiddle + 1;} else {%[2]sRight = %[2]sMiddle;}
}
%[2]sRank = %[2]sLeft + 1;
%[2]sPrefix = 0;
%[2]sIndex = %[2]sRank;
while (%[2]sIndex > 0) {
%[2]sPrefix += %[2]sTree[%[2]sIndex];
%[2]sStep = %[2]sIndex & (-%[2]sIndex);
%[2]sIndex -= %[2]sStep;
}
%[2]sLarger = %[2]sProcessed - %[2]sPrefix;
if (%[2]sLarger > \PHP_INT_MAX - %[2]sTotal) {%[3]s}
%[2]sTotal += %[2]sLarger;
%[2]sIndex = %[2]sRank;
while (%[2]sIndex <= %[2]sSize) {
%[2]sTree[%[2]sIndex]++;
%[2]sStep = %[2]sIndex & (-%[2]sIndex);
if (%[2]sStep > %[2]sSize - %[2]sIndex) {break;}
%[2]sIndex += %[2]sStep;
}
%[2]sProcessed++;
}
return %[2]sTotal;
}`, input, prefix, fallback)
	return []diagnostic.Fix{{Title: "Count strict inversions with integer ranks", Risky: true, Edits: func() []diagnostic.TextEdit {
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
		prefix := "__custosInversions"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Position", "Key", "Value", "Sorted", "Distinct", "Size", "Tree", "Processed", "Total", "Left", "Right", "Middle", "Rank", "Prefix", "Index", "Step", "Larger"} {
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
