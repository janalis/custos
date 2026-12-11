// Package repeatedarraykeymembership implements the native RepeatedArrayKeyMembership inspection.
package repeatedarraykeymembership

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Look up integer and noncoercing string keys: eligible checks become expected O(1)."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedArrayKeyMembership" }
func (rule) Semantic()                {}
func (rule) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KFunction} }

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	fn := n.(*syntax.Function)
	if fn.ByRef || fn.Body == nil || len(fn.Params) != 2 || len(fn.Body.Stmts) != 3 {
		return
	}
	for _, p := range fn.Params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil || p.Type == nil || !strings.EqualFold(text(ctx, p.Type), "array") {
			return
		}
	}
	needles, mapName := fn.Params[0].Var.Name, fn.Params[1].Var.Name
	init := assignment(fn.Body.Stmts[0])
	if init == nil {
		return
	}
	output := variable(init.Var)
	empty, ok := init.Value.(*syntax.Array)
	if output == "" || !ok || len(empty.Items) != 0 {
		return
	}
	loop, ok := fn.Body.Stmts[1].(*syntax.Foreach)
	if !ok || loop.ByRef || loop.Key != nil || variable(loop.Expr) != needles {
		return
	}
	needle := variable(loop.Value)
	if needle == "" {
		return
	}
	names := []string{needles, mapName, output, needle}
	for position, name := range names {
		if syntax.Superglobal(name) {
			return
		}
		for _, earlier := range names[:position] {
			if earlier == name {
				return
			}
		}
	}
	append := assignment(single(loop.Body))
	if append == nil {
		return
	}
	target, ok := append.Var.(*syntax.ArrayDimFetch)
	if !ok || target.Curly || target.Dim != nil || variable(target.Var) != output {
		return
	}
	membership, ok := append.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	args := nativeArgs(ctx, membership, "in_array", 3)
	if args == nil || variable(args[0]) != needle || !truth(ctx, args[2], "true") {
		return
	}
	keys := nativeArgs(ctx, args[1], "array_keys", 1)
	if keys == nil || variable(keys[0]) != mapName {
		return
	}
	ret, ok := fn.Body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != output {
		return
	}
	if astquery.HasComment(ctx.File, fn.Body.Span()) || ticks(ctx.File) {
		return
	}
	var fixes []diagnostic.Fix
	if ctx.PHP.AtLeast(phpversion.PHP80) {
		indent := astquery.LineIndent(ctx.File.Src, membership.Span().Start)
		indent += astquery.StepIndent(ctx.File, membership, indent)
		fixes = []diagnostic.Fix{optimize(membership, needle, mapName, text(ctx, membership), indent)}
	}
	ctx.ReportNode(membership, message, fixes...)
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

type ticksKey struct{}

func ticks(file *syntax.File) bool {
	return file.Memo(ticksKey{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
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

func nativeArgs(ctx *analysis.Context, e syntax.Expr, name string, count int) []syntax.Expr {
	call, _ := semanticquery.GlobalCall(ctx, e, name)
	if call == nil || call.Args == nil || len(call.Args.Args) != count {
		return nil
	}
	args := make([]syntax.Expr, count)
	for index, written := range call.Args.Args {
		arg, ok := written.(*syntax.Arg)
		if !ok || arg.Name != nil || arg.ByRef || arg.Unpack || arg.Value == nil {
			return nil
		}
		args[index] = arg.Value
	}
	return args
}

func truth(ctx *analysis.Context, e syntax.Expr, value string) bool {
	v, ok := e.(*syntax.ConstFetch)
	return ok && strings.EqualFold(text(ctx, v), value)
}

func optimize(call *syntax.FuncCall, needle, mapName, original, indent string) diagnostic.Fix {
	value := "$" + needle
	replacement := "\\is_int(" + value + ") || \\is_string(" + value + ") && \\array_key_first([" + value + " => true]) === " + value +
		"\n" + indent + "? \\array_key_exists(" + value + ", $" + mapName + ")" +
		"\n" + indent + ": " + original
	return diagnostic.Fix{Title: "Look up eligible native array keys directly", Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: call.Span(), NewText: replacement}} }}
}
