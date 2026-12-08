// Package quadratictwosumsearch implements the native QuadraticTwoSumSearch inspection.
package quadratictwosumsearch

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

const message = "Look up integer complements: O(n²) pair searching can become expected O(n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the pair-sum inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "QuadraticTwoSumSearch" }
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
	input, target := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	if input == target {
		return
	}
	size := stmtAssignment(fn.Body.Stmts[0])
	if size == nil {
		return
	}
	bound := variable(size.Var)
	if badName(bound) || bound == input || bound == target {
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
	outer, ok := fn.Body.Stmts[1].(*syntax.For)
	if !ok || len(outer.Init) != 1 {
		return
	}
	outerStart := assignment(outer.Init[0])
	if outerStart == nil || !integer(outerStart.Value, "0") {
		return
	}
	i := variable(outerStart.Var)
	if badName(i) || i == input || i == target || i == bound || !header(outer, i, bound) {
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
	if badName(j) || j == input || j == target || j == bound || j == i || !header(inner, j, bound) {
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
	equal, ok := test.Cond.(*syntax.Binary)
	if !ok || equal.Op.Kind != syntax.TIsIdentical {
		return
	}
	if _, _, ok := astquery.Operands(equal, func(first, second syntax.Expr) bool {
		sum, ok := first.(*syntax.Binary)
		return ok && sum.Op.Kind == syntax.TPlus && indexed(sum.Left, input, i) && indexed(sum.Right, input, j) && variable(second) == target
	}); !ok {
		return
	}
	hit, ok := only(test.Body).(*syntax.Return)
	if !ok {
		return
	}
	truth, ok := astquery.BoolConst(hit.Expr)
	if !ok || !truth {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok {
		return
	}
	truth, ok = astquery.BoolConst(ret.Expr)
	if !ok || truth {
		return
	}
	ctx.ReportNode(outer, message, fix(ctx, fn, input, target)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input, target string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Position," + prefix + "Key," + prefix + "Value," + prefix + "Seen," + prefix + "Complement);" + body[1:len(body)-1]
	replacement := fmt.Sprintf(`{
%[3]sPosition = 0;
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (%[3]sKey !== %[3]sPosition || !\is_int(%[3]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null) {%[4]s}
if ((%[3]sValue > 0 && $%[2]s < \PHP_INT_MIN + %[3]sValue) || (%[3]sValue < 0 && $%[2]s > \PHP_INT_MAX + %[3]sValue)) {%[4]s}
%[3]sPosition++;
}
%[3]sSeen = array();
foreach ($%[1]s as %[3]sValue) {
%[3]sComplement = $%[2]s - %[3]sValue;
if (isset(%[3]sSeen[%[3]sComplement])) {return true;}
%[3]sSeen[%[3]sValue] = true;
}
return false;
}`, input, target, prefix, fallback)
	return []diagnostic.Fix{{Title: "Search earlier integer complements", Risky: true, Edits: func() []diagnostic.TextEdit {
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
		prefix := "__custosTwoSum"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Position", "Key", "Value", "Seen", "Complement"} {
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
