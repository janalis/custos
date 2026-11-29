// Package repeatedintervalexistencescan implements the native RepeatedIntervalExistenceScan inspection.
package repeatedintervalexistencescan

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Sort once for interval existence: O(n*q) repeated scans can become O(n*log(n)+q*log(n)) time with O(n) auxiliary space."

type rule struct{}

// New constructs the inclusive interval-count inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedIntervalExistenceScan" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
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

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func queryIndex(e syntax.Expr, query, raw string) bool {
	dim, ok := e.(*syntax.ArrayDimFetch)
	if !ok || dim.Curly || variable(dim.Var) != query {
		return false
	}
	index, ok := dim.Dim.(*syntax.Literal)
	return ok && index.LitKind == syntax.LitInt && index.Raw == raw
}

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
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	body, ok := outer.Body.(*syntax.Block)
	if !ok || len(body.Stmts) != 3 {
		return
	}
	zero := assign(body.Stmts[0])
	if zero == nil {
		return
	}
	counter := variable(zero.Var)
	literal, ok := zero.Value.(*syntax.ConstFetch)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !ok || !strings.EqualFold(literal.Name.Value, "false") {
		return
	}
	inner, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != values {
		return
	}
	value := variable(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter {
		return
	}
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	both, ok := test.Cond.(*syntax.Binary)
	if !ok || both.Op.Kind != syntax.TBooleanAnd {
		return
	}
	lower, ok := both.Left.(*syntax.Binary)
	if !ok || lower.Op.Kind != syntax.TIsGreaterOrEqual || variable(lower.Left) != value || !queryIndex(lower.Right, query, "0") {
		return
	}
	upper, ok := both.Right.(*syntax.Binary)
	if !ok || upper.Op.Kind != syntax.TIsSmallerOrEqual || variable(upper.Left) != value || !queryIndex(upper.Right, query, "1") {
		return
	}
	matched, ok := test.Body.(*syntax.Block)
	if !ok || len(matched.Stmts) != 2 {
		return
	}
	set := assign(matched.Stmts[0])
	if set == nil || variable(set.Var) != counter {
		return
	}
	truth, ok := set.Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(truth.Name.Value, "true") {
		return
	}
	stop, ok := matched.Stmts[1].(*syntax.Break)
	if !ok || stop.Num != nil {
		return
	}
	appendExpr := assign(body.Stmts[2])
	if appendExpr == nil || variable(appendExpr.Value) != counter {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	ctx.ReportNode(outer, message, fix(ctx, fn, values, queries)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, values, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || hasObservableSource(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Count," + prefix + "Key," + prefix + "Value," + prefix + "Sorted," + prefix + "Lower," + prefix + "Index," + prefix + "QueryKey," + prefix + "Query," + prefix + "Result);" + body[1:len(body)-1]
	replacement := fmt.Sprintf(`{
%[3]sCount = \count($%[1]s);
if (%[3]sCount < 2 || \count($%[2]s) < %[3]sCount) {%[4]s}
foreach ($%[1]s as %[3]sKey => %[3]sValue) {
if (!\is_int(%[3]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[3]sKey) !== null) {%[4]s}
}
%[3]sSorted = \array_values($%[1]s);
\sort(%[3]sSorted);
%[3]sLower = static function (array %[3]sItems, int %[3]sNeedle) {
%[3]sLeft = 0;
%[3]sRight = \count(%[3]sItems);
while (%[3]sLeft < %[3]sRight) {
%[3]sMiddle = %[3]sLeft + \intdiv(%[3]sRight - %[3]sLeft, 2);
if (%[3]sItems[%[3]sMiddle] < %[3]sNeedle) {%[3]sLeft = %[3]sMiddle + 1;} else {%[3]sRight = %[3]sMiddle;}
}
return %[3]sLeft;
};
%[3]sResult = array();
foreach ($%[2]s as %[3]sQueryKey => %[3]sQuery) {
if (!\is_array(%[3]sQuery) || \count(%[3]sQuery) !== 2 || !\array_key_exists(0, %[3]sQuery) || !\array_key_exists(1, %[3]sQuery) || !\is_int(%[3]sQuery[0]) || !\is_int(%[3]sQuery[1]) || \ReflectionReference::fromArrayElement($%[2]s, %[3]sQueryKey) !== null || \ReflectionReference::fromArrayElement(%[3]sQuery, 0) !== null || \ReflectionReference::fromArrayElement(%[3]sQuery, 1) !== null) {%[4]s}
if (%[3]sQuery[0] > %[3]sQuery[1]) {%[3]sResult[] = false;continue;}
%[3]sIndex = %[3]sLower(%[3]sSorted, %[3]sQuery[0]);
%[3]sResult[] = %[3]sIndex < %[3]sCount && %[3]sSorted[%[3]sIndex] <= %[3]sQuery[1];
}
return %[3]sResult;
}`, values, queries, prefix, fallback)
	return []diagnostic.Fix{{Title: "Answer interval existence with binary searches", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}

type sourceObservabilityKey struct{}

func hasObservableSource(file *syntax.File) bool {
	return file.Memo(sourceObservabilityKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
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
		prefix := "__custosIntervalExists"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Value", "Sorted", "Lower", "Index", "Items", "Needle", "Left", "Right", "Middle", "QueryKey", "Query", "Result"} {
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
