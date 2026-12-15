package lsp

import (
	"cmp"
	"container/heap"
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
	if !filepath.IsAbs(path) {
		return nil // none, or an unsaved buffer
	}
	text, ok := s.textOf(path)
	if !ok || int(span.End) > len(text) {
		return nil // unreadable, or changed since it was indexed
	}
	return &location{URI: pathURI(path), Range: toRange(syntax.NewLineIndex(text), span)}
}

// textOf is the text of the file at path: its open buffer, else what is
// saved; ok is false when it cannot be read.
func (s *Server) textOf(path string) (text []byte, ok bool) {
	s.mu.Lock()
	text, open := s.openBuffer(path)
	s.mu.Unlock()
	if open {
		return text, true
	}
	text, err := safeio.ReadFile(path, syntax.MaxFileSize)
	return text, err == nil
}

// LSP symbol kinds.
const (
	symbolClass     = 5
	symbolMethod    = 6
	symbolEnum      = 10
	symbolInterface = 11
	symbolFunction  = 12
	symbolConstant  = 14
)

// maxWorkspaceSymbols bounds a workspace/symbol answer: clients query again
// as the user types. An empty query, which some clients send once to filter
// on their side, lists the project's own declarations up to
// maxProjectSymbols. Tests lower them.
var (
	maxWorkspaceSymbols = 200
	maxProjectSymbols   = 2000
)

type symbolInformation struct {
	Name          string   `json:"name"`
	Kind          int      `json:"kind"`
	Location      location `json:"location"`
	ContainerName string   `json:"containerName,omitempty"`
}

// symbolEntry is one declaration workspace/symbol can list.
type symbolEntry struct {
	name, lower, container, path string
	kind                         int
	vendor                       bool
	span                         syntax.Span
}

// symbolList is the declarations of one index revision, built once for the
// queries typed against it.
type symbolList struct {
	ix       *index.Index
	revision uint64
	entries  []symbolEntry
}

// symbolEntries lists the declarations of ix, reusing the last list while
// the index keeps its revision.
func (s *Server) symbolEntries(ix *index.Index) []symbolEntry {
	revision := ix.Revision()
	s.mu.Lock()
	cached := s.symbols
	s.mu.Unlock()
	if cached != nil && cached.ix == ix && cached.revision == revision {
		return cached.entries
	}
	world := ix.World()
	var entries []symbolEntry
	add := func(e symbolEntry) {
		e.lower = strings.ToLower(e.name)
		entries = append(entries, e)
	}
	for _, fs := range ix.Files() {
		// Unsaved buffers have no file to point at.
		if !filepath.IsAbs(fs.Path) {
			continue
		}
		vendor := world.Dependency(fs.Path)
		for _, c := range fs.Classes {
			if c.Anonymous {
				continue
			}
			kind := symbolClass
			switch c.Kind {
			case syntax.KindInterface:
				kind = symbolInterface
			case syntax.KindEnum:
				kind = symbolEnum
			}
			add(symbolEntry{name: c.FQN, path: fs.Path, kind: kind, vendor: vendor, span: c.Span})
			for _, m := range c.Methods {
				// A @method tag declares no span: the class stands for it.
				add(symbolEntry{name: c.FQN + "::" + m.Name, container: c.FQN, path: fs.Path, kind: symbolMethod, vendor: vendor, span: methodSpan(m, c)})
			}
		}
		for _, f := range fs.Functions {
			add(symbolEntry{name: f.FQN, path: fs.Path, kind: symbolFunction, vendor: vendor, span: f.Span})
		}
		for _, k := range fs.Constants {
			add(symbolEntry{name: k.FQN, path: fs.Path, kind: symbolConstant, vendor: vendor, span: k.Span})
		}
	}
	s.mu.Lock()
	s.symbols = &symbolList{ix: ix, revision: revision, entries: entries}
	s.mu.Unlock()
	return entries
}

// symbolMatch is an entry matching a query, and how well.
type symbolMatch struct {
	*symbolEntry
	rank int
}

// before orders matches: the best rank first, then the project's own
// declarations before its dependencies', then by name and file.
func (m symbolMatch) before(o symbolMatch) bool {
	if m.rank != o.rank {
		return m.rank < o.rank
	}
	if m.vendor != o.vendor {
		return !m.vendor
	}
	return cmp.Or(strings.Compare(m.name, o.name), strings.Compare(m.path, o.path)) < 0
}

// worst keeps the n best matches seen, its root the worst of them.
type worst []symbolMatch

func (h worst) Len() int           { return len(h) }
func (h worst) Less(i, j int) bool { return h[j].before(h[i]) }
func (h worst) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *worst) Push(x any)        { *h = append(*h, x.(symbolMatch)) }
func (h *worst) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// workspaceSymbols lists the declarations of the workspace index matching
// query (case-insensitively, the best matches first: see
// project.SymbolRank, the project's own before its dependencies'), at most
// maxWorkspaceSymbols; an empty query lists the project's own, at most
// maxProjectSymbols. Nothing before the index is built.
func (s *Server) workspaceSymbols(query string) []symbolInformation {
	s.mu.Lock()
	ix := s.index
	s.mu.Unlock()
	out := []symbolInformation{}
	if ix == nil {
		return out
	}
	query = strings.ToLower(strings.TrimPrefix(query, `\`))
	limit := maxWorkspaceSymbols
	if query == "" {
		limit = maxProjectSymbols
	}
	entries := s.symbolEntries(ix)
	h := make(worst, 0, limit)
	for i := range entries {
		e := &entries[i]
		if query == "" && e.vendor {
			continue
		}
		m := symbolMatch{symbolEntry: e, rank: project.SymbolRank(e.lower, query)}
		switch {
		case m.rank < 0:
		case len(h) < limit:
			heap.Push(&h, m)
		case m.before(h[0]):
			h[0] = m
			heap.Fix(&h, 0)
		}
	}
	// Drained worst first: the best come last.
	best := make([]symbolMatch, len(h))
	for i := len(best) - 1; i >= 0; i-- {
		best[i] = heap.Pop(&h).(symbolMatch)
	}
	type file struct {
		lines *syntax.LineIndex
		size  int
	}
	files := map[string]file{}
	for _, m := range best {
		f, read := files[m.path]
		if !read {
			if text, ok := s.textOf(m.path); ok {
				f = file{syntax.NewLineIndex(text), len(text)}
			}
			files[m.path] = f
		}
		if f.lines == nil || int(m.span.End) > f.size {
			continue // unreadable, or changed since it was indexed
		}
		out = append(out, symbolInformation{Name: m.name, Kind: m.kind, Location: location{URI: pathURI(m.path), Range: toRange(f.lines, m.span)}, ContainerName: m.container})
	}
	return out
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
