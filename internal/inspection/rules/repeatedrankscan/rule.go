// Package repeatedrankscan implements the native RepeatedRankScan inspection.
package repeatedrankscan

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedRankScan" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	shape, ok := recognize(ctx.File, fn)
	if !ok {
		return
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		ctx.ReportNode(shape.outer, "Sort once and binary-search ranks: O(n*q) counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space; count every strictly smaller value.")
		return
	}

	p := freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + p + "Sorted," + p + "Value," + p + "Query," + p + "Key," + p + "Count," + p + "Left," + p + "Right," + p + "Mid," + p + "Result);" + body[1:len(body)-1]
	template := `{
@P@Count = \count(@VALUES@);
if (@P@Count < 2 || \count(@QUERIES@) < @P@Count) {@FALLBACK@}
foreach (@VALUES@ as @P@Key => @P@Value) {if (!\is_int(@P@Value) || \ReflectionReference::fromArrayElement(@VALUES@, @P@Key) !== null) {@FALLBACK@}}
foreach (@QUERIES@ as @P@Key => @P@Query) {if (!\is_int(@P@Query) || \ReflectionReference::fromArrayElement(@QUERIES@, @P@Key) !== null) {@FALLBACK@}}
@P@Sorted = \array_values(@VALUES@);
\sort(@P@Sorted, \SORT_REGULAR);
@P@Result = array();
foreach (@QUERIES@ as @P@Query) {
@P@Left = 0;
@P@Right = @P@Count;
while (@P@Left < @P@Right) {
@P@Mid = @P@Left + \intdiv(@P@Right - @P@Left, 2);
if (@P@Sorted[@P@Mid] < @P@Query) {@P@Left = @P@Mid + 1;} else {@P@Right = @P@Mid;}
}
@P@Result[] = @P@Left;
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+fn.Params[0].Var.Name, "@QUERIES@", "$"+fn.Params[1].Var.Name, "@FALLBACK@", fallback, "@P@", p).Replace(template)

	ctx.ReportNode(shape.outer, "Sort once and binary-search ranks: O(n*q) counting can become O(n*log(n)+q*log(n)) with O(n) auxiliary space; count every strictly smaller value.", diagnostic.Fix{Title: "Sort and index ranks (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
}

type rankScan struct {
	outer *syntax.Foreach
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func sole(n syntax.Stmt) syntax.Stmt {
	if b, ok := n.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return n
}

func recognize(file *syntax.File, fn *syntax.Function) (rankScan, bool) {
	no := rankScan{}
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(file, fn.Body.Span()) {
		return no, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return no, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return no, false
		}
	}

	if hasTicks(file) {
		return no, false
	}
	observable := false
	syntax.Inspect(fn.Body, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok && syntax.Superglobal(v.Name) {
			observable = true
		}
		return !observable
	})
	if observable {
		return no, false
	}
	init, ok := fn.Body.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	assign, ok := init.Expr.(*syntax.Assign)
	if !ok || assign.ByRef || assign.Op.Kind != syntax.TEqual {
		return no, false
	}
	empty, ok := assign.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return no, false
	}
	out := variable(assign.Var)
	if out == "" {
		return no, false
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != fn.Params[1].Var.Name {
		return no, false
	}
	outerBody, ok := outer.Body.(*syntax.Block)
	if !ok || len(outerBody.Stmts) != 3 {
		return no, false
	}
	countInit, ok := outerBody.Stmts[0].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	countAssign, ok := countInit.Expr.(*syntax.Assign)
	if !ok || countAssign.ByRef || countAssign.Op.Kind != syntax.TEqual {
		return no, false
	}
	counter := variable(countAssign.Var)
	zero, ok := countAssign.Value.(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return no, false
	}
	inner, ok := outerBody.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != fn.Params[0].Var.Name {
		return no, false
	}
	seen := map[string]bool{}
	for _, name := range []string{out, counter, fn.Params[0].Var.Name, fn.Params[1].Var.Name, variable(outer.Value), variable(inner.Value)} {
		if name == "" || seen[name] {
			return no, false
		}
		seen[name] = true
	}
	test, ok := sole(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return no, false
	}
	less, ok := test.Cond.(*syntax.Binary)
	if !ok || less.Op.Kind != syntax.TLess || variable(less.Left) != variable(inner.Value) || variable(less.Right) != variable(outer.Value) {
		return no, false
	}

	stmt, ok := sole(test.Body).(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	inc, ok := stmt.Expr.(*syntax.IncDec)
	if !ok || inc.Op.Kind != syntax.TInc || variable(inc.Var) != counter {
		return no, false
	}
	output, ok := outerBody.Stmts[2].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	outputAssign, ok := output.Expr.(*syntax.Assign)
	if !ok || outputAssign.ByRef || outputAssign.Op.Kind != syntax.TEqual || variable(outputAssign.Value) != counter {
		return no, false
	}
	target, ok := outputAssign.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Dim != nil || variable(target.Var) != out {
		return no, false
	}

	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return no, false
	}
	return rankScan{outer}, true
}

func freshPrefix(fn *syntax.Function) string {
	names := map[string]bool{}
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosRank"
		if candidate > 0 {
			prefix += strconv.Itoa(candidate)
		}
		taken := false
		for _, suffix := range []string{"Sorted", "Value", "Query", "Key", "Count", "Left", "Right", "Mid", "Result"} {
			if names[prefix+suffix] {
				taken = true
				break
			}
		}
		if !taken {
			return "$" + prefix
		}
	}
}

type ticksKey struct{}

func hasTicks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item != nil && item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}
