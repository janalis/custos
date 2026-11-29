// Package repeatedrangebitwiseor implements the native RepeatedRangeBitwiseOr inspection.
package repeatedrangebitwiseor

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

const message = "Index range bitwise OR: repeated slice scans can become O(n log n + q) time with O(n log n) auxiliary space."

type rule struct{}

// New constructs the repeated range bitwise-OR inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeBitwiseOr" }
func (rule) Semantic()   {}
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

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
	body, params, byRef := callable(n)
	if byRef || len(params) != 2 || body == nil || len(body.Stmts) != 3 {
		return
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	values, queries := params[0].Var.Name, params[1].Var.Name
	if values == queries {
		return
	}
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	out := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if badName(out) || out == values || out == queries || !ok || len(empty.Items) != 0 {
		return
	}
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	if badName(query) || query == values || query == queries || query == out {
		return
	}
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || (len(queryBody.Stmts) != 3 && len(queryBody.Stmts) != 4) {
		return
	}
	statements := queryBody.Stmts
	zero := assign(statements[0])
	innerAt, appendAt := 1, 2
	materialized := ""
	var sliceExpr syntax.Expr
	if len(statements) == 4 {
		first, second := assign(statements[0]), assign(statements[1])
		if first == nil || second == nil {
			return
		}
		local := first
		zero = second
		if literal, ok := first.Value.(*syntax.Literal); ok && literal.LitKind == syntax.LitInt && literal.Raw == "0" {
			zero, local = first, second
		}
		materialized = variable(local.Var)
		if badName(materialized) {
			return
		}
		sliceExpr = local.Value
		innerAt, appendAt = 2, 3
	}
	if zero == nil {
		return
	}
	counter := variable(zero.Var)
	literal, ok := zero.Value.(*syntax.Literal)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	inner, ok := statements[innerAt].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	if materialized != "" {
		if variable(inner.Expr) != materialized {
			return
		}
	} else {
		sliceExpr = inner.Expr
	}
	slice := args(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != values || !queryIndex(slice[1], query, "0") || !queryIndex(slice[2], query, "1") {
		return
	}
	value := variable(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter {
		return
	}
	statement, ok := only(inner.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	update, ok := statement.Expr.(*syntax.Assign)
	if !ok || update.ByRef || update.Op.Kind != syntax.TOrEqual || variable(update.Var) != counter || variable(update.Value) != value {
		return
	}
	appendExpr := assign(statements[appendAt])
	if appendExpr == nil || variable(appendExpr.Value) != counter {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	if materialized != "" {
		for _, role := range []string{values, queries, out, query, counter, value} {
			if materialized == role {
				return
			}
		}
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil {
				return
			}
			for _, role := range []string{values, queries, out, query, counter, value, materialized} {
				if use.Var.Name == role {
					return
				}
			}
		}
	}
	ctx.ReportNode(outer, message, fix(ctx, n, body, values, queries)...)
}

func callable(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch fn := n.(type) {
	case *syntax.Function:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Method:
		return fn.Body, fn.Params, fn.ByRef
	case *syntax.Closure:
		return fn.Body, fn.Params, fn.ByRef
	}
	return nil, nil, true
}

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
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

func freshPrefix(fn syntax.Node) string {
	names := make(map[string]bool)
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosRangeOr"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Value", "Query", "Values", "Logs", "Powers", "Table", "Position", "Half", "Width", "Level", "Limit", "Cells", "Row", "Offset", "Length", "Result"} {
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

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, values, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	names := []string{"Count", "Key", "Value", "Query", "Values", "Logs", "Powers", "Table", "Position", "Half", "Width", "Level", "Limit", "Cells", "Row", "Offset", "Length", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\count(@VALUES@);
if (@P@Count<2 || @P@Count>\intdiv(\PHP_INT_MAX,2) || \count(@QUERIES@)<@P@Count) {@FALLBACK@}
foreach (@VALUES@ as @P@Key=>@P@Value) {if (!\is_int(@P@Value) || @P@Value<0 || \ReflectionReference::fromArrayElement(@VALUES@,@P@Key)!==null) {@FALLBACK@}}
foreach (@QUERIES@ as @P@Key=>@P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query)!==2 || !\array_key_exists(0,@P@Query) || !\array_key_exists(1,@P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || @P@Query[0]<0 || @P@Query[1]<0 || \ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null || \ReflectionReference::fromArrayElement(@P@Query,0)!==null || \ReflectionReference::fromArrayElement(@P@Query,1)!==null) {@FALLBACK@}
}
@P@Values=\array_values(@VALUES@);@P@Table=array(@P@Values);@P@Powers=array(1);@P@Logs=array(0,0);
for(@P@Position=2;@P@Position<=@P@Count;@P@Position++){@P@Logs[@P@Position]=@P@Logs[\intdiv(@P@Position,2)]+1;}
@P@Half=1;@P@Level=1;@P@Cells=@P@Count;
while(@P@Half<=\intdiv(@P@Count,2)){
@P@Width=@P@Half*2;@P@Limit=@P@Count-@P@Width+1;
if(@P@Cells>\PHP_INT_MAX-@P@Limit){@FALLBACK@}
@P@Cells+=@P@Limit;@P@Row=array();
for(@P@Position=0;@P@Position<@P@Limit;@P@Position++){@P@Row[@P@Position]=@P@Table[@P@Level-1][@P@Position]|@P@Table[@P@Level-1][@P@Position+@P@Half];}
@P@Table[@P@Level]=@P@Row;@P@Powers[@P@Level]=@P@Width;@P@Level++;@P@Half=@P@Width;
}
@P@Result=array();
foreach(@QUERIES@ as @P@Query){
@P@Offset=@P@Query[0];@P@Length=@P@Query[1];
if(@P@Offset>=@P@Count || @P@Length===0){@P@Result[]=0;continue;}
if(@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}
@P@Level=@P@Logs[@P@Length];@P@Width=@P@Powers[@P@Level];
@P@Result[]=@P@Table[@P@Level][@P@Offset]|@P@Table[@P@Level][@P@Offset+@P@Length-@P@Width];
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index integer range OR (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
