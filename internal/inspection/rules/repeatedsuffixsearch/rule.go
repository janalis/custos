// Package repeatedsuffixsearch implements the native RepeatedSuffixSearch inspection.
package repeatedsuffixsearch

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

const message = "Test suffixes directly: replace repeated whole-string searches with suffix comparisons; preserve empty needles and binary strings."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedSuffixSearch" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil {
			return
		}
	}
	if !strings.EqualFold(text(ctx, fn.Params[0].Type), "string") || !strings.EqualFold(text(ctx, fn.Params[1].Type), "array") {
		return
	}
	haystack := fn.Params[0].Var.Name
	input := fn.Params[1].Var.Name
	if haystack == input || syntax.Superglobal(haystack) {
		return
	}
	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || output == input || output == haystack || syntax.Superglobal(output) || syntax.Superglobal(input) || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != input {
		return
	}
	item := variable(loop.Value)
	if item == "" || item == input || item == haystack || item == output || syntax.Superglobal(item) {
		return
	}
	append := assignment(single(loop.Body))
	if append == nil {
		return
	}
	target, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || target.Dim != nil || variable(target.Var) != output {
		return
	}
	comparison, ok := append.Value.(*syntax.Binary)
	if !ok || comparison.Op.Kind != syntax.TIsIdentical {
		return
	}
	if _, _, ok := astquery.Operands(comparison, func(first, second syntax.Expr) bool {
		search := nativeArgs(ctx, first, "strrpos", 2)
		if len(search) != 2 || variable(search[0]) != haystack || variable(search[1]) != item {
			return false
		}
		difference, ok := second.(*syntax.Binary)
		if !ok || difference.Op.Kind != syntax.TMinus {
			return false
		}
		textLength := nativeArgs(ctx, difference.Left, "strlen", 1)
		needleLength := nativeArgs(ctx, difference.Right, "strlen", 1)
		return len(textLength) == 1 && variable(textLength[0]) == haystack && len(needleLength) == 1 && variable(needleLength[0]) == item
	}); !ok {
		return
	}

	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || hasObservableSource(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		fixes = []diagnostic.Fix{optimize(ctx, fn, haystack, input)}
	}
	ctx.ReportNode(loop, message, fixes...)
}

func text(ctx *analysis.Context, n syntax.Node) string {
	return string(ctx.File.Src[n.Span().Start:n.Span().End])
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func single(s syntax.Stmt) syntax.Stmt {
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
					if item != nil && item.Key != nil && strings.EqualFold(string(file.Src[item.Key.Span().Start:item.Key.Span().End]), "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

func optimize(ctx *analysis.Context, fn *syntax.Function, haystack, input string) diagnostic.Fix {
	const base = "__custos"
	suffixes := []string{"Key", "Value", "Result"}
	used := map[string]bool{}
	syntax.Inspect(fn, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			used[v.Name] = true
		}
		return true
	})
	prefix := base
	for candidate := 1; ; candidate++ {
		free := true
		for _, suffix := range suffixes {
			if used[prefix+suffix] {
				free = false
				break
			}
		}
		if free {
			break
		}
		prefix = fmt.Sprintf("%s%d", base, candidate)
	}
	key, value, result := "$"+prefix+"Key", "$"+prefix+"Value", "$"+prefix+"Result"
	stmts := fn.Body.Stmts
	span := syntax.Span{Start: stmts[0].Span().Start, End: stmts[len(stmts)-1].Span().End}
	ind := astquery.LineIndent(ctx.File.Src, span.Start)
	unit := astquery.StepIndent(ctx.File, stmts[0], ind)
	in, deep := ind+unit, ind+unit+unit
	needles := "$" + input
	replacement := result + " = [];\n" +
		ind + "foreach (" + needles + " as " + key + " => " + value + ") {\n" +
		in + "if (!\\is_string(" + value + ") || \\ReflectionReference::fromArrayElement(" + needles + ", " + key + ") !== null) {\n" +
		deep + "unset(" + value + ");\n" +
		deep + astquery.Reindent(ctx.File, span, deep) + "\n" +
		in + "}\n" +
		in + result + "[] = \\str_ends_with($" + haystack + ", " + value + ");\n" +
		ind + "}\n\n" +
		ind + "return " + result + ";"
	return diagnostic.Fix{Title: "Compare suffixes directly (extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: span, NewText: replacement}}
	}}
}

func nativeArgs(ctx *analysis.Context, n syntax.Node, name string, count int) []syntax.Expr {
	call, _ := semanticquery.GlobalCall(ctx, n, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != count {
		return nil
	}
	out := make([]syntax.Expr, count)
	for i, n := range call.Args.Args {
		arg, ok := n.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.Unpack || arg.ByRef {
			return nil
		}
		out[i] = arg.Value
	}
	return out
}
