// Package repeatedrangevaluefrequency implements the native RepeatedRangeValueFrequency inspection.
package repeatedrangevaluefrequency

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

const message = "Index range value positions: repeated slicing and counting can become expected O(n+q log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the inclusive overlap-count inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangeValueFrequency" }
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
	materialized := ""
	var materializedSlice syntax.Expr
	if len(statements) == 4 {
		store := assign(statements[0])
		if store == nil {
			return
		}
		if literal, ok := store.Value.(*syntax.Literal); ok && literal.LitKind == syntax.LitInt && literal.Raw == "0" {
			store = assign(statements[1])
			if store == nil {
				return
			}
			statements = []syntax.Stmt{statements[0], statements[2], statements[3]}
		} else {
			statements = statements[1:]
		}
		materialized = variable(store.Var)
		if badName(materialized) || materialized == values || materialized == queries || materialized == out || materialized == query {
			return
		}
		materializedSlice = store.Value
	}
	zero := assign(statements[0])
	if zero == nil {
		return
	}
	counter := variable(zero.Var)
	literal, ok := zero.Value.(*syntax.Literal)
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || counter == materialized || !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	inner, ok := statements[1].(*syntax.Foreach)
	if !ok || inner.ByRef || inner.Key != nil {
		return
	}
	sliceExpr := inner.Expr
	if materialized != "" {
		if variable(inner.Expr) != materialized {
			return
		}
		sliceExpr = materializedSlice
	}
	slice := args(ctx, sliceExpr, "array_slice", 3)
	if len(slice) != 3 || variable(slice[0]) != values || !queryIndex(slice[1], query, "0") || !queryIndex(slice[2], query, "1") {
		return
	}
	value := variable(inner.Value)
	if badName(value) || value == values || value == queries || value == out || value == query || value == counter || value == materialized {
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
		return variable(first) == value && queryIndex(second, query, "2")
	}); !ok {
		return
	}
	increment, ok := only(test.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	step, ok := increment.Expr.(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != counter {
		return
	}
	appendExpr := assign(statements[2])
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
		prefix := "__custosRangeFrequency"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Value", "Buckets", "Position", "Hash", "Query", "Offset", "Length", "End", "Lower", "Items", "Needle", "Left", "Right", "Middle", "Result"} {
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
	names := []string{"Count", "Key", "Value", "Buckets", "Position", "Hash", "Query", "Offset", "Length", "End", "Lower", "Items", "Needle", "Left", "Right", "Middle", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\count(@VALUES@);
if (@P@Count<2 || @P@Count===\PHP_INT_MAX || \count(@QUERIES@)<@P@Count) {@FALLBACK@}
foreach (@VALUES@ as @P@Key=>@P@Value) {if ((!\is_int(@P@Value)&&!\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@VALUES@,@P@Key)!==null) {@FALLBACK@}}
foreach (@QUERIES@ as @P@Key=>@P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query)!==3 || !\array_key_exists(0,@P@Query) || !\array_key_exists(1,@P@Query) || !\array_key_exists(2,@P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || @P@Query[0]<0 || @P@Query[1]<0 || (!\is_int(@P@Query[2])&&!\is_string(@P@Query[2])) || \ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null || \ReflectionReference::fromArrayElement(@P@Query,0)!==null || \ReflectionReference::fromArrayElement(@P@Query,1)!==null || \ReflectionReference::fromArrayElement(@P@Query,2)!==null) {@FALLBACK@}
}
@P@Buckets=array();@P@Position=0;
foreach (@VALUES@ as @P@Value) {@P@Hash=(\is_int(@P@Value)?'i:':'s:').@P@Value;@P@Buckets[@P@Hash][]=@P@Position;@P@Position++;}
@P@Lower=static function(array @P@Items,int @P@Needle){@P@Left=0;@P@Right=\count(@P@Items);while(@P@Left<@P@Right){@P@Middle=@P@Left+\intdiv(@P@Right-@P@Left,2);if(@P@Items[@P@Middle]<@P@Needle){@P@Left=@P@Middle+1;}else{@P@Right=@P@Middle;}}return @P@Left;};
@P@Result=array();
foreach (@QUERIES@ as @P@Query){
@P@Offset=@P@Query[0];@P@Length=@P@Query[1];
if (@P@Offset>=@P@Count || @P@Length===0){@P@Result[]=0;continue;}
if (@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}
@P@End=@P@Offset+@P@Length;@P@Hash=(\is_int(@P@Query[2])?'i:':'s:').@P@Query[2];
if (!isset(@P@Buckets[@P@Hash])){@P@Result[]=0;continue;}
@P@Result[]=@P@Lower(@P@Buckets[@P@Hash],@P@End)-@P@Lower(@P@Buckets[@P@Hash],@P@Offset);
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index strict value positions (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
