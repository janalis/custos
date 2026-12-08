// Package repeatedgroupedextremum implements the native RepeatedGroupedExtremum inspection.
package repeatedgroupedextremum

import (
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedGroupedExtremum" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	shape, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		ctx.ReportNode(shape.outer, "Find extrema by group once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; preserve strict groups and empty-match exceptions.")
		return
	}
	p := freshPrefix(fn)
	raw := func(n syntax.Node) string { return string(ctx.File.Src[n.Span().Start:n.Span().End]) }
	keys, rows := "$"+fn.Params[0].Var.Name, "$"+fn.Params[1].Var.Name
	field := raw(shape.field)
	amountField := raw(shape.amount)
	old := raw(fn.Body)
	cleanup := "unset(" + p + "Buckets," + p + "Key," + p + "Row," + p + "Field," + p + "Index," + p + "Result," + p + "Position," + p + "FieldKey," + p + "Amount);"
	fallback := cleanup + old[1:len(old)-1]
	// Tokens are substituted after formatting to keep the generated PHP readable.
	template := `{
if (!\is_array(@KEYS@) || !\is_array(@ROWS@)) {@FALLBACK@}
foreach (@KEYS@ as @P@Position => @P@Key) {if ((!\is_int(@P@Key) && !\is_string(@P@Key)) || \ReflectionReference::fromArrayElement(@KEYS@, @P@Position) !== null) {@FALLBACK@}}
@P@Buckets = array();
foreach (@ROWS@ as @P@Position => @P@Row) {
if (\ReflectionReference::fromArrayElement(@ROWS@, @P@Position) !== null || !\is_array(@P@Row) || !\array_key_exists(@FIELD@, @P@Row) || !\array_key_exists(@AMOUNT@, @P@Row) || (!\is_int(@P@Row[@FIELD@]) && !\is_string(@P@Row[@FIELD@]))) {@FALLBACK@}
foreach (@P@Row as @P@FieldKey => @P@Field) {if ((!\is_scalar(@P@Field) && @P@Field !== null) || \ReflectionReference::fromArrayElement(@P@Row, @P@FieldKey) !== null) {@FALLBACK@}}
@P@Index = (\is_int(@P@Row[@FIELD@]) ? 'i:' : 's:') . @P@Row[@FIELD@];
@P@Amount = @P@Row[@AMOUNT@];
if (!\is_int(@P@Amount)) {@FALLBACK@}
if (!isset(@P@Buckets[@P@Index]) || @P@Amount @COMPARE@ @P@Buckets[@P@Index]) {@P@Buckets[@P@Index] = @P@Amount;}
}
@P@Result = array();
foreach (@KEYS@ as @P@Key) {
@P@Index = (\is_int(@P@Key) ? 'i:' : 's:') . @P@Key;
if (!isset(@P@Buckets[@P@Index])) {@FALLBACK@}
@P@Result[@P@Key] = @P@Buckets[@P@Index];
}
return @P@Result;
}`
	comparison := "<"
	if shape.operation == "max" {
		comparison = ">"
	}
	text := strings.NewReplacer("@COMPARE@", comparison, "@KEYS@", keys, "@ROWS@", rows, "@FIELD@", field, "@AMOUNT@", amountField, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	ctx.ReportNode(shape.outer, "Find extrema by group once: O(n*m) repeated scanning becomes expected O(n+m) with O(m) auxiliary space; preserve strict groups and empty-match exceptions.", diagnostic.Fix{Title: "Index grouped extrema (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
}

type groupedExtremum struct {
	outer     *syntax.Foreach
	field     *syntax.Literal
	amount    *syntax.Literal
	operation string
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

func recognize(ctx *analysis.Context, fn *syntax.Function) (groupedExtremum, bool) {
	file := ctx.File
	no := groupedExtremum{}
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
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != fn.Params[0].Var.Name {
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
	matchInit, ok := countAssign.Value.(*syntax.Array)
	if !ok || len(matchInit.Items) != 0 {
		return no, false
	}

	inner, ok := outerBody.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != fn.Params[1].Var.Name {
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
	eq, ok := test.Cond.(*syntax.Binary)
	if !ok || eq.Op.Kind != syntax.TIsIdentical {
		return no, false
	}
	read, _, ok := astquery.Operands(eq, func(_, second syntax.Expr) bool { return variable(second) == variable(outer.Value) })
	if !ok {
		return no, false
	}
	fetch, ok := read.(*syntax.ArrayDimFetch)
	if !ok || variable(fetch.Var) != variable(inner.Value) {
		return no, false
	}
	field, ok := fetch.Dim.(*syntax.Literal)
	if !ok || field.LitKind != syntax.LitString {
		return no, false
	}
	stmt, ok := sole(test.Body).(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	add, ok := stmt.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TEqual {
		return no, false
	}
	appendTarget, ok := add.Var.(*syntax.ArrayDimFetch)
	if !ok || appendTarget.Dim != nil || variable(appendTarget.Var) != counter {
		return no, false
	}

	amountFetch, ok := add.Value.(*syntax.ArrayDimFetch)
	if !ok || variable(amountFetch.Var) != variable(inner.Value) {
		return no, false
	}
	amount, ok := amountFetch.Dim.(*syntax.Literal)
	if !ok || amount.LitKind != syntax.LitString {
		return no, false
	}

	output, ok := outerBody.Stmts[2].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	outputAssign, ok := output.Expr.(*syntax.Assign)
	if !ok || outputAssign.ByRef || outputAssign.Op.Kind != syntax.TEqual {
		return no, false
	}
	call, operation := semanticquery.GlobalCall(ctx, outputAssign.Value, "min", "max")
	if call == nil || call.Args == nil || len(call.Args.Args) != 1 {
		return no, false
	}
	arg, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || arg.Name != nil || arg.Unpack || arg.ByRef || variable(arg.Value) != counter {
		return no, false
	}
	group, ok := outputAssign.Var.(*syntax.ArrayDimFetch)
	if !ok || variable(group.Var) != out || variable(group.Dim) != variable(outer.Value) {
		return no, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return no, false
	}
	return groupedExtremum{outer, field, amount, operation}, true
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
		prefix := "__custosGroupedExtremum"
		if candidate > 0 {
			prefix += strconv.Itoa(candidate)
		}
		taken := false
		for _, suffix := range []string{"Buckets", "Key", "Row", "Field", "Index", "Result", "Position", "FieldKey", "Amount"} {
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
