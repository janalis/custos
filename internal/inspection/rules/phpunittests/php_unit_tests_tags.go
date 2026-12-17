package phpunittests

import (
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/inspection/phpunit"
	"github.com/janalis/custos/internal/inspection/semanticquery"
	"github.com/janalis/custos/internal/php/syntax"
)

const (
	putProviderMsg = "Point @dataProvider at an existing method: the target cannot be resolved."
	putNamedMsg    = "Give the provider's datasets string keys."
	putDependsMsg  = "Point @depends at an existing test: the target is missing or is not a test."
	putTestMsg     = "Remove '@test': the method name already marks it as a test."
)

// putDocToken returns the doc comment token attached to a declaration.
func putDocToken(f *syntax.File, n, name syntax.Node) (syntax.Token, bool) {
	i := astquery.TokenIndex(f, n.Span().Start)
	for j := i - 1; j >= 0; j-- {
		t := f.Tokens[j]
		switch t.Kind {
		case syntax.TWhitespace, syntax.TComment:
			continue
		case syntax.TDocComment:
			return t, true
		}
		break
	}
	// doc comment between attributes/modifiers and the name
	for k := i; k < len(f.Tokens) && f.Tokens[k].Start < name.Span().Start; k++ {
		if f.Tokens[k].Kind == syntax.TDocComment {
			return f.Tokens[k], true
		}
	}
	return syntax.Token{}, false
}

// putRefLike reports whether a tag value is a reference-like word (D4).
func putRefLike(v string) bool {
	v = strings.TrimSuffix(v, "()")
	if v == "" {
		return false
	}
	cls, member, hasMember := strings.Cut(v, "::")
	if !hasMember {
		return putIsQualifiedName(cls)
	}
	if cls != "" && !putIsQualifiedName(cls) {
		return false
	}
	if member == "" {
		return cls != ""
	}
	if strings.HasPrefix(member, "<") {
		return cls != "" && strings.HasSuffix(member, ">")
	}
	return putIsIdent(member)
}

func putIsIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80 || (i > 0 && c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func putIsQualifiedName(s string) bool {
	s = strings.TrimPrefix(s, `\`)
	if s == "" {
		return false
	}
	for _, p := range strings.Split(s, `\`) {
		if !putIsIdent(p) {
			return false
		}
	}
	return true
}

func putCheckTags(ctx *analysis.Context, m *syntax.Method) {
	cl := m.Parent().(*syntax.ClassLike) // methods only appear in class-like bodies
	if m.Name.Span().Len() == 0 {        // D1: recovered method without a name
		return
	}
	tok, ok := putDocToken(ctx.File, m, m.Name)
	var metadata []phpunit.Metadata
	if ok {
		metadata = phpunit.Tags(ctx.File, tok)
	}
	metadata = append(metadata, phpunit.AttributeMetadata(ctx, m.Attrs)...)
	if len(metadata) == 0 {
		return
	}
	at := m.Span().Start
	classFQN := ctx.Types().ClassFQN(cl)
	isTestName := strings.HasPrefix(m.Name.Value, "test")
	for _, t := range metadata { // D2
		if !t.Annotation { // D3
			continue
		}
		switch t.Name {
		case "@test":
			if isTestName && !t.Attribute { // D11
				putReportTest(ctx, tok, t)
			}
			continue
		case "@dataProvider", "@depends", "@covers":
		default:
			continue
		}
		if !t.Attribute && !putRefLike(t.Value) { // D4 applies only to docblock words
			continue
		}
		switch t.Name {
		case "@dataProvider":
			meth, decl, known := putResolveMember(ctx, t.Value, classFQN, at)
			if meth == "" { // D5
				if known {
					ctx.ReportSeverity(m.Name.Span(), diagnostic.SeverityError, putProviderMsg)
				}
				continue
			}
			if ctx.Bool("SUGGEST_TO_USE_NAMED_DATASETS") && decl != nil && putUnnamedDatasets(decl) { // D6
				ctx.ReportNode(m.Name, putNamedMsg)
			}
		case "@depends":
			meth, decl, known := putResolveMember(ctx, t.Value, classFQN, at)
			if meth == "" { // D7
				if known {
					ctx.ReportSeverity(m.Name.Span(), diagnostic.SeverityError, putDependsMsg)
				}
				continue
			}
			if !strings.HasPrefix(meth, "test") && decl != nil && !putHasTestTag(ctx, decl) { // D8
				ctx.ReportSeverity(m.Name.Span(), diagnostic.SeverityError, putDependsMsg)
			}
		case "@covers":
			if t.Attribute {
				putCheckCoversAttribute(ctx, m.Name, t)
				continue
			}
			ref := t.Value
			if strings.HasPrefix(ref, "::") { // D10a: ::m against @coversDefaultClass
				if def := putCoversDefaultClass(ctx, cl); def != "" && !strings.HasPrefix(ref, "::<") && putCoversResolves(ctx, def+ref, at) {
					continue
				}
			}
			// E9d: a test whose own hierarchy is not indexed runs without its
			// framework's code, which may hold the class covered.
			if !strings.HasPrefix(ref, "::") && !semanticquery.HierarchyResolved(ctx.Index(), classFQN, ctx.PHP) {
				continue
			}
			if !putCoversResolves(ctx, ref, at) { // D9, D10
				ctx.ReportSeverity(m.Name.Span(), diagnostic.SeverityError, "Point @covers at an existing target: '"+t.Value+"' cannot be resolved.")
			}
		}
	}
}

// putResolveMember resolves a @dataProvider/@depends reference to a method:
// it returns the method's declared name ("" when unresolved) and its
// declaration when it lives in this file. known is false when the method
// was not found but the class has an ancestor or trait outside the index,
// which may declare it.
func putResolveMember(ctx *analysis.Context, ref, classFQN string, at uint32) (name string, decl *syntax.Method, known bool) {
	ref = strings.TrimSuffix(ref, "()")
	cls, member, hasClass := strings.Cut(ref, "::")
	if !hasClass {
		member, cls = cls, ""
	}
	fqn := classFQN
	if hasClass {
		if cls == "" || member == "" || strings.HasPrefix(member, "<") {
			return "", nil, true
		}
		fqn = putClassRef(ctx, cls, at)
	}
	m := ctx.Index().FindMethod(fqn, member, ctx.PHP)
	if m == nil {
		return "", nil, semanticquery.HierarchyResolved(ctx.Index(), fqn, ctx.PHP)
	}
	return m.Name, putFindMethodDecl(ctx, m.Class, m.Name), true
}

// putFindMethodDecl returns the declaration of class::method when the class
// is declared in this file.
func putFindMethodDecl(ctx *analysis.Context, class, method string) *syntax.Method {
	var found *syntax.Method
	syntax.InspectFile(ctx.File, func(n syntax.Node) bool {
		if found != nil {
			return false
		}
		cl, ok := n.(*syntax.ClassLike)
		if !ok {
			return true
		}
		if cl.Name != nil && strings.EqualFold(ctx.Types().ClassFQN(cl), strings.TrimPrefix(class, `\`)) {
			for _, mem := range cl.Members {
				if md, ok := mem.(*syntax.Method); ok && md.Name != nil && strings.EqualFold(md.Name.Value, method) {
					found = md
				}
			}
		}
		return found == nil
	})
	return found
}

// putHasTestTag reports whether a method's docblock carries @test anywhere.
func putHasTestTag(ctx *analysis.Context, m *syntax.Method) bool {
	for _, metadata := range phpunit.AttributeMetadata(ctx, m.Attrs) {
		if metadata.Name == "@test" {
			return true
		}
	}
	tok, ok := putDocToken(ctx.File, m, m.Name)
	if !ok {
		return false
	}
	for _, t := range phpunit.Tags(ctx.File, tok) {
		if t.Name == "@test" {
			return true
		}
	}
	return false
}

// putUnnamedDatasets implements D6 on a provider declaration.
func putUnnamedDatasets(m *syntax.Method) bool {
	if m.Modifiers.Has(syntax.TAbstract) || m.Body == nil || len(m.Body.Stmts) == 0 {
		return false
	}
	ret, ok := m.Body.Stmts[len(m.Body.Stmts)-1].(*syntax.Return)
	if !ok || ret.Expr == nil {
		return false
	}
	arr, ok := ret.Expr.(*syntax.Array)
	if !ok || len(arr.Items) == 0 {
		return false
	}
	if first := arr.Items[0]; first != nil { // nil: an empty slot (invalid PHP)
		switch k := first.Key.(type) {
		case *syntax.Literal:
			return k.LitKind != syntax.LitString
		case *syntax.InterpolatedString:
			return false
		}
	}
	return true
}

// putCoversDefaultClass returns the value of the class docblock's
// @coversDefaultClass tag ("" when absent).
func putCoversDefaultClass(ctx *analysis.Context, cl *syntax.ClassLike) string {
	if cl.Name == nil {
		return ""
	}
	tok, ok := putDocToken(ctx.File, cl, cl.Name)
	if !ok {
		return ""
	}
	for _, t := range phpunit.Tags(ctx.File, tok) {
		if t.Annotation && t.Name == "@coversDefaultClass" && putRefLike(t.Value) {
			return t.Value
		}
	}
	return ""
}

// putCoversResolves implements D9/D10.
func putCoversResolves(ctx *analysis.Context, ref string, at uint32) bool {
	needCallable := strings.Contains(ref, "::") && !strings.Contains(ref, "::<")
	endsColons := strings.HasSuffix(ref, "::")
	var classOK, callableOK bool
	cls, member, hasMember := strings.Cut(strings.TrimSuffix(ref, "()"), "::")
	switch {
	case hasMember && cls == "":
		callableOK = putFunctionExists(ctx, member, at)
	case hasMember:
		fqn := putClassRef(ctx, cls, at)
		if ctx.Index().Class(fqn, ctx.PHP) != nil {
			classOK = true
			// a method missing from a class with an unindexed ancestor or
			// trait may be inherited from it
			if member != "" && !strings.HasPrefix(member, "<") &&
				(ctx.Index().FindMethod(fqn, member, ctx.PHP) != nil || !semanticquery.HierarchyResolved(ctx.Index(), fqn, ctx.PHP)) {
				callableOK = true
			}
			if endsColons {
				callableOK = true
			}
		}
	default:
		fqn := putClassRef(ctx, cls, at)
		if ctx.Index().Class(fqn, ctx.PHP) != nil {
			classOK = true
		} else if putFunctionExists(ctx, cls, at) {
			callableOK = true
		}
	}
	if needCallable {
		return callableOK
	}
	return classOK || callableOK // a bare name may be a global function (`@covers \clean_param`)
}

// putClassRef resolves a class named in a tag. PHPUnit reads these names
// as fully qualified (`@covers Vendor\Pkg\Cls`, no leading backslash
// needed), so a name that exists as written wins over the namespace-
// relative reading (custos).
func putClassRef(ctx *analysis.Context, cls string, at uint32) string {
	if fq := strings.TrimPrefix(cls, `\`); strings.Contains(fq, `\`) && ctx.Index().Class(fq, ctx.PHP) != nil {
		return fq
	}
	return strings.TrimPrefix(ctx.Names().Class(cls, at), `\`)
}

// putFunctionExists resolves a function name (never empty: D4 rejects
// `::` and empty references).
func putFunctionExists(ctx *analysis.Context, name string, at uint32) bool {
	fqn, fb := ctx.Names().Function(name, at)
	return ctx.Index().ResolveFunction(fqn, fb, ctx.PHP) != nil
}

// putReportTest reports a redundant @test tag with its removal fix (F17).
func putReportTest(ctx *analysis.Context, tok syntax.Token, t phpunit.Metadata) {
	src := ctx.Src
	span := syntax.Span{Start: t.Start, End: t.End}
	ctx.Report(span, putTestMsg, diagnostic.Fix{
		Title: "Remove @test",
		Edits: func() []diagnostic.TextEdit {
			end := t.End
			// value text on the same line, up to the newline or the closer
			e := end
			for e < tok.End && src[e] != '\n' && src[e] != '\r' && !(src[e] == '*' && e+1 < tok.End && src[e+1] == '/') {
				if src[e] == '@' && (src[e-1] == ' ' || src[e-1] == '\t') {
					// another tag shares the line: it now starts where @test did
					return []diagnostic.TextEdit{{Span: syntax.Span{Start: t.Start, End: e}}}
				}
				e++
			}
			for e > end && (src[e-1] == ' ' || src[e-1] == '\t') {
				e--
			}
			end = e
			start := t.Start
			for start > tok.Start && (src[start-1] == ' ' || src[start-1] == '\t') {
				start--
			}
			if start > tok.Start+3 && src[start-1] == '*' {
				start--
			}
			return []diagnostic.TextEdit{{Span: syntax.Span{Start: start, End: end}}}
		},
	})
}

func putCheckCoversAttribute(ctx *analysis.Context, owner *syntax.Identifier, metadata phpunit.Metadata) {
	if ctx.Index().Class(strings.TrimPrefix(metadata.Value, `\`), ctx.PHP) == nil {
		ctx.ReportSeverity(owner.Span(), diagnostic.SeverityError, "Point @covers at an existing target: '"+metadata.Value+"' cannot be resolved.")
	}
}

func putCheckClassAttributes(ctx *analysis.Context, class *syntax.ClassLike) {
	if class.Name == nil || class.Name.Span().Len() == 0 {
		return
	}
	for _, metadata := range phpunit.AttributeMetadata(ctx, class.Attrs) {
		if metadata.Name == "@covers" {
			putCheckCoversAttribute(ctx, class.Name, metadata)
		}
	}
}
