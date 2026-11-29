// Package repeatedbytecount implements the native RepeatedByteCount inspection.
package repeatedbytecount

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

const message = "Count byte frequencies once: O(n*m) repeated counting can become O(n+m) time for single-byte needles."

type rule struct{}

// New constructs the stateless rule.
func New() analysis.Rule              { return rule{} }
func (rule) ID() string               { return "RepeatedByteCount" }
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
	call, ok := append.Value.(*syntax.FuncCall)
	if !ok {
		return
	}
	global, _ := semanticquery.GlobalCall(ctx, call, "substr_count")
	if global == nil || call.Args == nil || len(call.Args.Args) != 2 {
		return
	}
	first, ok := call.Args.Args[0].(*syntax.Arg)
	if !ok || first.Name != nil || first.ByRef || first.Unpack || variable(first.Value) != haystack {
		return
	}
	second, ok := call.Args.Args[1].(*syntax.Arg)
	if !ok || second.Name != nil || second.ByRef || second.Unpack || variable(second.Value) != item {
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

func optimize(ctx *analysis.Context, fn *syntax.Function, haystack, input string) diagnostic.Fix {
	const base = "__custosByteCount"
	suffixes := []string{"Key", "Value", "Counts", "Length", "Index", "Byte", "Result"}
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
	p := "$" + prefix
	body := text(ctx, fn.Body)
	cleanup := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		cleanup = append(cleanup, p+suffix)
	}
	fallback := "unset(" + strings.Join(cleanup, ",") + ");" + body[1:len(body)-1]
	template := `{
foreach (@NEEDLES@ as @PREFIX@Key => @PREFIX@Value) {
if (!\is_string(@PREFIX@Value) || \strlen(@PREFIX@Value) !== 1 || \ReflectionReference::fromArrayElement(@NEEDLES@, @PREFIX@Key) !== null) {@FALLBACK@}
}
unset(@PREFIX@Key, @PREFIX@Value);
if (@NEEDLES@ === array()) {return array();}
@PREFIX@Counts = array();
@PREFIX@Length = \strlen(@TEXT@);
for (@PREFIX@Index = 0; @PREFIX@Index < @PREFIX@Length; ++@PREFIX@Index) {
@PREFIX@Byte = \ord(@TEXT@[@PREFIX@Index]);
if (isset(@PREFIX@Counts[@PREFIX@Byte])) {++@PREFIX@Counts[@PREFIX@Byte];} else {@PREFIX@Counts[@PREFIX@Byte] = 1;}
}
@PREFIX@Result = array();
foreach (@NEEDLES@ as @PREFIX@Value) {
@PREFIX@Byte = \ord(@PREFIX@Value);
@PREFIX@Result[] = isset(@PREFIX@Counts[@PREFIX@Byte]) ? @PREFIX@Counts[@PREFIX@Byte] : 0;
}
return @PREFIX@Result;
}`
	replacement := strings.NewReplacer("@NEEDLES@", "$"+input, "@TEXT@", "$"+haystack, "@PREFIX@", p, "@FALLBACK@", fallback).Replace(template)
	return diagnostic.Fix{Title: "Count byte frequencies once (eager validation and extra storage)", Risky: true, Edits: func() []diagnostic.TextEdit {
		return []diagnostic.TextEdit{{Span: fn.Body.Span(), NewText: replacement}}
	}}
}
