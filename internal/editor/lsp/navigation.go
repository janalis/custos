package lsp

import (
	"net/url"
	"path/filepath"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/stubs"
)

type positionParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Position position `json:"position"`
}

type markupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type hoverResult struct {
	Contents markupContent `json:"contents"`
	Range    lspRange      `json:"range"`
}

type location struct {
	URI   string   `json:"uri"`
	Range lspRange `json:"range"`
}

// cursor is an open document parsed for a position request, with the index
// its names resolve against.
type cursor struct {
	path   string
	lines  *syntax.LineIndex
	file   *syntax.File
	offset uint32
	ix     *index.Index
	cfg    *config.Config
}

// at parses the document p names at its position; ok is false when it is
// not open or no configuration is loaded. The index is the workspace's,
// else (not built yet, or no rule reads one) the builtin declarations and
// the document's own.
func (s *Server) at(p positionParams) (c cursor, ok bool) {
	s.mu.Lock()
	d, open := s.docs[p.TextDocument.URI]
	c.ix, c.cfg = s.index, s.cfg
	var text []byte
	if open {
		c.path, c.lines, text = d.path, d.lines, d.text
	}
	s.mu.Unlock()
	if !open || c.cfg == nil {
		return c, false
	}
	c.offset = c.lines.OffsetUTF16(p.Position.Line, p.Position.Character)
	c.file = syntax.ParseBest(c.path, text, c.cfg.Parse())
	if c.ix == nil {
		c.ix = index.New(stubs.Index())
		c.ix.Add(project.ExtractSymbols(c.path, text, c.cfg.Parse(), c.cfg.Infer()))
	}
	return c, true
}

// hover shows the type inferred for the narrowest expression under the
// cursor, reading PHPDoc, and the native type when it differs; nil when it
// is unknown.
func (s *Server) hover(p positionParams) *hoverResult {
	c, ok := s.at(p)
	if !ok {
		return nil
	}
	expr := syntax.ExprAt(c.file, c.offset)
	if expr == nil {
		return nil
	}
	env := infer.NewEnv(c.file, names.New(c.file), c.ix, c.cfg.PHP, c.cfg.Infer())
	// A variable assigned holds what the assignment yields.
	typed := expr
	if a := syntax.AssignmentOf(c.file, expr); a != nil {
		typed = a
	}
	doc, native := env.TypeOf(typed), env.Native().TypeOf(typed)
	if doc.IsUnknown() {
		return nil
	}
	s.mu.Lock()
	markdown := s.hoverMarkdown
	s.mu.Unlock()
	differs := !native.IsUnknown() && native.String() != doc.String()
	content := markupContent{Kind: "plaintext", Value: doc.String()}
	if differs {
		content.Value += "\nnative: " + native.String()
	}
	if markdown {
		content = markupContent{Kind: "markdown", Value: "```php\n" + doc.String() + "\n```"}
		if differs {
			content.Value += "\nnative: `" + native.String() + "`"
		}
	}
	return &hoverResult{Contents: content, Range: toRange(c.lines, expr.Span())}
}

// definition locates the declaration of the class, function, constant,
// method or class constant named under the cursor; nil when the index
// holds none from a file (builtins have none).
func (s *Server) definition(p positionParams) *location {
	c, ok := s.at(p)
	if !ok {
		return nil
	}
	path, span := declarationAt(c)
	if path == "" {
		return nil
	}
	s.mu.Lock()
	text, open := s.openBuffer(path)
	s.mu.Unlock()
	if !open {
		var err error
		if text, err = safeio.ReadFile(path, syntax.MaxFileSize); err != nil {
			return nil
		}
	}
	if int(span.End) > len(text) {
		return nil // the file changed since it was indexed
	}
	return &location{URI: pathURI(path), Range: toRange(syntax.NewLineIndex(text), span)}
}

// declarationAt returns the file and span of the declaration the name
// under the cursor refers to; "" when none is known.
func declarationAt(c cursor) (string, syntax.Span) {
	nodes := syntax.PathAt(c.file, c.offset)
	if len(nodes) < 2 {
		return "", syntax.Span{}
	}
	r := names.New(c.file)
	php := c.cfg.PHP
	parent := nodes[len(nodes)-2]
	// classes lists the classes an expression names or holds.
	classes := func(e syntax.Expr) []string {
		if n, ok := e.(*syntax.Name); ok {
			return []string{className(r, nodes, n)}
		}
		var out []string
		for _, class := range infer.NewEnv(c.file, r, c.ix, php, c.cfg.Infer()).TypeOf(e).Classes() {
			out = append(out, strings.TrimPrefix(class, `\`))
		}
		return out
	}
	switch n := nodes[len(nodes)-1].(type) {
	case *syntax.Name:
		switch p := parent.(type) {
		case *syntax.FuncCall:
			fqn, fallback := r.Function(n.Value, n.Span().Start)
			fn := c.ix.Function(fqn, php)
			if fn == nil && fallback != "" {
				fn = c.ix.Function(fallback, php)
			}
			if fn != nil {
				return fn.File, fn.Span
			}
		case *syntax.ConstFetch:
			fqn, fallback := r.Const(n.Value, n.Span().Start)
			k := c.ix.Constant(fqn, php)
			if k == nil && fallback != "" {
				k = c.ix.Constant(fallback, php)
			}
			if k != nil {
				return k.File, k.Span
			}
		case *syntax.UseItem:
			// Imported names are fully qualified, after the prefix of a
			// group use; the statement or the item says what they import.
			fqn, kind := strings.TrimPrefix(p.Name.Value, `\`), p.Type
			if use, ok := nodes[len(nodes)-3].(*syntax.Use); ok {
				if use.Prefix != nil {
					fqn = strings.TrimPrefix(use.Prefix.Value, `\`) + `\` + fqn
				}
				if kind == syntax.UseNormal {
					kind = use.Type
				}
			}
			switch kind {
			case syntax.UseFunction:
				if fn := c.ix.Function(fqn, php); fn != nil {
					return fn.File, fn.Span
				}
			case syntax.UseConst:
				if k := c.ix.Constant(fqn, php); k != nil {
					return k.File, k.Span
				}
			default:
				if class := c.ix.Class(fqn, php); class != nil {
					return class.File, class.Span
				}
			}
		default:
			if class := c.ix.Class(className(r, nodes, n), php); class != nil {
				return class.File, class.Span
			}
		}
	case *syntax.Identifier:
		var owner syntax.Expr
		switch p := parent.(type) {
		case *syntax.MethodCall:
			owner = p.Var
		case *syntax.StaticCall:
			owner = p.Class
		case *syntax.ClassConstFetch:
			for _, class := range classes(p.Class) {
				if k := c.ix.FindConst(class, n.Value, php); k != nil {
					if decl := c.ix.Class(k.Class, php); decl != nil {
						return decl.File, k.Span
					}
				}
			}
			return "", syntax.Span{}
		default:
			return "", syntax.Span{}
		}
		for _, class := range classes(owner) {
			if m := c.ix.FindMethod(class, n.Value, php); m != nil {
				if decl := c.ix.Class(m.Class, php); decl != nil {
					return decl.File, methodSpan(m, decl)
				}
			}
		}
	}
	return "", syntax.Span{}
}

// methodSpan is where m is declared: a method documented by a @method tag
// has no span of its own, and points at its class.
func methodSpan(m *index.Method, class *index.Class) syntax.Span {
	if m.Span.End == 0 {
		return class.Span
	}
	return m.Span
}

// className resolves a class name written at n, self, static and parent
// naming the class declaration around it.
func className(r *names.Resolver, nodes []syntax.Node, n *syntax.Name) string {
	fqn := r.Class(n.Value, n.Span().Start)
	if fqn != "self" && fqn != "static" && fqn != "parent" {
		return fqn
	}
	for i := len(nodes) - 1; i >= 0; i-- {
		if decl, ok := nodes[i].(*syntax.ClassLike); ok {
			if fqn == "parent" {
				return r.ParentFQN(decl)
			}
			return r.DeclFQN(decl)
		}
	}
	return ""
}

// pathURI is the file URI of an absolute path.
func pathURI(path string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/dir → /C:/dir
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}
