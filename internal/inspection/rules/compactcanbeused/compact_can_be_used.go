package compactcanbeused

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

// compactCanBeUsed reports array literals mapping each string key to the
// variable of the same name, which compact() writes more briefly.
type compactCanBeUsed struct{}

func (compactCanBeUsed) ID() string               { return "CompactCanBeUsed" }
func (compactCanBeUsed) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KArray} }
func (compactCanBeUsed) Check(ctx *analysis.Context, n syntax.Node) {
	arr := n.(*syntax.Array)
	if len(arr.Items) < 2 || isDestructuringTarget(arr) { // D4, D2
		return
	}
	keys := make([]string, 0, len(arr.Items))
	var names []string
	for _, it := range arr.Items { // D3
		if it == nil || it.ByRef || it.Unpack || it.Key == nil {
			return
		}
		lit, ok := it.Key.(*syntax.Literal)
		if !ok || lit.LitKind != syntax.LitString || len(lit.Raw) < 2 || (lit.Raw[0] != '\'' && lit.Raw[0] != '"') {
			return
		}
		key, _ := astquery.StringLiteralValue(lit.Raw) // escapes decoded; a quoted key is always terminated
		v, ok := it.Value.(*syntax.Variable)
		if !ok || v.NameExpr != nil || v.Name != key || syntax.Superglobal(key) { // never in the symbol table compact() reads
			return // compact() reads the local symbol table only: no superglobals
		}
		keys = append(keys, lit.Raw)
		names = append(names, key)
	}
	// An arrow function captures only the variables its body names:
	// compact('a') there sees its own parameters, nothing else (custos
	// diverges).
	if fn, ok := syntax.EnclosingVariableScopeIn(ctx.File, arr).(*syntax.ArrowFunction); ok && !arrowParamsCover(fn, names) {
		return
	}
	// A namespaced compact() would capture a bare call.
	repl := semanticquery.QualifiedBuiltin(ctx, "compact", arr.Span().Start) + "(" + strings.Join(keys, ", ") + ")"
	s := arr.Span()
	first := syntax.Span{Start: s.Start, End: s.Start + 1}
	if !arr.Short {
		first.End = s.Start + uint32(len("array"))
	}
	ctx.Report(first, "Replace with '"+repl+"'.", diagnostic.Fix{
		Title: "Use compact()",
		Edits: func() []diagnostic.TextEdit {
			text := repl
			// `return[...]`: keep the keyword apart from the call name
			// (`return\compact` would lex as one qualified name too).
			if s.Start > 0 && astquery.NameByte(ctx.Src[s.Start-1]) {
				text = " " + repl
			}
			return []diagnostic.TextEdit{{Span: s, NewText: text}}
		},
	})
}

// arrowParamsCover reports whether every name is a parameter of fn.
func arrowParamsCover(fn *syntax.ArrowFunction, names []string) bool {
	params := map[string]bool{}
	for _, p := range fn.Params {
		if p.Var != nil {
			params[p.Var.Name] = true
		}
	}
	for _, n := range names {
		if !params[n] {
			return false
		}
	}
	return true
}

// isDestructuringTarget reports whether arr (or an array/list it is nested
// in) is written to: the left side of an assignment or a foreach key/value.
// Upstream only checks the direct assignment target (see spec Divergences).
func isDestructuringTarget(arr *syntax.Array) bool {
	var cur syntax.Node = arr
	for {
		item, ok := cur.Parent().(*syntax.ArrayItem)
		if !ok || item.Value != cur {
			break
		}
		cur = item.Parent() // the enclosing array literal or list()
	}
	switch p := cur.Parent().(type) {
	case *syntax.Assign:
		return p.Var == cur
	case *syntax.Foreach:
		return p.Value == cur || p.Key == cur
	}
	return false
}
