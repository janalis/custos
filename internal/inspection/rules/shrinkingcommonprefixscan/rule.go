// Package shrinkingcommonprefixscan implements the native ShrinkingCommonPrefixScan inspection.
package shrinkingcommonprefixscan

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

const message = "Compare prefix bytes directly: repeated searching and trimming can become O(T+n) time with O(P) temporary space."

type rule struct{}

// New constructs the shrinking common-prefix inspection.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "ShrinkingCommonPrefixScan" }
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }
func (rule) Semantic()                {}
func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}
func badName(name string) bool { return name == "" || name == "this" || syntax.Superglobal(name) }
func integer(e syntax.Expr, raw string) bool {
	lit, ok := e.(*syntax.Literal)
	return ok && lit.LitKind == syntax.LitInt && lit.Raw == raw
}

func minusOne(e syntax.Expr) bool {
	unary, ok := e.(*syntax.Unary)
	return ok && unary.Op.Kind == syntax.TMinus && integer(unary.Expr, "1")
}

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

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || len(fn.Params) != 1 || fn.Body == nil || len(fn.Body.Stmts) != 3 {
		return
	}
	p := fn.Params[0]
	if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || badName(p.Var.Name) {
		return
	}
	typ, ok := p.Type.(*syntax.Name)
	if !ok || !strings.EqualFold(typ.Value, "array") {
		return
	}
	input := p.Var.Name
	init := assign(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	prefix := variable(init.Var)
	if badName(prefix) || prefix == input {
		return
	}
	first, ok := init.Value.(*syntax.ArrayDimFetch)
	if !ok || first.Curly || variable(first.Var) != input || !integer(first.Dim, "0") {
		return
	}
	outer, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != input {
		return
	}
	current := variable(outer.Value)
	if badName(current) || current == input || current == prefix {
		return
	}
	loop, ok := only(outer.Body).(*syntax.While)
	if !ok {
		return
	}
	condition, ok := loop.Cond.(*syntax.Binary)
	if !ok || condition.Op.Kind != syntax.TIsNotIdentical {
		return
	}
	position, ok := astquery.ComparedTo(condition, func(e syntax.Expr) bool { return integer(e, "0") })
	if !ok {
		return
	}
	search := args(ctx, position, "strpos", 2)
	if len(search) != 2 || variable(search[0]) != current || variable(search[1]) != prefix {
		return
	}
	trim := assign(only(loop.Body))
	if trim == nil || variable(trim.Var) != prefix {
		return
	}
	slice := args(ctx, trim.Value, "substr", 3)
	if len(slice) != 3 || variable(slice[0]) != prefix || !integer(slice[1], "0") || !minusOne(slice[2]) {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != prefix {
		return
	}
	ctx.ReportNode(outer, message, fix(ctx, fn, input)...)
}

func fix(ctx *analysis.Context, fn *syntax.Function, input string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, fn.Body.Span()) || fileHasTicks(ctx.File) {
		return nil
	}
	prefix := "$" + freshPrefix(fn)
	body := string(ctx.File.Src[fn.Body.Span().Start:fn.Body.Span().End])
	fallback := "unset(" + prefix + "Position," + prefix + "Key," + prefix + "Value," + prefix + "Prefix," + prefix + "Length," + prefix + "Limit," + prefix + "Index);" + body[1:len(body)-1]
	replacement := fmt.Sprintf(`{
if ($%[1]s === array()) {%[3]s}
%[2]sPosition = 0;
foreach ($%[1]s as %[2]sKey => %[2]sValue) {
if (%[2]sKey !== %[2]sPosition || !\is_string(%[2]sValue) || \ReflectionReference::fromArrayElement($%[1]s, %[2]sKey) !== null) {%[3]s}
%[2]sPosition++;
}
%[2]sPrefix = $%[1]s[0];
%[2]sLength = \strlen(%[2]sPrefix);
foreach ($%[1]s as %[2]sValue) {
%[2]sLimit = \strlen(%[2]sValue);
if (%[2]sLimit > %[2]sLength) {%[2]sLimit = %[2]sLength;}
%[2]sIndex = 0;
while (%[2]sIndex < %[2]sLimit && %[2]sPrefix[%[2]sIndex] === %[2]sValue[%[2]sIndex]) {%[2]sIndex++;}
if (%[2]sIndex < %[2]sLength) {%[2]sPrefix = \substr(%[2]sPrefix, 0, %[2]sIndex);%[2]sLength = %[2]sIndex;}
if (%[2]sLength === 0) {return %[2]sPrefix;}
}
return %[2]sPrefix;
}`, input, prefix, fallback)
	return []diagnostic.Fix{{Title: "Compare common-prefix bytes directly", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}}
}

type ticksMemo struct{}

func fileHasTicks(file *syntax.File) bool {
	return file.Memo(ticksMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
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
		prefix := "__custosCommonPrefix"
		if candidate > 0 {
			prefix += fmt.Sprint(candidate)
		}
		collision := false
		for _, suffix := range []string{"Position", "Key", "Value", "Prefix", "Length", "Limit", "Index"} {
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
