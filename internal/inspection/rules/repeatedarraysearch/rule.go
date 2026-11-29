// Package repeatedarraysearch implements the native RepeatedArraySearch inspection.
package repeatedarraysearch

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

const message = "Index first matching keys: O(n*m) strict searches become expected O(n+m) with O(m) auxiliary space; preserve original keys and false for missing values."

type rule struct{}

// New constructs the stateless inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedArraySearch" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	loop, ok := recognize(ctx, fn)
	if !ok {
		return
	}
	if ctx.PHP.Below(phpversion.PHP80) {
		ctx.ReportNode(loop, message)
		return
	}
	p := freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + p + "Index," + p + "Result," + p + "Key," + p + "Value," + p + "Hash);" + body[1:len(body)-1]
	needles, haystack := "$"+fn.Params[0].Var.Name, "$"+fn.Params[1].Var.Name
	template := `{
foreach (@NEEDLES@ as @P@Key => @P@Value) {
if ((!\is_int(@P@Value) && !\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@NEEDLES@, @P@Key) !== null) {@FALLBACK@}
}
@P@Index = array();
foreach (@HAYSTACK@ as @P@Key => @P@Value) {
if ((!\is_int(@P@Value) && !\is_string(@P@Value)) || \ReflectionReference::fromArrayElement(@HAYSTACK@, @P@Key) !== null) {@FALLBACK@}
@P@Hash = (\is_int(@P@Value) ? 'i:' : 's:') . @P@Value;
if (!isset(@P@Index[@P@Hash])) {@P@Index[@P@Hash] = @P@Key;}
}
@P@Result = array();
foreach (@NEEDLES@ as @P@Value) {
@P@Hash = (\is_int(@P@Value) ? 'i:' : 's:') . @P@Value;
@P@Result[] = isset(@P@Index[@P@Hash]) ? @P@Index[@P@Hash] : false;
}
return @P@Result;
}`
	text := strings.NewReplacer("@NEEDLES@", needles, "@HAYSTACK@", haystack, "@FALLBACK@", fallback, "@P@", p).Replace(template)
	ctx.ReportNode(loop, message, diagnostic.Fix{Title: "Index first matching keys (extra memory and eager validation)", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: text}} }})
}

func variable(n syntax.Node) string {
	if v, ok := n.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func sole(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func assignment(s syntax.Stmt) *syntax.Assign {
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

func recognize(ctx *analysis.Context, fn *syntax.Function) (*syntax.Foreach, bool) {
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 || astquery.HasComment(ctx.File, fn.Body.Span()) {
		return nil, false
	}
	for _, p := range fn.Params {
		if p.Var == nil || p.ByRef || p.Variadic || p.Default != nil {
			return nil, false
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return nil, false
		}
	}
	if hasDeclare(ctx.File) {
		return nil, false
	}

	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return nil, false
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return nil, false
	}
	output := variable(init.Var)
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != fn.Params[0].Var.Name {
		return nil, false
	}
	names := map[string]bool{}
	for _, name := range []string{output, fn.Params[0].Var.Name, fn.Params[1].Var.Name, variable(loop.Value)} {
		if name == "" || names[name] || syntax.Superglobal(name) {
			return nil, false
		}
		names[name] = true
	}
	append := assignment(sole(loop.Body))
	if append == nil {
		return nil, false
	}
	dst, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || dst.Dim != nil || variable(dst.Var) != output {
		return nil, false
	}
	call, _ := semanticquery.GlobalCall(ctx, append.Value, "array_search")
	if call == nil || call.Args == nil || len(call.Args.Args) != 3 {
		return nil, false
	}
	args := make([]*syntax.Arg, 3)
	for i, n := range call.Args.Args {
		arg, ok := n.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
			return nil, false
		}
		args[i] = arg
	}
	strict, ok := args[2].Value.(*syntax.ConstFetch)
	if !ok || !strings.EqualFold(string(ctx.File.Src[strict.Span().Start:strict.Span().End]), "true") || variable(args[0].Value) != variable(loop.Value) || variable(args[1].Value) != fn.Params[1].Var.Name {
		return nil, false
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return nil, false
	}
	return loop, true
}

// Each candidate consumes a distinct occupied local name, so lookup work is
// bounded by the number of variables inventoried in this callable.
func freshPrefix(fn *syntax.Function) string {
	names := map[string]bool{}
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for candidate := 0; ; candidate++ {
		prefix := "__custosArraySearch"
		if candidate > 0 {
			prefix += strconv.Itoa(candidate)
		}
		taken := false
		for _, suffix := range []string{"Index", "Result", "Key", "Value", "Hash"} {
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

type declareKey struct{}

func hasDeclare(file *syntax.File) bool {
	return file.Memo(declareKey{}, func() any {
		for _, token := range file.Tokens {
			if token.Kind == syntax.TDeclare {
				return true
			}
		}
		return false
	}).(bool)
}
