// Package repeatedrangepredecessorscan implements the native RepeatedRangePredecessorScan inspection.
package repeatedrangepredecessorscan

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

const message = "Index range predecessors: repeated slice scans can become O((n + q) log(n + q)) time with O(n + q) auxiliary space."

type rule struct{}

// New constructs the repeated range-predecessor inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRangePredecessorScan" }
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
		if syntax.IsNullConst(first.Value) {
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
	if badName(counter) || counter == values || counter == queries || counter == query || counter == out || !syntax.IsNullConst(zero.Value) {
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
	test, ok := only(inner.Body).(*syntax.If)
	if !ok || test.Else != nil || len(test.ElseIfs) != 0 {
		return
	}
	condition, ok := syntax.UnwrapParens(test.Cond).(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TBooleanAnd {
		return
	}
	threshold, ok := syntax.UnwrapParens(condition.Left).(*syntax.Binary)
	if !ok || threshold.Op.Kind != syntax.TIsSmallerOrEqual || variable(threshold.Left) != value || !queryIndex(threshold.Right, query, "2") {
		return
	}
	choice, ok := syntax.UnwrapParens(condition.Right).(*syntax.Binary)
	if !ok || choice.Op.Kind != syntax.TBooleanOr {
		return
	}
	null, ok := syntax.UnwrapParens(choice.Left).(*syntax.Binary)
	if !ok || null.Op.Kind != syntax.TIsIdentical {
		return
	}
	if unset, ok := astquery.ComparedTo(null, syntax.IsNullConst); !ok || variable(unset) != counter {
		return
	}
	less, ok := syntax.UnwrapParens(choice.Right).(*syntax.Binary)
	if !ok || less.Op.Kind != syntax.TGreater || variable(less.Left) != value || variable(less.Right) != counter {
		return
	}
	save := assign(only(test.Body))
	if save == nil || variable(save.Var) != counter || variable(save.Value) != value {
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
		prefix := "__custosRangePredecessor"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Value", "Query", "Values", "Queries", "Position", "Offset", "Length", "Order", "Compare", "A", "B", "Tree", "Node", "Child", "First", "Second", "At", "Left", "Right", "Best", "Candidate", "Result"} {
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
	names := []string{"Count", "Key", "Value", "Query", "Values", "Queries", "Position", "Offset", "Length", "Order", "Compare", "A", "B", "Tree", "Node", "Child", "First", "Second", "At", "Left", "Right", "Best", "Candidate", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\count(@VALUES@);
if(@P@Count<2 || @P@Count>\intdiv(\PHP_INT_MAX,2) || \count(@QUERIES@)<@P@Count){@FALLBACK@}
foreach(@VALUES@ as @P@Key=>@P@Value){if(!\is_int(@P@Value)||\ReflectionReference::fromArrayElement(@VALUES@,@P@Key)!==null){@FALLBACK@}}
foreach(@QUERIES@ as @P@Key=>@P@Query){
if(!\is_array(@P@Query)||\count(@P@Query)!==3||!\array_key_exists(0,@P@Query)||!\array_key_exists(1,@P@Query)||!\array_key_exists(2,@P@Query)||!\is_int(@P@Query[0])||!\is_int(@P@Query[1])||!\is_int(@P@Query[2])||@P@Query[0]<0||@P@Query[1]<0||\ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null||\ReflectionReference::fromArrayElement(@P@Query,0)!==null||\ReflectionReference::fromArrayElement(@P@Query,1)!==null||\ReflectionReference::fromArrayElement(@P@Query,2)!==null){@FALLBACK@}}
@P@Values=array();@P@Position=0;
foreach(@VALUES@ as @P@Value){@P@Values[]=array(@P@Value,@P@Position);@P@Position++;}
@P@Queries=array();@P@Order=0;
foreach(@QUERIES@ as @P@Query){@P@Offset=@P@Query[0];@P@Length=@P@Query[1];if(@P@Offset>=@P@Count){@P@Length=0;}elseif(@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}@P@Queries[]=array(@P@Query[2],@P@Offset,@P@Length,@P@Order);@P@Order++;}
@P@Compare=static function(array @P@A,array @P@B){return @P@A[0]<=>@P@B[0];};
\usort(@P@Values,@P@Compare);\usort(@P@Queries,@P@Compare);
@P@Tree=\array_fill(0,@P@Count*2,null);@P@Result=\array_fill(0,@P@Order,null);@P@At=0;
foreach(@P@Queries as @P@Query){
while(@P@At<@P@Count && @P@Values[@P@At][0]<=@P@Query[0]){
@P@Node=@P@Count+@P@Values[@P@At][1];@P@Tree[@P@Node]=@P@Values[@P@At][0];@P@At++;
while(@P@Node>1){@P@Node=\intdiv(@P@Node,2);@P@Child=@P@Node*2;@P@First=@P@Tree[@P@Child];@P@Second=@P@Tree[@P@Child+1];@P@Tree[@P@Node]=@P@First===null?@P@Second:(@P@Second===null||@P@First>@P@Second?@P@First:@P@Second);}
}
if(@P@Query[2]===0){continue;}
@P@Left=@P@Count+@P@Query[1];@P@Right=@P@Left+@P@Query[2];@P@Best=null;
while(@P@Left<@P@Right){
if(@P@Left%2!==0){@P@Candidate=@P@Tree[@P@Left];if(@P@Candidate!==null&&(@P@Best===null||@P@Candidate>@P@Best)){@P@Best=@P@Candidate;}@P@Left++;}
if(@P@Right%2!==0){@P@Right--;@P@Candidate=@P@Tree[@P@Right];if(@P@Candidate!==null&&(@P@Best===null||@P@Candidate>@P@Best)){@P@Best=@P@Candidate;}}
@P@Left=\intdiv(@P@Left,2);@P@Right=\intdiv(@P@Right,2);
}
@P@Result[@P@Query[3]]=@P@Best;
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index integer range predecessors (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
