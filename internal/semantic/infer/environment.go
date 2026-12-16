package infer

import (
	"strings"

	"github.com/janalis/custos/internal/php/phpdoc"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/types"
)

// Options controls runtime assumptions used for type proofs.
type Options struct {
	// Assertions trusts assert() calls as guards.
	Assertions bool
	// PropertyFactsSurviveCalls keeps what a condition proved of a property
	// across calls that may run project code (which may write it): a rule
	// that reports only what holds even then asks such an environment.
	PropertyFactsSurviveCalls bool
}

// Env infers expression types within one file. Not safe for concurrent use.
type Env struct {
	// Recursive inference (see fixpoint.go): active type queries, the cache
	// entries they wrote, recursion reads awaiting their cycle, the heads
	// found, the types assumed while re-inferring and the re-inference budget.
	typing     int
	fixing     int
	fixpoints  int
	journal    []undo
	hits       []recursionHit
	heads      map[syntax.Expr]bool
	assumed    map[syntax.Expr]types.Type
	classNames map[*syntax.ClassLike]string
	gaps       map[inferenceGapKind]syntax.Span
	gapOwner   *Env
	// parsed: type texts parsed alone (see parsedType), kept on the root
	// Env (see gapRoot) for its twins and configured copies.
	parsed  map[string]types.Type
	options Options
	File    *syntax.File
	Names   *names.Resolver
	Index   *index.Index // project index layered over the stubs
	PHP     phpversion.Version

	chains map[syntax.Expr]nullsafeFact
	cache  map[syntax.Expr]types.Type
	scopes map[syntax.Node]*scopeVars
	// muts lists, per scope, the operations that may change each variable
	// (lazy, see mutations). Kept apart from scopes: a property read asks
	// for them without needing the scope's local definitions.
	muts map[syntax.Node]map[string][]mutation
	busy map[syntax.Expr]bool
	// definedBusy holds the reads definedType is typing: deferred method
	// arguments in a loop may reach each other's definitions.
	definedBusy      map[*syntax.Variable]bool
	functions        map[*syntax.FuncCall]*index.Function
	functionIndex    *index.Index
	functionRevision uint64
	functionVersion  phpversion.Version
	// bases holds the type of variable reads before the element writes
	// reaching them are applied (see baseType).
	bases map[*syntax.Variable]types.Type
	// declCaches holds the types derived from declarations alone (see
	// indexCaches).
	declCaches indexCaches

	// Return types inferred from bodies (see bodyReturn), by declaration span.
	bodies    map[syntax.Span]types.Type
	bodyBusy  map[syntax.Span]bool
	bodyDepth int
	decls     map[syntax.Span]syntax.Node

	// trAssigns indexes, by scope then variable name, the assignments the
	// T-rules read (see TRules.assignments); only the root Env of a file
	// (syntaxRoot) holds it, since it depends on the syntax alone.
	trAssigns map[syntax.Node]map[string][]*syntax.Assign

	// Index-time return inference (see AnnotateReturns): the index holds
	// only this file over the stubs, and deps records the namespaced
	// function names resolved through the global fallback.
	annotating bool
	deps       []string

	// seedUse is the read NarrowedMember narrows from an assumed type: a
	// write of an unknown value to it keeps that type (see
	// afterPropertyWrite).
	seedUse syntax.Expr
	// correlating is set while correlated asks what guards prove of
	// another local, which then follows no correlation of its own.
	correlating bool
	// soleBuf is the buffer overCorrelated lists locals in, nil while one
	// is using it (a nested call allocates its own).
	soleBuf []string

	// generics caches genBindings.
	generics map[string]map[string]tplBindings

	// docs caches DocOf; docScopes caches the template names and type
	// aliases in scope at a declaration (see resolverFor).
	docs      map[syntax.Node]*phpdoc.Doc
	docScopes map[syntax.Node]*docScope

	// asserts caches assertsOf.
	asserts map[syntax.Expr]*callAsserts

	// Untyped property inference (see propinfer.go): writes per class,
	// results and recursion guard by property span, classes by span.
	propWritesCache map[*syntax.ClassLike]*classWrites
	props           map[syntax.Span]types.Type
	propBusy        map[syntax.Span]bool
	classes         map[syntax.Span]syntax.Node

	// guardIdx caches guardIndexOf by statement-list owner (nil: file).
	guardIdx map[syntax.Node]*guardIndex

	// conds caches parsedCond; builtinCalls caches isBuiltinCall.
	conds        map[string]*types.Cond
	builtinCalls map[*syntax.FuncCall]bool
	// declared caches the type a parameter's declaration names.
	declared map[*syntax.Param]types.Type

	// dynReads caches dynamicRead per variable read (computed by
	// variableBase); assignsMemo caches stmtAssigns.
	dynReads          map[*syntax.Variable]uint8
	assignsMemo       map[assignKey]bool
	captures          map[captureKey]types.Type
	captureBusy       map[captureKey]bool
	captureDepth      int
	conditionalChains map[syntax.Expr]bool

	// native: types come from native declarations only (see Native);
	// nativeTwin caches the native Env of this one.
	native     bool
	nativeTwin *Env
	// proven: a native Env whose local reads exclude unseen writes (see
	// Proven); provenTwin caches the proven Env of a native one.
	proven     bool
	provenTwin *Env
}

// Native returns an Env over the same file and index whose types ignore
// user PHPDoc: parameter, property and return docs, inline @var, templates,
// conditional returns, assertions and @param-out of project declarations
// (builtin stub docs still count, they describe PHP), and the index-time
// inferred types (computed with docs). A rule can thus tell whether a
// type rests on PHPDoc only (UnnecessaryCasting). Cached per Env.
func (e *Env) Native() *Env {
	if e.native {
		return e
	}
	if e.nativeTwin == nil {
		e.nativeTwin = NewEnv(e.File, e.Names, e.Index, e.PHP, e.options)
		e.nativeTwin.native = true
		e.nativeTwin.gapOwner = e.gapRoot()
	}
	return e.nativeTwin
}

// WithOptions returns this environment when assumptions match, or a fresh
// cache-isolated environment over the same file/index when they differ.
func (e *Env) WithOptions(options Options) *Env {
	if e.options == options {
		return e
	}
	configured := NewEnv(e.File, e.Names, e.Index, e.PHP, options)
	configured.native = e.native
	configured.proven = e.proven
	configured.gapOwner = e.gapRoot()
	return configured
}

// Renew starts a new round of queries on e, keeping every type it inferred:
// inference does not depend on what a round asks, only on the file and the
// index. The re-inference budget (see maxFixpoints) is spent per round, as a
// new Env's would be, here and in the twins (see Native, Proven).
func (e *Env) Renew() {
	for env := e; env != nil; env = env.nativeTwin {
		env.fixpoints = 0
		if env.provenTwin != nil {
			env.provenTwin.fixpoints = 0
		}
	}
}

// IsNative reports whether e is a native Env (see Native).
func (e *Env) IsNative() bool { return e.native }

// userDoc reports whether documented facts of a declaration (builtin: from
// the stubs) are ignored by this Env (see Native).
func (e *Env) userDoc(builtin bool) bool { return e.native && !builtin }

// docScope holds the @template names and type aliases declared on a
// declaration and its enclosing ones.
type docScope struct {
	tpl     map[string]bool
	aliases map[string]string
}

// DocOf returns the parsed doc comment of declaration n (nil when it has
// none), parsed once per Env.
func (e *Env) DocOf(n syntax.Node) *phpdoc.Doc {
	if d, ok := e.docs[n]; ok {
		return d
	}
	var d *phpdoc.Doc
	if c := index.DocComment(e.File, n); c != "" {
		d = phpdoc.Parse(c)
	}
	if e.docs == nil {
		e.docs = map[syntax.Node]*phpdoc.Doc{}
	}
	e.docs[n] = d
	return d
}

// scopeDocs returns the template names and aliases declared on the
// function-likes and classes enclosing n (n included), innermost last.
func (e *Env) scopeDocs(n syntax.Node) *docScope {
	for n != nil {
		switch n.(type) {
		case *syntax.Function, *syntax.Method, *syntax.Closure, *syntax.ArrowFunction, *syntax.PropertyHook, *syntax.ClassLike:
		default:
			n = n.Parent()
			continue
		}
		break
	}
	if n == nil {
		return nil
	}
	if s, ok := e.docScopes[n]; ok {
		return s
	}
	outer := e.scopeDocs(n.Parent())
	s := outer
	if d := e.DocOf(n); d != nil {
		names, aliases := d.Templates(), d.TypeAliases()
		if len(names) > 0 || len(aliases) > 0 {
			s = &docScope{tpl: map[string]bool{}, aliases: map[string]string{}}
			if outer != nil {
				for k := range outer.tpl {
					s.tpl[k] = true
				}
				for k, v := range outer.aliases {
					s.aliases[k] = v
				}
			}
			for _, t := range names {
				s.tpl[t] = true
			}
			for k, v := range aliases {
				s.aliases[k] = v
			}
			// An imported alias reads as its class declares it; mixed
			// when that is unknown.
			for _, it := range d.ImportedTypes() {
				if def, ok := e.Index.TypeAlias(e.Names.Class(it.From, n.Span().Start), it.Name); ok {
					s.aliases[it.Local] = def
				}
			}
		}
	}
	if e.docScopes == nil {
		e.docScopes = map[syntax.Node]*docScope{}
	}
	e.docScopes[n] = s
	return s
}

// NewEnv creates an inference environment.
func NewEnv(f *syntax.File, r *names.Resolver, ix *index.Index, php phpversion.Version, options Options) *Env {
	return &Env{
		options: options, File: f, Names: r, Index: ix, PHP: php, cache: map[syntax.Expr]types.Type{}, scopes: map[syntax.Node]*scopeVars{}, busy: map[syntax.Expr]bool{},
		bodies: map[syntax.Span]types.Type{}, bodyBusy: map[syntax.Span]bool{},
	}
}

func (e *Env) resolver(at uint32) types.Resolver {
	return func(w string) string { return e.className(w, at) }
}

// className resolves a class name written in a doc type at offset at. For
// a "!name" probe (see names.Resolver.Class) a class declared under that
// name in the current namespace also counts.
func (e *Env) className(w string, at uint32) string {
	if probe, ok := strings.CutPrefix(w, "!"); ok {
		if fqn := e.Names.Class(w, at); fqn != "" {
			return fqn
		}
		if fqn := e.Names.Class(probe, at); e.Index.Class(fqn, e.PHP) != nil {
			return fqn
		}
		return ""
	}
	return e.Names.Class(w, at)
}

// resolverFor resolves names in docs attached around n, mapping @template
// names declared on the enclosing function/method/class to "" (mixed).
func (e *Env) resolverFor(n syntax.Node, at uint32) types.Resolver {
	ds := e.scopeDocs(n)
	if ds == nil {
		return e.resolver(at)
	}
	return func(w string) string {
		if ds.tpl[w] {
			return ""
		}
		if def, ok := ds.aliases[w]; ok {
			return "=" + def
		}
		return e.className(w, at)
	}
}

// indexCaches holds types an Env derives from declarations only, valid
// while the index (and its revision) and the PHP version stay the same.
type indexCaches struct {
	index    *index.Index
	revision uint64
	php      phpversion.Version
	// decls: declaration types by kind, declared and documented type text
	// (see declType).
	decls map[declKey]types.Type
	// this: the type of `$this` in each class (see variableBase).
	this map[*syntax.ClassLike]types.Type
}

// indexCaches returns the declaration caches, emptied first when the index
// or the PHP version changed since they were filled.
func (e *Env) indexCaches() *indexCaches {
	c := &e.declCaches
	if rev := e.Index.Revision(); c.index != e.Index || c.revision != rev || c.php != e.PHP {
		*c = indexCaches{index: e.Index, revision: rev, php: e.PHP}
	}
	return c
}

// declKind tells which view of a declaration declType computes.
type declKind uint8

const (
	declMember       declKind = iota // memberType
	declBuiltin                      // builtinMemberType
	declUnion                        // TRules.declaredAndDoc of a project declaration
	declBuiltinUnion                 // TRules.declaredAndDoc of a builtin one
)

type declKey struct {
	kind          declKind
	declared, doc string
}

// declType types a declaration declared declared and documented doc (both
// as stored in the index) as kind says, cached per Env while the index is
// unchanged (see indexCaches): the doc's class constants resolve through
// the index, and the narrower doc of a member depends on its classes.
func (e *Env) declType(kind declKind, declared, doc string) types.Type {
	c := e.indexCaches()
	key := declKey{kind, declared, doc}
	if t, ok := c.decls[key]; ok {
		return t
	}
	doc = e.resolvedDoc(doc)
	var t types.Type
	switch kind {
	case declMember:
		t = e.memberTypeOf(declared, doc)
	case declBuiltin:
		t = e.builtinMemberTypeOf(declared, doc)
	case declUnion:
		t = KnownUnion(e.parsedType(declared), e.parsedType(doc))
	default:
		d, refined := e.refinedBuiltin(declared, doc)
		t = KnownUnion(d, refined)
	}
	if c.decls == nil {
		c.decls = map[declKey]types.Type{}
	}
	c.decls[key] = t
	return t
}

// maxParsed bounds the parse cache of a root Env, which a language server
// may keep across edits: past it, the cache starts over.
const maxParsed = 1 << 14

// parsedType parses type text as stored in the index (a declared, inferred
// or constant value type, or a resolved doc) without resolver. The result
// depends on the text alone, so it is cached on the root Env (see gapRoot)
// for its twins and configured copies, across index revisions.
func (e *Env) parsedType(text string) types.Type {
	root := e.gapRoot()
	if t, ok := root.parsed[text]; ok {
		return t
	}
	t := types.FromDoc(text, nil)
	if root.parsed == nil || len(root.parsed) >= maxParsed {
		root.parsed = map[string]types.Type{}
	}
	root.parsed[text] = t
	return t
}

// docType resolves PHPDoc constants through the current project index.
func (e *Env) docType(text string, resolve types.Resolver) types.Type {
	return types.FromDocResolved(text, resolve, func(expr string) types.Type {
		return index.ResolveDocType(expr, resolve, func(name string) *index.Class { return e.Index.Class(name, e.PHP) })
	})
}
