// Package quadraticmodeselection implements the native QuadraticModeSelection inspection.
package quadraticmodeselection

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
func (rule) ID() string               { return "QuadraticModeSelection" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	shape, ok := recognize(ctx.File, fn)
	if !ok {
		return
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		ctx.ReportNode(shape.outer, "Count candidate frequencies once: O(n*n) strict mode selection can become expected O(n) time with O(n) auxiliary space.")
		return
	}

	p := freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + p + "Counts," + p + "Value," + p + "Key," + p + "Hash," + p + "Maximum," + p + "Winner);" + body[1:len(body)-1]
	template := `{
foreach (@VALUES@ as @P@Key => @P@Value) {if ((!\is_int(@P@Value) && !\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@VALUES@, @P@Key) !== null) {@FALLBACK@}}
@P@Counts = array();
foreach (@VALUES@ as @P@Value) {
@P@Hash = (\is_int(@P@Value) ? 'i:' : 's:') . @P@Value;
@P@Counts[@P@Hash] = isset(@P@Counts[@P@Hash]) ? @P@Counts[@P@Hash] + 1 : 1;
}
@P@Maximum = 0;
@P@Winner = null;
foreach (@VALUES@ as @P@Value) {
@P@Hash = (\is_int(@P@Value) ? 'i:' : 's:') . @P@Value;
if (@P@Counts[@P@Hash] > @P@Maximum) {@P@Maximum = @P@Counts[@P@Hash]; @P@Winner = @P@Value;}
}
return @P@Winner;
}`
	text := strings.NewReplacer("@VALUES@", "$"+fn.Params[0].Var.Name, "@FALLBACK@", fallback, "@P@", p).Replace(template)

	ctx.ReportNode(shape.outer, "Count candidate frequencies once: O(n*n) strict mode selection can become expected O(n) time with O(n) auxiliary space.", diagnostic.Fix{Title: "Select the first mode from frequencies (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
}

type modeScan struct {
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

func recognize(file *syntax.File, fn *syntax.Function) (modeScan, bool) {
	no := modeScan{}
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Stmts) != 4 || astquery.HasComment(file, fn.Body.Span()) {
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

	if hasObservableSource(file) {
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
	zeroMax, ok := assign.Value.(*syntax.Literal)
	if !ok || zeroMax.LitKind != syntax.LitInt || zeroMax.Raw != "0" {
		return no, false
	}
	maximum := variable(assign.Var)
	winnerInit, ok := fn.Body.Stmts[1].(*syntax.ExprStmt)
	if !ok {
		return no, false
	}
	winnerAssign, ok := winnerInit.Expr.(*syntax.Assign)
	if !ok || winnerAssign.ByRef || winnerAssign.Op.Kind != syntax.TEqual {
		return no, false
	}
	null, ok := winnerAssign.Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(null.Name.Value, "null") {
		return no, false
	}
	winner := variable(winnerAssign.Var)
	outer, ok := fn.Body.Stmts[2].(*syntax.Foreach)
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
	zero, ok := countAssign.Value.(*syntax.Literal)
	if !ok || zero.LitKind != syntax.LitInt || zero.Raw != "0" {
		return no, false
	}
	inner, ok := outerBody.Stmts[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil || variable(inner.Expr) != fn.Params[0].Var.Name {
		return no, false
	}
	seen := map[string]bool{}
	for _, name := range []string{maximum, winner, counter, fn.Params[0].Var.Name, variable(outer.Value), variable(inner.Value)} {
		if name == "" || name == "this" || seen[name] {
			return no, false
		}
		seen[name] = true
	}
	test, ok := sole(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) > 0 {
		return no, false
	}
	same, ok := test.Cond.(*syntax.Binary)
	if !ok || same.Op.Kind != syntax.TIsIdentical {
		return no, false
	}
	if _, _, ok := astquery.Operands(same, func(first, second syntax.Expr) bool {
		return variable(first) == variable(inner.Value) && variable(second) == variable(outer.Value)
	}); !ok {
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
	update, ok := outerBody.Stmts[2].(*syntax.If)
	if !ok || update.Else != nil || len(update.ElseIfs) > 0 {
		return no, false
	}
	greater, ok := update.Cond.(*syntax.Binary)
	if !ok || greater.Op.Kind != syntax.TGreater || variable(greater.Left) != counter || variable(greater.Right) != maximum {
		return no, false
	}
	updates, ok := update.Body.(*syntax.Block)
	if !ok || len(updates.Stmts) != 2 {
		return no, false
	}
	for i, pair := range [][2]string{{maximum, counter}, {winner, variable(outer.Value)}} {
		st, ok := updates.Stmts[i].(*syntax.ExprStmt)
		if !ok {
			return no, false
		}
		a, ok := st.Expr.(*syntax.Assign)
		if !ok || a.ByRef || a.Op.Kind != syntax.TEqual || variable(a.Var) != pair[0] || variable(a.Value) != pair[1] {
			return no, false
		}
	}
	ret, ok := fn.Body.Stmts[3].(*syntax.Return)
	if !ok || variable(ret.Expr) != winner {
		return no, false
	}

	return modeScan{outer}, true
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
		prefix := "__custosMode"
		if candidate > 0 {
			prefix += strconv.Itoa(candidate)
		}
		taken := false
		for _, suffix := range []string{"Counts", "Value", "Key", "Hash", "Maximum", "Winner"} {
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
