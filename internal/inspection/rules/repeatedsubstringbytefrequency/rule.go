// Package repeatedsubstringbytefrequency implements the native RepeatedSubstringByteFrequency inspection.
package repeatedsubstringbytefrequency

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

const message = "Index substring byte positions: repeated slicing and counting can become O(n+q log n) time with O(n) auxiliary space."

type rule struct{}

// New constructs the substring byte-frequency inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSubstringByteFrequency" }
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
	for i, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if i == 0 {
			want = "string"
		}
		if !ok || !strings.EqualFold(typ.Value, want) {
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
	statement := only(outer.Body)
	materialized := ""
	var sliceExpr syntax.Expr
	if block, ok := outer.Body.(*syntax.Block); ok && len(block.Stmts) == 2 {
		local := assign(block.Stmts[0])
		if local == nil {
			return
		}
		materialized = variable(local.Var)
		if badName(materialized) || materialized == values || materialized == queries || materialized == out || materialized == query {
			return
		}
		sliceExpr = local.Value
		statement = block.Stmts[1]
	}
	appendExpr := assign(statement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	count := args(ctx, appendExpr.Value, "substr_count", 2)
	if len(count) != 2 || !queryIndex(count[1], query, "2") {
		return
	}
	if materialized != "" {
		if variable(count[0]) != materialized {
			return
		}
	} else {
		sliceExpr = count[0]
	}
	slice := args(ctx, sliceExpr, "substr", 3)
	if len(slice) != 3 || variable(slice[0]) != values || !queryIndex(slice[1], query, "0") || !queryIndex(slice[2], query, "1") {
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
			for _, role := range []string{values, queries, out, query, materialized} {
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
		prefix := "__custosByteFrequency"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Buckets", "Position", "Byte", "Query", "Offset", "Length", "End", "Lower", "Items", "Needle", "Left", "Right", "Middle", "Result"} {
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
	names := []string{"Count", "Key", "Buckets", "Position", "Byte", "Query", "Offset", "Length", "End", "Lower", "Items", "Needle", "Left", "Right", "Middle", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\strlen(@VALUES@);
if (@P@Count<2 || @P@Count===\PHP_INT_MAX || \count(@QUERIES@)<@P@Count) {@FALLBACK@}
foreach (@QUERIES@ as @P@Key=>@P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query)!==3 || !\array_key_exists(0,@P@Query) || !\array_key_exists(1,@P@Query) || !\array_key_exists(2,@P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || @P@Query[0]<0 || @P@Query[1]<0 || (!\is_string(@P@Query[2])||\strlen(@P@Query[2])!==1) || \ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null || \ReflectionReference::fromArrayElement(@P@Query,0)!==null || \ReflectionReference::fromArrayElement(@P@Query,1)!==null || \ReflectionReference::fromArrayElement(@P@Query,2)!==null) {@FALLBACK@}
}
@P@Buckets=array();@P@Position=0;
for (@P@Position=0;@P@Position<@P@Count;@P@Position++) {@P@Byte=\ord(@VALUES@[@P@Position]);@P@Buckets[@P@Byte][]=@P@Position;}
@P@Lower=static function(array @P@Items,int @P@Needle){@P@Left=0;@P@Right=\count(@P@Items);while(@P@Left<@P@Right){@P@Middle=@P@Left+\intdiv(@P@Right-@P@Left,2);if(@P@Items[@P@Middle]<@P@Needle){@P@Left=@P@Middle+1;}else{@P@Right=@P@Middle;}}return @P@Left;};
@P@Result=array();
foreach (@QUERIES@ as @P@Query){
@P@Offset=@P@Query[0];@P@Length=@P@Query[1];
if (@P@Offset>=@P@Count || @P@Length===0){@P@Result[]=0;continue;}
if (@P@Length>@P@Count-@P@Offset){@P@Length=@P@Count-@P@Offset;}
@P@End=@P@Offset+@P@Length;@P@Byte=\ord(@P@Query[2]);
if (!isset(@P@Buckets[@P@Byte])){@P@Result[]=0;continue;}
@P@Result[]=@P@Lower(@P@Buckets[@P@Byte],@P@End)-@P@Lower(@P@Buckets[@P@Byte],@P@Offset);
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index byte positions (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
