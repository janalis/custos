// Package repeatedsubstringanagramqueries implements the native RepeatedSubstringAnagramQueries inspection.
package repeatedsubstringanagramqueries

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

const message = "Index substring byte counts: repeated anagram queries can become O(n + sigma q log n) time with O(n + sigma) auxiliary space."

type rule struct{}

// New constructs the substring anagram-query inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedSubstringAnagramQueries" }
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
	for index, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		want := "array"
		if index == 0 {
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
	locals := [2]string{}
	var materialized [2]syntax.Expr
	appendStatement := only(outer.Body)
	if block, ok := outer.Body.(*syntax.Block); ok && len(block.Stmts) == 3 {
		for index := 0; index < 2; index++ {
			local := assign(block.Stmts[index])
			if local == nil {
				return
			}
			name := variable(local.Var)
			if badName(name) || name == values || name == queries || name == out || name == query || (index == 1 && name == locals[0]) {
				return
			}
			locals[index] = name
			materialized[index] = local.Value
		}
		appendStatement = block.Stmts[2]
	}
	appendExpr := assign(appendStatement)
	if appendExpr == nil {
		return
	}
	dst, ok := appendExpr.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Curly || dst.Dim != nil || variable(dst.Var) != out {
		return
	}
	equal, ok := syntax.UnwrapParens(appendExpr.Value).(*syntax.Binary)
	if !ok || equal.Op.Kind != syntax.TIsIdentical {
		return
	}
	side := func(index int, expr syntax.Expr) bool {
		counts := args(ctx, expr, "count_chars", 2)
		if len(counts) != 2 {
			return false
		}
		mode, ok := counts[1].(*syntax.Literal)
		if !ok || mode.LitKind != syntax.LitInt || mode.Raw != "1" {
			return false
		}
		sliceExpr := counts[0]
		if locals[0] != "" {
			if variable(sliceExpr) != locals[index] {
				return false
			}
			sliceExpr = materialized[index]
		}
		slice := args(ctx, sliceExpr, "substr", 3)
		offset := "0"
		if index == 1 {
			offset = "1"
		}
		return len(slice) == 3 && variable(slice[0]) == values && queryIndex(slice[1], query, offset) && queryIndex(slice[2], query, "2")
	}
	if _, _, ok := astquery.Operands(equal, func(first, second syntax.Expr) bool { return side(0, first) && side(1, second) }); !ok {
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
			for _, role := range []string{values, queries, out, query, locals[0], locals[1]} {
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
		prefix := "__custosAnagramQueries"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Count", "Key", "Query", "Buckets", "Position", "Byte", "Lower", "Items", "Needle", "Left", "Right", "Middle", "StartA", "StartB", "LengthA", "LengthB", "EndA", "EndB", "Equal", "Result"} {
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
	names := []string{"Count", "Key", "Query", "Buckets", "Position", "Byte", "Lower", "Items", "Needle", "Left", "Right", "Middle", "StartA", "StartB", "LengthA", "LengthB", "EndA", "EndB", "Equal", "Result"}
	cleanup := make([]string, 0, len(names))
	for _, name := range names {
		cleanup = append(cleanup, p+name)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Count=\strlen(@VALUES@);
if(@P@Count<2 || @P@Count===\PHP_INT_MAX || \count(@QUERIES@)<@P@Count){@FALLBACK@}
foreach(@QUERIES@ as @P@Key=>@P@Query){
if(!\is_array(@P@Query)||\count(@P@Query)!==3||!\array_key_exists(0,@P@Query)||!\array_key_exists(1,@P@Query)||!\array_key_exists(2,@P@Query)||!\is_int(@P@Query[0])||!\is_int(@P@Query[1])||!\is_int(@P@Query[2])||@P@Query[0]<0||@P@Query[1]<0||@P@Query[2]<0||\ReflectionReference::fromArrayElement(@QUERIES@,@P@Key)!==null||\ReflectionReference::fromArrayElement(@P@Query,0)!==null||\ReflectionReference::fromArrayElement(@P@Query,1)!==null||\ReflectionReference::fromArrayElement(@P@Query,2)!==null){@FALLBACK@}}
@P@Buckets=array();for(@P@Position=0;@P@Position<@P@Count;@P@Position++){@P@Byte=\ord(@VALUES@[@P@Position]);@P@Buckets[@P@Byte][]=@P@Position;}
@P@Lower=static function(array @P@Items,int @P@Needle){@P@Left=0;@P@Right=\count(@P@Items);while(@P@Left<@P@Right){@P@Middle=@P@Left+\intdiv(@P@Right-@P@Left,2);if(@P@Items[@P@Middle]<@P@Needle){@P@Left=@P@Middle+1;}else{@P@Right=@P@Middle;}}return @P@Left;};
@P@Result=array();
foreach(@QUERIES@ as @P@Query){
@P@StartA=@P@Query[0];@P@StartB=@P@Query[1];@P@LengthA=@P@Query[2];@P@LengthB=@P@LengthA;
if(@P@StartA>=@P@Count){@P@LengthA=0;}elseif(@P@LengthA>@P@Count-@P@StartA){@P@LengthA=@P@Count-@P@StartA;}
if(@P@StartB>=@P@Count){@P@LengthB=0;}elseif(@P@LengthB>@P@Count-@P@StartB){@P@LengthB=@P@Count-@P@StartB;}
if(@P@LengthA!==@P@LengthB){@P@Result[]=false;continue;}
if(@P@LengthA===0){@P@Result[]=true;continue;}
@P@EndA=@P@StartA+@P@LengthA;@P@EndB=@P@StartB+@P@LengthB;@P@Equal=true;
foreach(@P@Buckets as @P@Items){if(@P@Lower(@P@Items,@P@EndA)-@P@Lower(@P@Items,@P@StartA)!==@P@Lower(@P@Items,@P@EndB)-@P@Lower(@P@Items,@P@StartB)){@P@Equal=false;break;}}
@P@Result[]=@P@Equal;
}
return @P@Result;
}`
	text := strings.NewReplacer("@VALUES@", "$"+values, "@QUERIES@", "$"+queries, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	return []diagnostic.Fix{{Title: "Index exact substring byte counts (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}
