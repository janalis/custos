package unnecessarycasting

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/flowquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/types"
)

// unnecessaryCasting reports casts whose operand already has the target type
// and string casts used as concatenation operands.
type unnecessaryCasting struct{}

func (unnecessaryCasting) ID() string               { return "UnnecessaryCasting" }
func (unnecessaryCasting) Semantic()                {}
func (unnecessaryCasting) Kinds() []syntax.NodeKind { return []syntax.NodeKind{syntax.KUnary} }

const (
	unnecessaryCastingTypeMsg   = "Operand already has the target type; remove the cast."
	unnecessaryCastingConcatMsg = "Concatenation converts to string anyway; remove the cast."
)

var castTargets = map[syntax.TokenKind]string{
	syntax.TIntCast: "int", syntax.TDoubleCast: "float", syntax.TBoolCast: "bool",
	syntax.TStringCast: "string", syntax.TArrayCast: "array",
}

func (r unnecessaryCasting) Check(ctx *analysis.Context, n syntax.Node) {
	u := n.(*syntax.Unary)
	target, ok := castTargets[u.Op.Kind]
	if !ok || u.Expr == nil || u.Op.Span.Len() == 0 || u.Expr.Span().Len() == 0 {
		return
	}
	a := syntax.UnwrapParens(u.Expr)
	if target == "string" && castInConcat(u) && castPlainOperand(ctx, a) { // D1 / D2
		r.report(ctx, u, unnecessaryCastingConcatMsg)
		return
	}
	tr := infer.NewTRules(ctx.Types())
	tr.DivisionIntOrFloat = true // `int / int` may be a float
	tr.SoundArithmetic = true    // `"4" * 100` is an int, `$unknown * 2` unknown
	ts := castStrictTypes(ctx, tr, a)
	if len(ts) != 1 || ts[0] != target || target == "int" && castMayOverflow(a) { // D3 / E1, E9
		return
	}
	// custos: the type must hold without user PHPDoc (`@param array<int,
	// int> $ids` does not make `(int) $id` redundant: nothing enforces it).
	nt := infer.NewTRules(ctx.Types().Native())
	nt.DivisionIntOrFloat, nt.SoundArithmetic = true, true
	if nts := castStrictTypes(ctx, nt, a); len(nts) != 1 || nts[0] != target {
		return
	}
	if v, ok := a.(*syntax.Variable); ok && v.NameExpr == nil { // D3a
		for _, p := range syntax.FuncLikeParams(syntax.EnclosingVariableScopeIn(ctx.File, a)) {
			if p.Var != nil && p.Var.Name == v.Name && p.Type == nil {
				return
			}
		}
	}
	vals, known := semanticquery.LocalValuesKnown(ctx.Types(), a)
	if !known { // D3b: unknown discovery result (unstable variable)
		return
	}
	if len(vals) == 1 { // D3b
		parent, _ := astquery.ParentSkipParens(vals[0])
		if b, ok := parent.(*syntax.Binary); ok && b.Op.Kind == syntax.TCoalesce {
			return
		}
	}
	if castAliased(ctx, a) { // D3c
		return
	}
	r.report(ctx, u, unnecessaryCastingTypeMsg)
}

// castMayOverflow reports an integer operation whose result may overflow to
// a float: `+`, `-`, `*`, `**` or a negation. `(int) ($a * 1000003)` wraps
// it back, so the cast is not redundant (E9).
func castMayOverflow(a syntax.Expr) bool {
	switch x := a.(type) {
	case *syntax.Binary:
		switch x.Op.Kind {
		case syntax.TPlus, syntax.TMinus, syntax.TMul, syntax.TPow:
			return true
		}
	case *syntax.Unary:
		return x.Op.Kind == syntax.TMinus
	}
	return false
}

// castInConcat reports whether the cast is an operand of `.` or `.=`.
func castInConcat(u *syntax.Unary) bool {
	switch p := u.Parent().(type) {
	case *syntax.Binary:
		return p.Op.Kind == syntax.TDot
	case *syntax.Assign:
		return p.Op.Kind == syntax.TConcatEqual
	}
	return false
}

// castPlainOperand implements D0: a's type is fully known and made only of
// string, int and float, so concatenation converts it without surprise.
func castPlainOperand(ctx *analysis.Context, a syntax.Expr) bool {
	switch x := a.(type) {
	case *syntax.PropertyFetch:
		if x.NullSafe {
			return false
		}
	case *syntax.MethodCall:
		if x.NullSafe {
			return false
		}
	}
	t := ctx.TypeOf(a)
	if t.IsUnknown() {
		return false
	}
	for _, at := range t.Atoms() {
		switch at {
		case "string", "int", "float":
		default:
			return false
		}
	}
	return true
}

func (unnecessaryCasting) report(ctx *analysis.Context, u *syntax.Unary, msg string) {
	del := syntax.Span{Start: u.Span().Start, End: u.Expr.Span().Start}
	// F1: the cast may be the only separator between two tokens
	// (`return(int)$n`, `-(int)-$n`, `.(string)2`); keep one space then.
	sep := " "
	if del.Start == 0 || strings.IndexByte(" \t\r\n([,={!;:?>&|*/%^~@", ctx.File.Src[del.Start-1]) >= 0 {
		sep = ""
	}
	// F3: `$v = (string) $v;` would become a self-assignment; drop the
	// statement instead (its whole line when it stands alone).
	if p, _ := astquery.ParentSkipParens(u); p != nil {
		if a, ok := p.(*syntax.Assign); ok && a.Op.Kind == syntax.TEqual && !a.ByRef &&
			astquery.Equivalent(ctx.File, a.Var, syntax.UnwrapParens(u.Expr)) {
			st, ok := a.Parent().(*syntax.ExprStmt)
			if !ok || astquery.HasComment(ctx.File, st.Span()) || castTrailingComment(ctx.File, st.Span().End) {
				ctx.Report(u.Op.Span, msg) // a self-assignment is no fix
				return
			}
			del, sep = castStatementLine(ctx.File.Src, st.Span()), ""
		}
	}
	ctx.Report(u.Op.Span, msg, diagnostic.Fix{
		Title: "Remove the cast",
		Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: del, NewText: sep}} },
	})
}

// castTrailingComment reports whether a comment follows off on its line.
func castTrailingComment(f *syntax.File, off uint32) bool {
	// The token list ends with EOF, which is neither whitespace nor a comment.
	for i := astquery.TokenIndex(f, off); ; i++ {
		t := f.Tokens[i]
		switch {
		case t.Kind == syntax.TComment || t.Kind == syntax.TDocComment:
			return true
		case t.Kind != syntax.TWhitespace || strings.Contains(string(f.Src[t.Start:t.End]), "\n"):
			return false
		}
	}
}

// castStatementLine widens a statement's span to its whole line, line
// break included, when nothing else shares that line.
func castStatementLine(src []byte, span syntax.Span) syntax.Span {
	start := span.Start - uint32(len(astquery.IndentBefore(src, span.Start)))
	end := int(span.End)
	for end < len(src) && (src[end] == ' ' || src[end] == '\t' || src[end] == '\r') {
		end++
	}
	if start > 0 && src[start-1] == '\n' && end < len(src) && src[end] == '\n' {
		return syntax.Span{Start: start, End: uint32(end) + 1}
	}
	return span
}

// castStrictTypes computes the normalised strict type of a (T1–T4).
func castStrictTypes(ctx *analysis.Context, tr *infer.TRules, a syntax.Expr) []string {
	env := tr.Env
	var t types.Type
	nullsafe := false
	switch x := a.(type) {
	case *syntax.PropertyFetch: // T1
		nullsafe = x.NullSafe
		t = castPrivatePropertyType(ctx, env, x)
	case *syntax.FuncCall: // T2
		if f := env.ResolveFunction(x); f != nil && f.Return != "" {
			t = tr.TypeOf(x)
		}
	case *syntax.MethodCall:
		nullsafe = x.NullSafe
		if m := castMethod(env, x.Var, x.Name, false); m != nil && m.Return != "" {
			t = tr.TypeOf(x)
		}
	case *syntax.StaticCall:
		if m := castStaticMethod(ctx, env, x.Class, x.Name); m != nil && m.Return != "" {
			t = tr.TypeOf(x)
		}
	default: // T3
		t = tr.TypeOf(a)
	}
	if t.IsUnknown() {
		return nil
	}
	if nullsafe && !t.Has("null") {
		t = infer.KnownUnion(t, types.Null)
	}
	seen := map[string]bool{}
	var out []string
	for _, at := range t.Atoms() {
		// Atoms are already normalised (integer→int, boolean→bool); a
		// remaining `\Integer` / `\Boolean` is a class, not a scalar alias.
		switch {
		case strings.Contains(at, "[]"):
			at = "array"
		case at == "true" || at == "false":
			at = "bool"
		default:
			at = strings.ToLower(at)
		}
		if !seen[at] {
			seen[at] = true
			out = append(out, at)
		}
	}
	return out
}

func castMethod(env *infer.Env, recv, name syntax.Expr, _ bool) *index.Method {
	id, ok := name.(*syntax.Identifier)
	if !ok {
		return nil
	}
	cs := env.TypeOf(recv).Classes()
	if len(cs) != 1 {
		return nil
	}
	return env.Index.FindMethod(strings.TrimPrefix(cs[0], `\`), id.Value, env.PHP)
}

func castStaticMethod(ctx *analysis.Context, env *infer.Env, class, name syntax.Expr) *index.Method {
	id, ok := name.(*syntax.Identifier)
	if !ok {
		return nil
	}
	cls := castClassName(ctx, env, class)
	if cls == "" {
		return nil
	}
	return env.Index.FindMethod(cls, id.Value, env.PHP)
}

// castClassName resolves the class part of a static call or `new`; "" when
// dynamic or unresolvable.
func castClassName(ctx *analysis.Context, env *infer.Env, x syntax.Expr) string {
	nm, ok := x.(*syntax.Name)
	if !ok {
		return ""
	}
	var cls string
	switch strings.ToLower(nm.Value) {
	case "self", "static":
		cls = env.ClassFQN(syntax.EnclosingClass(x))
	case "parent":
		if c := syntax.EnclosingClass(x); c != nil && len(c.Extends) > 0 {
			cls = ctx.Names().Class(c.Extends[0].Value, c.Span().Start)
		}
	default:
		cls = ctx.Names().Class(nm.Value, nm.Span().Start)
	}
	return cls
}

// castRootName returns the name of the plain variable e is, or is an
// element of (`$v`, `$v['k'][0]`); "" otherwise.
func castRootName(e syntax.Expr) string {
	for {
		d, ok := e.(*syntax.ArrayDimFetch)
		if !ok {
			break
		}
		e = d.Var
	}
	if v, ok := e.(*syntax.Variable); ok && v.NameExpr == nil {
		return v.Name
	}
	return ""
}

// castAliased implements D3c: the variable behind a (a itself or the array
// a is an element of) can be written under another name, so its assignments
// do not bound its type. That is the case when its scope binds it by
// reference (`=&`, `[&$v]`, by-reference foreach), declares it `global`,
// or passes it to a parameter that is not known to be by-value; at top
// level also when the file names it in a `global` statement or may
// reach it through an element of `$GLOBALS`.
func castAliased(ctx *analysis.Context, a syntax.Expr) bool {
	name := castRootName(a)
	if name == "" {
		return false
	}
	// An arrow function reads its parent's variables.
	scope := syntax.EnclosingVariableScope(a)
	for {
		arrow, ok := scope.(*syntax.ArrowFunction)
		if !ok {
			break
		}
		scope = syntax.EnclosingVariableScope(arrow)
	}
	found := false
	visit := func(n syntax.Node) bool {
		if found { // pruning a subtree does not stop the walk of its siblings
			return false
		}
		switch x := n.(type) {
		case *syntax.Assign:
			found = x.ByRef && (castRootName(x.Var) == name || castRootName(x.Value) == name)
		case *syntax.ArrayItem:
			found = x.ByRef && castRootName(x.Value) == name
		case *syntax.Foreach:
			found = castForeachBinds(x, name)
		case *syntax.Global:
			for _, v := range x.Vars {
				found = found || castRootName(v) == name
			}
		case *syntax.Arg:
			found = castRootName(x.Value) == name && semanticquery.ArgumentMayWrite(ctx.Types(), x)
		}
		// Nested functions and classes have their own variables; an arrow
		// function shares its parent's.
		switch n.(type) {
		case *syntax.ArrowFunction:
			return !found
		case *syntax.ClassLike:
			return false
		}
		return !found && (n == scope || !syntax.IsVariableScope(n))
	}
	if scope != nil {
		syntax.Inspect(scope, visit)
		return found
	}
	syntax.InspectFile(ctx.File, visit)
	// A top-level variable is a global: any function of the file may bind it.
	syntax.InspectFile(ctx.File, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Global:
			for _, v := range x.Vars {
				found = found || castRootName(v) == name
			}
		case *syntax.ArrayDimFetch: // `$GLOBALS['v']`, `$GLOBALS[$key]`
			if g, ok := x.Var.(*syntax.Variable); ok && g.Name == "GLOBALS" {
				key, lit := astquery.QuotedStringValue(x.Dim)
				found = found || !lit || key == name
			}
		}
		return !found
	})
	return found
}

// castForeachBinds reports whether the loop iterates the variable `name`
// (or one of its elements) by reference, or rebinds it as its by-reference
// value.
func castForeachBinds(x *syntax.Foreach, name string) bool {
	if x.ByRef {
		return castRootName(x.Expr) == name || castRootName(x.Value) == name
	}
	if castRootName(x.Expr) != name {
		return false
	}
	ref := false // `foreach ($v as [&$item])`
	syntax.Inspect(x.Value, func(n syntax.Node) bool {
		if it, ok := n.(*syntax.ArrayItem); ok && it.ByRef {
			ref = true
		}
		return !ref
	})
	return ref
}

// castPrivatePropertyType: only private properties yield their own type
// (declared, else @var types united with the default value's type).
func castPrivatePropertyType(ctx *analysis.Context, env *infer.Env, x *syntax.PropertyFetch) types.Type {
	id, ok := x.Name.(*syntax.Identifier)
	if !ok {
		return types.Unknown
	}
	cs := env.TypeOf(x.Var).Classes()
	if len(cs) != 1 {
		return types.Unknown
	}
	p := env.Index.FindProperty(strings.TrimPrefix(cs[0], `\`), id.Value, env.PHP)
	if p == nil || p.Visibility != index.Private || p.Magic {
		return types.Unknown
	}
	if p.Type != "" {
		return types.FromDoc(p.Type, nil)
	}
	if env.IsNative() {
		return types.Unknown // documented only
	}
	var def types.Type
	switch {
	case p.HasDefault:
		def = infer.LiteralTextType(p.Default)
	case !p.Promoted && !flowquery.CtorAssignsProperty(syntax.EnclosingClass(x), id.Value):
		// No default: an untyped property holds null until written.
		def = types.Null
	}
	return infer.KnownUnion(types.FromDoc(p.DocType, nil), def)
}
