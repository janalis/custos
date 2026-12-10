package staticinvocationviathis

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/types"
)

// staticInvocationViaThis flags static methods called through an object
// (`$this->make()`, `$obj->make()`).
type staticInvocationViaThis struct{}

func (staticInvocationViaThis) ID() string { return "StaticInvocationViaThis" }
func (staticInvocationViaThis) Semantic()  {}
func (staticInvocationViaThis) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KMethodCall}
}

func (staticInvocationViaThis) Check(ctx *analysis.Context, n syntax.Node) {
	call := n.(*syntax.MethodCall)
	if call.NullSafe || call.Span().Len() == 0 { // D1
		return
	}
	id, ok := call.Name.(*syntax.Identifier)
	if !ok || id.Value == "" || strings.HasPrefix(id.Value, "static") { // D2
		return
	}
	switch call.Var.(type) { // D3
	case *syntax.FuncCall, *syntax.MethodCall, *syntax.StaticCall:
		return
	}
	m := sivtResolve(ctx, call.Var, id.Value) // D4
	// A `@method static` tag documents a magic method: through -> it goes
	// to __call(), through :: to __callStatic() (custos diverges).
	if m == nil || !m.Static || m.Magic {
		return
	}
	if sivtExcluded(ctx, m) || sivtTestAssertion(ctx, call, m) { // D5
		return
	}
	scope := syntax.EnclosingVariableScopeIn(ctx.File, call)
	if v, ok := call.Var.(*syntax.Variable); ok && v.NameExpr == nil && v.Name == "this" { // D6
		meth, ok := scope.(*syntax.Method)
		if !ok || meth.Modifiers.Has(syntax.TStatic) {
			return
		}
		thisSpan := v.Span()
		arrow, _ := astquery.FindToken(ctx.File, syntax.Span{Start: thisSpan.End, End: id.Span().Start}, syntax.TObjectOperator) // not ?-> (D1)
		kw := sivtKeyword(meth, m)
		msg := "Static method " + m.Name + "() called through $this; use " + kw + "::" + m.Name + "()."
		if sivtOpensInterpolation(v) {
			// `{static::m()}` is literal text: no fix inside a string.
			ctx.Report(thisSpan, msg)
			return
		}
		ctx.Report(thisSpan, msg, diagnostic.Fix{
			Title: "Use " + kw + "::",
			Edits: func() []diagnostic.TextEdit {
				return []diagnostic.TextEdit{
					{Span: thisSpan, NewText: kw},
					{Span: syntax.Span{Start: arrow.Start, End: arrow.End}, NewText: "::"},
				}
			},
		})
		return
	}
	if v, ok := call.Var.(*syntax.Variable); ok && v.NameExpr == nil && scope != nil && sivtScopeInput(scope, v.Name) { // D7 / E6
		return
	}
	ctx.Report(call.Span(), "Static method "+id.Value+"() called on an instance; call it with ::.")
}

// sivtOpensInterpolation reports whether `$this` is the leftmost token of
// a `{$…}` part of a double-quoted string, heredoc or backtick command:
// interpolation needs the leading `$`, so `{static::m()}` would be text.
// A `$this` nested deeper (`{$rows[$this->m()]}`) is an ordinary expression.
func sivtOpensInterpolation(v *syntax.Variable) bool {
	start := v.Span().Start
	// The enclosing method starts before `$this`, so the climb always ends.
	for p := v.Parent(); ; p = p.Parent() {
		if _, ok := p.(*syntax.InterpolatedString); ok {
			return true
		}
		if p.Span().Start < start {
			return false
		}
	}
}

// sivtResolve resolves `recv->name()` to a method declaration via the
// receiver's inferred type. custos: with a union receiver every class must
// resolve the method as static (`Db|AdapterInterface` where only `Db`
// declares a static fetchAll() is an instance call on the adapter);
// otherwise the first non-static declaration is returned.
func sivtResolve(ctx *analysis.Context, recv syntax.Expr, name string) *index.Method {
	t := ctx.TypeOf(recv)
	if v, ok := recv.(*syntax.Variable); ok && v.Name == "this" && t.IsUnknown() {
		// In a trait `$this` is the (unknown) using class; the trait's
		// own methods are members of it.
		if fqn := ctx.Types().ClassFQN(syntax.EnclosingClass(recv)); fqn != "" {
			t = types.Of(`\` + fqn)
		}
	}
	if t.IsUnknown() {
		return nil
	}
	ix := ctx.Index()
	var first *index.Method
	for _, cls := range t.Classes() {
		m := sivtFind(ix, strings.TrimPrefix(cls, `\`), name, ctx)
		if m == nil {
			continue
		}
		if !m.Static {
			return m
		}
		if first == nil {
			first = m
		}
	}
	if first != nil && len(t.Classes()) > 1 {
		for _, cls := range t.Classes() {
			if sivtFind(ix, strings.TrimPrefix(cls, `\`), name, ctx) == nil {
				return nil // the method's kind is unknown on that member
			}
		}
	}
	return first
}

// sivtFind looks name up through the hierarchy of cls. An abstract method
// of a used trait only states a requirement (custos diverges): the
// implementation inherited from a parent decides, and when none is found
// while an ancestor does not resolve, the method stays unknown.
func sivtFind(ix *index.Index, cls, name string, ctx *analysis.Context) *index.Method {
	lname := strings.ToLower(name)
	var required *index.Method
	for _, c := range ix.Ancestors(cls, ctx.PHP) {
		m, ok := c.Methods[lname]
		if !ok || !m.Avail.In(ctx.PHP) {
			continue
		}
		if !m.Abstract || c.Kind != syntax.KindTrait {
			return m
		}
		if required == nil {
			required = m
		}
	}
	if required != nil && !semanticquery.HierarchyResolved(ix, cls, ctx.PHP) {
		return nil
	}
	return required
}

// sivtExcluded applies EXCEPT_PHPUNIT_ASSERTIONS / EXCEPT_ELOQUENT_MODELS.
func sivtExcluded(ctx *analysis.Context, m *index.Method) bool {
	fqn := `\` + strings.TrimPrefix(m.Class, `\`)
	if ctx.Bool("EXCEPT_PHPUNIT_ASSERTIONS") && strings.HasPrefix(fqn, `\PHPUnit`) &&
		strings.HasPrefix(strings.ReplaceAll(fqn, "_", `\`), `\PHPUnit\Framework\`) {
		return true
	}
	// Symfony's PHPUnit assertion traits (WebTestAssertionsTrait,
	// MailerAssertionsTrait, …) extend the same convention.
	if ctx.Bool("EXCEPT_PHPUNIT_ASSERTIONS") && strings.HasPrefix(fqn, `\Symfony\Bundle\FrameworkBundle\Test\`) {
		return true
	}
	// custos: an abstract redeclaration of one of PHPUnit's static
	// assertions (a trait stating `abstract public static function
	// assertIsResource(…)` so static analysers narrow through it) is
	// implemented by PHPUnit's own Assert in the using test case.
	if ctx.Bool("EXCEPT_PHPUNIT_ASSERTIONS") && m.Abstract {
		if a := ctx.Index().FindMethod(`PHPUnit\Framework\Assert`, m.Name, ctx.PHP); a != nil && a.Static {
			return true
		}
	}
	if ctx.Bool("EXCEPT_ELOQUENT_MODELS") && strings.EqualFold(fqn, `\Illuminate\Database\Eloquent\Model`) {
		return true
	}
	// custos: XMLReader::open()/XML() are declared static but, called on an
	// instance, open that instance (`$this->reader->open($f)`).
	if strings.EqualFold(fqn, `\XMLReader`) && (strings.EqualFold(m.Name, "open") || strings.EqualFold(m.Name, "xml")) {
		return true
	}
	return false
}

// sivtTestAssertion applies EXCEPT_PHPUNIT_ASSERTIONS to a project's own
// static `assert…` helper called in a PHPUnit test case, which follows the
// convention of PHPUnit's assertions (custos).
func sivtTestAssertion(ctx *analysis.Context, call syntax.Node, m *index.Method) bool {
	if !ctx.Bool("EXCEPT_PHPUNIT_ASSERTIONS") || !strings.HasPrefix(strings.ToLower(m.Name), "assert") {
		return false
	}
	fqn := ctx.Types().ClassFQN(syntax.EnclosingClass(call))
	for depth := 0; fqn != "" && depth < 64; depth++ {
		if strings.EqualFold(strings.TrimPrefix(fqn, `\`), `PHPUnit\Framework\TestCase`) {
			return true
		}
		cls := ctx.Index().Class(fqn, ctx.PHP)
		if cls == nil {
			return false
		}
		fqn = cls.Parent
	}
	return false
}

// sivtScopeInput reports whether name is a parameter or closure `use`
// variable of the function-like scope.
func sivtScopeInput(scope syntax.Node, name string) bool {
	for _, p := range syntax.FuncLikeParams(scope) {
		if p.Var != nil && p.Var.Name == name {
			return true
		}
	}
	if c, ok := scope.(*syntax.Closure); ok {
		for _, u := range c.Uses {
			if u.Var != nil && u.Var.Name == name {
				return true
			}
		}
	}
	return false
}

// sivtKeyword picks the class keyword for the fixing. `$this->m()` resolves m
// on the runtime class; `self::m()` on the lexical class, which differs
// when a subclass overrides m (custos diverges: upstream always uses self).
// self is kept only when m cannot be overridden: a private or final method,
// or a final (or enum) enclosing class.
func sivtKeyword(meth *syntax.Method, m *index.Method) string {
	if m.Visibility == index.Private || m.Final {
		return "self"
	}
	if cl, ok := meth.Parent().(*syntax.ClassLike); ok && (cl.ClassKind == syntax.KindEnum || cl.Modifiers.Has(syntax.TFinal)) {
		return "self"
	}
	return "static"
}

// PartialCalls: a first-class callable or partial application refers to
// its callee as a call does.
func (staticInvocationViaThis) PartialCalls() {}
