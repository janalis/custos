package onetimeusevariables

import (
	"strings"
	"unicode/utf8"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/php/phpdoc"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

// oneTimeUseVariables reports a variable assigned and consumed once in the
// very next return / throw / destructuring statement.
type oneTimeUseVariables struct{}

func (oneTimeUseVariables) ID() string { return "OneTimeUseVariables" }
func (oneTimeUseVariables) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KReturn, syntax.KExprStmt}
}

func (oneTimeUseVariables) Check(ctx *analysis.Context, n syntax.Node) {
	consumer := n.(syntax.Stmt)
	var arg syntax.Expr
	switch s := n.(type) {
	case *syntax.Return: // D1
		if !ctx.Bool("ANALYZE_RETURN_STATEMENTS") || s.Expr == nil || otuReturnsByRef(s) {
			return
		}
		arg = s.Expr
	case *syntax.ExprStmt:
		switch e := s.Expr.(type) {
		case *syntax.Throw: // D2
			if !ctx.Bool("ANALYZE_THROW_STATEMENTS") {
				return
			}
			arg = e.Expr
		case *syntax.Assign: // D3
			if !ctx.Bool("ANALYZE_ARRAY_DESTRUCTURING") || e.Op.Kind != syntax.TEqual {
				return
			}
			var items []*syntax.ArrayItem
			switch t := e.Var.(type) {
			case *syntax.List:
				items = t.Items
			case *syntax.Array:
				if !t.Short {
					return
				}
				items = t.Items
			default:
				return
			}
			// custos: a pattern binding by reference needs a variable to
			// destructure, a value there is a compile error
			if otuBindsByRef(items) {
				return
			}
			arg = e.Value
		}
	}
	if arg == nil {
		return
	}
	subject, member := otuSubject(syntax.UnwrapParens(arg)) // D4
	if subject == nil {
		return
	}
	name := subject.Name

	prev, ok := astquery.PrevStmtNoDoc(ctx.File, consumer) // D5
	if !ok {
		return
	}
	ps, ok := prev.(*syntax.ExprStmt)
	if !ok {
		return
	}
	as, ok := ps.Expr.(*syntax.Assign)
	// custos: `= &` is left alone, taking the reference creates a missing
	// element or property that reading the value would only warn about
	if !ok || as.Op.Kind != syntax.TEqual || as.Value == nil || as.ByRef {
		return
	}
	lhs, ok := as.Var.(*syntax.Variable)
	if !ok || lhs.NameExpr != nil || lhs.Name != name {
		return
	}
	val := syntax.UnwrapParens(as.Value)

	if s := syntax.EnclosingVariableScopeIn(ctx.File, consumer); s != nil { // D6
		for _, p := range syntax.FuncLikeParams(s) {
			if p.ByRef && p.Var != nil && p.Var.Name == name {
				return
			}
		}
		if c, ok := s.(*syntax.Closure); ok {
			for _, u := range c.Uses {
				if u.ByRef && u.Var != nil && u.Var.Name == name {
					return
				}
			}
		}
	}

	if !ctx.Bool("ALLOW_LONG_STATEMENTS") && utf8.RuneCountInString(ctx.Text(as)) > 80 { // D7
		return
	}

	// D8: nil scope = file-level code, counted like a function body.
	reads, writes := 0, 0
	scope := syntax.EnclosingVariableScopeIn(ctx.File, as)
	for _, a := range otuAccesses(ctx, scope)[name] {
		if !otuReachable(ctx.File, a.Var, scope) {
			continue
		}
		if a.Write {
			writes++
			if w, ok := a.By.(*syntax.Assign); ok && w.Op.Kind == syntax.TEqual && otuVarAnnotated(ctx, w, name) {
				return
			}
		} else {
			reads++
		}
		if reads > 1 || writes > 1 {
			return
		}
	}

	// custos: compact(), $$name, get_defined_vars(), include and eval read
	// the variable without naming it
	if otuReadDynamically(ctx, scope, as, name) {
		return
	}

	if _, isNew := val.(*syntax.New); isNew && ctx.PHP.Below(phpversion.PHP54) { // D9
		return
	}

	ctx.ReportNode(lhs, "Variable $"+name+" is used only once; inline its value.", diagnostic.Fix{
		Title: "Inline the variable",
		Edits: func() []diagnostic.TextEdit {
			del := astquery.WithTrailingWhitespace(ctx.File, ps.Span())                                                                    // F2, F4
			if doc, ok := otuDocCommentBefore(ctx.File, ps.Span().Start); ok && !otuForeignDoc(string(ctx.Src[doc.Start:doc.End]), name) { // F1
				// custos: with the whitespace up to the statement, so no
				// indentation-only line is left behind
				del.Start = doc.Start
			}
			edits := []diagnostic.TextEdit{{Span: del}}
			text := ctx.Text(val)
			if member && otuNeedsParens(val) {
				text = "(" + text + ")"
			}
			return append(edits, diagnostic.TextEdit{Span: subject.Span(), NewText: text}) // F3
		},
	})
}

// otuForeignDoc reports whether doc comment text types, with @var, a
// variable other than name: it is about that one and stays (F1).
func otuForeignDoc(text, name string) bool {
	for _, t := range phpdoc.Parse(text).All("var") {
		typ, rest := phpdoc.SplitType(t.Text)
		v := phpdoc.VarName(rest)
		if strings.HasPrefix(typ, "$") {
			v = phpdoc.VarName(typ)
		}
		if v != "" && v != name {
			return true
		}
	}
	return false
}

// otuBindsByRef reports whether a destructuring pattern, nested patterns
// included, binds an element by reference.
func otuBindsByRef(items []*syntax.ArrayItem) bool {
	for _, it := range items {
		if it == nil {
			continue
		}
		if it.ByRef {
			return true
		}
		switch v := it.Value.(type) {
		case *syntax.List:
			if otuBindsByRef(v.Items) {
				return true
			}
		case *syntax.Array:
			if otuBindsByRef(v.Items) {
				return true
			}
		}
	}
	return false
}

// otuReadDynamically reports whether scope (nil = file level) holds a
// construct that may read $name without naming it and that can run once as
// has bound the variable: it follows the assignment, or shares a loop with
// it. Nested functions and closures are separate scopes.
func otuReadDynamically(ctx *analysis.Context, scope syntax.Node, as *syntax.Assign, name string) bool {
	from := as.Span().End
	for p := as.Parent(); p != nil && p != scope; p = p.Parent() {
		switch p.(type) {
		case *syntax.While, *syntax.DoWhile, *syntax.For, *syntax.Foreach:
			from = p.Span().Start
		}
	}
	for _, r := range otuDynamicReaders(ctx, scope) {
		if r.Span().Start < from {
			continue
		}
		if call, ok := r.(*syntax.FuncCall); !ok || otuReadsByName(call, name) {
			return true
		}
	}
	return false
}

// otuScopeKey keys the per-scope answers (nil scope: file level) the rule
// shares between the statements of a file.
type otuScopeKey struct {
	scope syntax.Node
	what  string
}

// otuAccesses returns the accesses to each variable of scope, collected by
// one walk per file and scope instead of one per candidate.
func otuAccesses(ctx *analysis.Context, scope syntax.Node) map[string][]flowquery.VarAccess {
	return ctx.Shared(otuScopeKey{scope, "accesses"}, func() any {
		return flowquery.VarAccessesByName(ctx.File, scope)
	}).(map[string][]flowquery.VarAccess)
}

// otuDynamicReaders lists, in source order, the constructs of scope that
// may read a variable without naming it: variable variables, eval, include
// and calls (otuReadsByName tells which calls read which name). Nested
// functions and closures are separate scopes.
func otuDynamicReaders(ctx *analysis.Context, scope syntax.Node) []syntax.Node {
	return ctx.Shared(otuScopeKey{scope, "dynamic"}, func() any {
		var out []syntax.Node
		visit := func(n syntax.Node) bool {
			if syntax.IsFuncLike(n) {
				return false
			}
			switch x := n.(type) {
			case *syntax.Variable:
				if x.NameExpr != nil {
					out = append(out, n)
				}
			case *syntax.Eval, *syntax.Include, *syntax.FuncCall:
				out = append(out, n)
			}
			return true
		}
		if scope == nil {
			syntax.InspectFile(ctx.File, visit)
		} else {
			syntax.Inspect(syntax.FuncLikeBody(scope), visit)
		}
		return out
	}).([]syntax.Node)
}

// otuReadsByName reports whether call is get_defined_vars(), or a compact()
// that names $name or takes names that are not plain string literals.
func otuReadsByName(call *syntax.FuncCall, name string) bool {
	switch strings.ToLower(astquery.CallLastName(call)) {
	case "get_defined_vars":
		return true
	case "compact":
		args, ok := astquery.CallArgValues(call)
		if !ok {
			return true
		}
		for _, a := range args {
			if s, lit := astquery.QuotedStringValue(a); !lit || s == name {
				return true
			}
		}
	}
	return false
}

// otuReachable reports whether n can be reached from the entry of scope
// (nil = file level, where the top-level statement list is checked too).
func otuReachable(f *syntax.File, n, scope syntax.Node) bool {
	return flowquery.Reachable(f, n, scope)
}

// otuReturnsByRef reports whether the nearest enclosing function, method or
// closure returns by reference: returning a value there instead of the
// variable raises a notice (custos: closures count too).
func otuReturnsByRef(n syntax.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch f := p.(type) {
		case *syntax.Function:
			return f.ByRef
		case *syntax.Method:
			return f.ByRef
		case *syntax.Closure:
			return f.ByRef
		}
	}
	return false
}

// otuSubject returns the consumed variable: the argument itself, or the
// object of a single-level `->` access; member is true in the latter case.
func otuSubject(e syntax.Expr) (*syntax.Variable, bool) {
	plain := func(x syntax.Expr) *syntax.Variable {
		if v, ok := x.(*syntax.Variable); ok && v.NameExpr == nil && v.Name != "" {
			return v
		}
		return nil
	}
	switch x := e.(type) {
	case *syntax.Variable:
		return plain(x), false
	case *syntax.PropertyFetch:
		if v := plain(x.Var); v != nil {
			return v, true
		}
	case *syntax.MethodCall:
		if v := plain(x.Var); v != nil {
			return v, true
		}
	}
	return nil, false
}

// otuVarAnnotated reports whether the statement of assignment as is
// immediately preceded by a comment with exactly one @var tag naming $name
// (or naming no variable).
func otuVarAnnotated(ctx *analysis.Context, as *syntax.Assign, name string) bool {
	stmt, ok := as.Parent().(*syntax.ExprStmt)
	if !ok {
		return false
	}
	// a statement is always preceded by at least the open tag
	i := astquery.TokenIndex(ctx.File, stmt.Span().Start) - 1
	for ctx.File.Tokens[i].Kind == syntax.TWhitespace {
		i--
	}
	t := ctx.File.Tokens[i]
	text := ctx.SpanText(syntax.Span{Start: t.Start, End: t.End})
	if t.Kind != syntax.TDocComment && !(t.Kind == syntax.TComment && strings.HasPrefix(text, "/*")) {
		return false
	}
	tags := phpdoc.Parse(text).All("var")
	if len(tags) != 1 {
		return false
	}
	typ, rest := phpdoc.SplitType(tags[0].Text)
	v := phpdoc.VarName(rest)
	if strings.HasPrefix(typ, "$") {
		v = phpdoc.VarName(typ)
	}
	// custos: a nameless `/** @var T */` right before the assignment
	// annotates its target too (the usual PHPStan form)
	return v == name || v == "" && typ != "" && !strings.HasPrefix(typ, "$")
}

// otuNeedsParens reports whether val must be parenthesised to become the
// object of a `->` access.
func otuNeedsParens(val syntax.Expr) bool {
	switch v := val.(type) {
	case *syntax.New, *syntax.Clone, *syntax.Unary, *syntax.Closure, *syntax.IncDec, *syntax.Match:
		return true
	case *syntax.Literal: // `5->a` and a heredoc followed by `->` do not parse
		return v.LitKind != syntax.LitString || strings.HasPrefix(v.Raw, "<<<")
	case *syntax.InterpolatedString:
		return v.Heredoc
	}
	return astquery.NeedsParensAsUnaryOperand(val)
}

// otuDocCommentBefore returns the doc comment that precedes offset off,
// separated from it by whitespace only.
func otuDocCommentBefore(f *syntax.File, off uint32) (syntax.Token, bool) {
	for i := astquery.TokenIndex(f, off) - 1; i >= 0; i-- {
		t := f.Tokens[i]
		switch t.Kind {
		case syntax.TWhitespace:
			continue
		case syntax.TDocComment:
			return t, true
		}
		break
	}
	return syntax.Token{}, false
}
