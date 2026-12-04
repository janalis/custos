package index

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/names"
	"github.com/janalis/custos/internal/semantic/readmap"
)

// Index holds symbols keyed by lower-case FQN (constants: exact case, with
// a lower-case fallback). It is safe for concurrent reads; Add/Remove take a
// write lock. A base index (the embedded stubs) is consulted after the
// project symbols. An Index is a handle on its symbols: a recording view
// (see Recording) shares them.
type Index struct {
	*store
	// rec, when set, collects the names the lookups through this handle
	// ask about.
	rec *Reads
}

// store is what the handles of one index share.
type store struct {
	mu        sync.RWMutex
	base      *Index
	classes   map[string][]*Class
	functions map[string][]*Function
	constants map[string][]*Constant
	files     map[string]*FileSymbols
	aliases   map[string][]classAlias // lower alias -> declarations, in insertion order
	// children (lower parent/interface FQN -> child FQNs) and aliasedBy
	// (lower original FQN -> the aliases class_alias() gives it) are built on
	// first use and dropped by Add and Remove (see table).
	children atomic.Pointer[map[string][]string]
	// selfOut (lower method name -> classes declaring it with a documented
	// receiver type after the call).
	selfOut atomic.Pointer[map[string][]string]
	// users (lower trait FQN -> class-likes using it).
	users     atomic.Pointer[map[string][]string]
	aliasedBy atomic.Pointer[map[string][]string]
	// restsOnFunction and restsOnClass (lower function or class FQN -> the
	// paths of the files resting on it, see Dependents).
	restsOnFunction atomic.Pointer[map[string][]string]
	restsOnClass    atomic.Pointer[map[string][]string]
	// extending caches Extending by name, valid for the generation stored.
	extending sync.Map

	// gen counts the changes (Add/Remove) of this layer; ancestors caches
	// Ancestors per class and version, valid while the generation of this
	// layer and of every base layer is unchanged (see generation).
	gen              atomic.Uint64
	frozen           atomic.Bool
	deferAliases     atomic.Bool // see DeferTypeAliases
	ancMu            sync.RWMutex
	ancestors        map[ancKey]ancEntry
	methodGeneration uint64
	methodMu         sync.RWMutex
	methods          map[resolvedMethodKey]resolvedMethodEntry
	// frozenMethods caches FindMethod once the index is frozen, for the
	// generation it was made for. A run's workers repeat each lookup many
	// times, and a read map serves a repeated one without a lock; only a
	// first lookup takes it.
	frozenMethods atomic.Pointer[frozenMethodCache]
	// memo holds the results of Memo, by key, once the index is frozen.
	memo sync.Map // any -> memoEntry
	// globals caches GlobalNames for globalsGeneration.
	globalsMu         sync.Mutex
	globals           map[string]bool
	globalsGeneration uint64
	// world is what SetWorld recorded; nil when nothing was.
	world *World
}

type resolvedMethodKey struct {
	class, name string
	version     phpversion.Version
}

type resolvedMethodEntry struct {
	generation uint64
	method     *Method
}

const (
	maxResolvedMethods        = 1 << 16
	maxResolvedMethodKeyBytes = 1024
)

type ancKey struct {
	fqn string // lower-case
	ver phpversion.Version
}

type ancEntry struct {
	gen      uint64
	cls      []*Class
	complete bool // false when MaxAncestors cut the list
}

// MaxAncestors caps the classes Ancestors returns (the class itself, its
// traits, parents and interfaces, breadth-first). Real hierarchies stay
// far below; a hostile chain of thousands of classes would otherwise make
// every member lookup linear in its depth.
const MaxAncestors = 256

// generation is the sum of the change counters of this layer and its base
// layers: it changes whenever a layer the lookups read changes.
func (ix *Index) generation() uint64 {
	g := ix.gen.Load()
	if ix.base != nil {
		g += ix.base.generation()
	}
	return g
}

// GlobalNames returns the global variables a function-like of any indexed
// file binds ("" for one that may reach any). The result is shared: callers
// must not modify it.
func (ix *Index) GlobalNames() map[string]bool {
	ix.readOther(readGlobals, "")
	g := ix.generation()
	ix.globalsMu.Lock()
	defer ix.globalsMu.Unlock()
	if ix.globals != nil && ix.globalsGeneration == g {
		return ix.globals
	}
	names := map[string]bool{}
	if ix.base != nil {
		for name := range ix.base.GlobalNames() {
			names[name] = true
		}
	}
	ix.mu.RLock()
	for _, fs := range ix.files {
		for _, name := range fs.Globals {
			names[name] = true
		}
	}
	ix.mu.RUnlock()
	ix.globals, ix.globalsGeneration = names, g
	return names
}

// Revision changes whenever declarations in this index or a base layer change.
// File-local query caches use it to reject results from an earlier index state.
func (ix *Index) Revision() uint64 { return ix.generation() }

// New returns an empty index layered over base (may be nil).
func New(base *Index) *Index {
	return &Index{store: &store{
		base: base, classes: map[string][]*Class{}, functions: map[string][]*Function{},
		constants: map[string][]*Constant{}, files: map[string]*FileSymbols{},
	}}
}

// Freeze declares that no file will be added or removed anymore. Lookups then
// skip the read lock, which concurrent analyses of a large project otherwise
// contend on; Add and Remove panic.
func (ix *Index) Freeze() {
	ix.mu.Lock()
	ix.frozen.Store(true)
	ix.mu.Unlock()
}

func (ix *Index) mutable() {
	if ix.frozen.Load() {
		panic("index: frozen")
	}
}

// rlock takes the read lock unless the index is frozen and reports whether
// runlock has to release it.
func (ix *Index) rlock() bool {
	if ix.frozen.Load() {
		return false
	}
	ix.mu.RLock()
	return true
}

func (ix *Index) runlock(locked bool) {
	if locked {
		ix.mu.RUnlock()
	}
}

func key(fqn string) string { return names.Fold(strings.TrimPrefix(fqn, `\`)) }

// Add inserts (or replaces) the symbols of one file, linking the type
// aliases its classes import first (see DeferTypeAliases): no reader sees
// fs before.
func (ix *Index) Add(fs *FileSymbols) {
	if !ix.deferAliases.Load() {
		ix.linkAliases(fs)
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.mutable()
	ix.removeLocked(fs.Path)
	ix.files[fs.Path] = fs
	for _, c := range fs.Classes {
		k := key(c.FQN)
		ix.classes[k] = append(ix.classes[k], c)
	}
	for _, f := range fs.Functions {
		k := key(f.FQN)
		ix.functions[k] = append(ix.functions[k], f)
	}
	for _, c := range fs.Constants {
		k := c.indexKey()
		ix.constants[k] = append(ix.constants[k], c)
	}
	for pos, a := range fs.ClassAliases {
		if ix.aliases == nil {
			ix.aliases = map[string][]classAlias{}
		}
		ix.aliases[key(a[0])] = append(ix.aliases[key(a[0])], classAlias{original: a[1], file: fs.Path, fallback: fs.ClassAliasFallbacks[pos]})
	}
	ix.dropTables()
	ix.gen.Add(1)
	ix.clearMethodCache()
}

// Remove drops the symbols of a file.
func (ix *Index) Remove(path string) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.mutable()
	ix.removeLocked(path)
	ix.dropTables()
	ix.gen.Add(1)
	ix.clearMethodCache()
}

// clearMethodCache runs under the index write lock. Method lookups never hold
// their cache lock while acquiring the index lock.
func (ix *Index) clearMethodCache() {
	ix.methodMu.Lock()
	ix.methods = nil
	ix.methodGeneration = 0
	ix.methodMu.Unlock()
}

func (ix *Index) removeLocked(path string) {
	old, ok := ix.files[path]
	if !ok {
		return
	}
	delete(ix.files, path)
	for _, c := range old.Classes {
		ix.classes[key(c.FQN)] = without(ix.classes[key(c.FQN)], c)
	}
	for _, f := range old.Functions {
		ix.functions[key(f.FQN)] = without(ix.functions[key(f.FQN)], f)
	}
	ix.removeDeclarationCandidatesLocked(old)
}

func without[T comparable](list []T, x T) []T {
	out := list[:0]
	for _, v := range list {
		if v != x {
			out = append(out, v)
		}
	}
	return out
}

// pick returns the first candidate available at ver (or the first one).
func pick[T any](cands []T, avail func(T) Avail, ver phpversion.Version) (T, bool) {
	var zero T
	if len(cands) == 0 {
		return zero, false
	}
	if ver != 0 {
		for _, c := range cands {
			if avail(c).In(ver) {
				return c, true
			}
		}
	}
	return cands[0], true
}

// maxAliasHops bounds the class_alias() chain Class follows (an alias of an
// alias…; a cycle ends there too).
const maxAliasHops = 8

// Class returns the class-like with the given FQN available at ver (0 = any).
// A name declared by class_alias() resolves to the original class.
func (ix *Index) Class(fqn string, ver phpversion.Version) *Class {
	for hop := 0; hop <= maxAliasHops; hop++ {
		ix.readClass(fqn)
		k := key(fqn)
		if c := ix.declared(k, ver); c != nil {
			return c
		}
		if fqn = ix.aliasOf(k); fqn == "" {
			return nil
		}
	}
	return nil
}

// aliasOf returns the original class of a class_alias() alias, in this
// layer or a base ("" when the class key k is no alias).
func (ix *Index) aliasOf(k string) string {
	for l := ix; l != nil; l = l.base {
		locked := l.rlock()
		cands := l.aliases[k]
		l.runlock(locked)
		// The most recently added alias wins, as before. Keep every candidate so
		// suppressing or removing that declaration reveals its predecessor.
		for i := len(cands) - 1; i >= 0; i-- {
			a := cands[i]
			if !shadowedAbove(ix, l, a.file) && !ix.declarationShadowed(a.fallback) {
				return a.original
			}
		}
	}
	return ""
}

// declared is Class without aliases, for the class key k.
func (ix *Index) declared(k string, ver phpversion.Version) *Class {
	locked := ix.rlock()
	c, ok := pick(ix.classes[k], func(c *Class) Avail { return c.Avail }, ver)
	ix.runlock(locked)
	if ok {
		return c.at(ver)
	}
	if ix.base != nil {
		return ix.base.declared(k, ver)
	}
	return nil
}

// Function returns the function with the given FQN available at ver.
func (ix *Index) Function(fqn string, ver phpversion.Version) *Function {
	ix.readFunction(fqn)
	locked := ix.rlock()
	f, ok := pick(ix.functions[key(fqn)], func(f *Function) Avail { return f.Avail }, ver)
	ix.runlock(locked)
	if ok {
		// PHP cannot redeclare a built-in function: a source declaration of
		// a name the stubs know at this version is a polyfill (guarded by
		// function_exists), so the built-in is what runs.
		if ix.base != nil {
			if b := ix.builtinFunction(fqn, ver); b != nil {
				return b
			}
		}
		return f.at(ver)
	}
	if ix.base != nil {
		return ix.base.Function(fqn, ver)
	}
	return nil
}

// FunctionDecls returns every declaration of function fqn available at ver
// in the first layer declaring it (several when a project declares it
// twice, e.g. a real and a no-op version loaded conditionally); nil when
// a builtin of that name exists (see Function) or none is declared.
func (ix *Index) FunctionDecls(fqn string, ver phpversion.Version) []*Function {
	ix.readFunction(fqn)
	locked := ix.rlock()
	cands := ix.functions[key(fqn)]
	var out []*Function
	for _, f := range cands {
		if ver == 0 || f.Avail.In(ver) {
			out = append(out, f.at(ver))
		}
	}
	ix.runlock(locked)
	if len(cands) > 0 {
		if ix.base != nil && ix.builtinFunction(fqn, ver) != nil {
			return nil
		}
		return out
	}
	if ix.base != nil {
		return ix.base.FunctionDecls(fqn, ver)
	}
	return nil
}

// verKey identifies a version-resolved copy of a function or method.
type verKey struct {
	decl any // *Function or *Method
	ver  phpversion.Version
}

// verCopies caches the copies of declarations whose return type differs at
// a PHP version (see VerType): the same copy is returned for one
// declaration and version, so identity comparisons keep working. Only
// stub declarations carry version maps, so the cache stays small.
var verCopies sync.Map

// at returns f with Return resolved for ver (f itself when unchanged).
func (f *Function) at(ver phpversion.Version) *Function {
	if len(f.RetVer) == 0 && paramsUnchanged(f.Params, ver) {
		return f
	}
	r := returnAt(f.Return, f.RetVer, ver)
	if r == f.Return && paramsUnchanged(f.Params, ver) {
		return f
	}
	k := verKey{f, ver}
	if c, ok := verCopies.Load(k); ok {
		return c.(*Function)
	}
	cp := *f
	cp.Return, cp.RetVer, cp.Params = r, nil, paramsAt(f.Params, ver)
	cp.DocReturn = docAt(f.DocReturn, f.Return, r)
	c, _ := verCopies.LoadOrStore(k, &cp)
	return c.(*Function)
}

// Key names, lower case, the declaration m was taken from: its declaring
// class and its name there (the original name of a trait alias copy).
func (m *Method) Key() string {
	name := m.Name
	if m.Declared != "" {
		name = m.Declared
	}
	return strings.ToLower(m.Class + "::" + name)
}

// at returns m with Return resolved for ver (m itself when unchanged).
func (m *Method) at(ver phpversion.Version) *Method {
	if len(m.RetVer) == 0 && paramsUnchanged(m.Params, ver) {
		return m
	}
	r := returnAt(m.Return, m.RetVer, ver)
	if r == m.Return && paramsUnchanged(m.Params, ver) {
		return m
	}
	k := verKey{m, ver}
	if c, ok := verCopies.Load(k); ok {
		return c.(*Method)
	}
	cp := *m
	cp.Return, cp.RetVer, cp.Params = r, nil, paramsAt(m.Params, ver)
	cp.DocReturn = docAt(m.DocReturn, m.Return, r)
	c, _ := verCopies.LoadOrStore(k, &cp)
	return c.(*Method)
}

// docAt adds to the documented return type doc the members an older
// version's declared type old has beyond the newest one (newest): a doc
// `array` would otherwise hide `array_chunk()`'s pre-8.0 null.
func docAt(doc, newest, old string) string {
	if doc == "" {
		return doc
	}
	have := map[string]bool{}
	for _, a := range strings.Split(doc, "|") {
		have[strings.ToLower(a)] = true
	}
	for _, a := range strings.Split(newest, "|") {
		have[strings.ToLower(a)] = true
	}
	for _, a := range strings.Split(old, "|") {
		if !have[strings.ToLower(a)] {
			doc += "|" + a
			have[strings.ToLower(a)] = true
		}
	}
	return doc
}

// builtinFunction looks fqn up in the bottom layer (the embedded stubs),
// returning it only when available at ver.
func (ix *Index) builtinFunction(fqn string, ver phpversion.Version) *Function {
	b := ix.base
	for b.base != nil {
		b = b.base
	}
	defer b.runlock(b.rlock())
	for _, f := range b.functions[key(fqn)] {
		if ver == 0 || f.Avail.In(ver) { // strictly available: else the polyfill runs
			return f.at(ver)
		}
	}
	return nil
}

// Constant returns a global constant (exact case first, then case-insensitive
// for the namespace part).
func (ix *Index) Constant(fqn string, ver phpversion.Version) *Constant {
	ix.readConstant(fqn)
	fqn = strings.TrimPrefix(fqn, `\`)
	for l := ix; l != nil; l = l.base {
		locked := l.rlock()
		cands := l.constants[fqn]
		l.runlock(locked)
		var first *Constant
		for _, c := range cands {
			if shadowedAbove(ix, l, c.File) || ix.declarationShadowed(c.DeclarationFallback) {
				continue
			}
			if first == nil {
				first = c
			}
			if ver == 0 || c.Avail.In(ver) {
				return c
			}
		}
		if first != nil {
			return first // preserve permissive availability fallback for this layer
		}
	}
	return nil
}

// ResolveFunction resolves a call target: the namespaced candidate when it
// exists, else the global fallback (PHP runtime semantics).
func (ix *Index) ResolveFunction(fqn, fallback string, ver phpversion.Version) *Function {
	ix.readFunction(fqn)
	ix.readFunction(fallback)
	if f := ix.Function(fqn, ver); f != nil {
		return f
	}
	if fallback != "" {
		return ix.Function(fallback, ver)
	}
	return nil
}

// Ancestors returns the class, its parents, traits and interfaces
// (breadth-first, each once, cycle-safe). The class itself comes first.
// At most MaxAncestors are returned. The result is cached (callers must not
// modify it).
func (ix *Index) Ancestors(fqn string, ver phpversion.Version) []*Class {
	ix.readClass(fqn)
	return ix.ancestorEntry(fqn, ver).cls
}

// AncestorsComplete reports whether Ancestors(fqn, ver) lists every
// ancestor: false when the MaxAncestors cap cut it (a class implementing
// hundreds of interfaces), so callers that need the whole hierarchy can
// stay conservative.
func (ix *Index) AncestorsComplete(fqn string, ver phpversion.Version) bool {
	ix.readClass(fqn)
	return ix.ancestorEntry(fqn, ver).complete
}

func (ix *Index) ancestorEntry(fqn string, ver phpversion.Version) ancEntry {
	k := ancKey{key(fqn), ver}
	g := ix.generation()
	ix.ancMu.RLock()
	e, ok := ix.ancestors[k]
	ix.ancMu.RUnlock()
	if ok && e.gen == g {
		return e
	}
	out, complete := ix.computeAncestors(fqn, ver)
	e = ancEntry{gen: g, cls: out, complete: complete}
	ix.ancMu.Lock()
	if ix.ancestors == nil {
		ix.ancestors = map[ancKey]ancEntry{}
	}
	ix.ancestors[k] = e
	ix.ancMu.Unlock()
	return e
}

func (ix *Index) computeAncestors(fqn string, ver phpversion.Version) ([]*Class, bool) {
	var out []*Class
	seen := map[string]bool{}
	queue := []string{fqn}
	for len(queue) > 0 && len(out) < MaxAncestors {
		k := key(queue[0])
		queue = queue[1:]
		if seen[k] {
			continue
		}
		seen[k] = true
		c := ix.Class(k, ver)
		if c == nil {
			continue
		}
		out = append(out, c)
		queue = append(queue, c.Traits...)
		if c.Parent != "" {
			queue = append(queue, c.Parent)
		}
		queue = append(queue, c.Interfaces...)
	}
	// Cut when a class not yet listed remains to be visited.
	for _, q := range queue {
		if !seen[key(q)] && ix.Class(q, ver) != nil {
			return out, false
		}
	}
	return out, true
}

// ParentChain returns the parent classes (nearest first), cycle-safe.
func (ix *Index) ParentChain(fqn string, ver phpversion.Version) []*Class {
	ix.readClass(fqn)
	var out []*Class
	seen := map[string]bool{key(fqn): true}
	c := ix.Class(fqn, ver)
	for c != nil && c.Parent != "" && !seen[key(c.Parent)] && len(out) < MaxAncestors {
		seen[key(c.Parent)] = true
		c = ix.Class(c.Parent, ver)
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

// IsSubtype reports whether class `child` is, extends or implements `parent`.
func (ix *Index) IsSubtype(child, parent string, ver phpversion.Version) bool {
	ix.readClass(child)
	ix.readClass(parent)
	pk := key(parent)
	for _, c := range ix.Ancestors(child, ver) {
		if key(c.FQN) == pk {
			return true
		}
	}
	return false
}

// FindMethod looks a method up through the class, its traits, parents and
// interfaces. Returns nil when not found.
func (ix *Index) FindMethod(class, name string, ver phpversion.Version) *Method {
	ix.readClass(class)
	if len(class) > maxResolvedMethodKeyBytes || len(name) > maxResolvedMethodKeyBytes {
		return ix.resolveMethod(class, name, ver)
	}
	key := resolvedMethodKey{class: class, name: name, version: ver}
	generation := ix.generation()
	if ix.frozen.Load() {
		return ix.findFrozenMethod(key, generation)
	}
	ix.methodMu.RLock()
	cached, found := ix.methods[key]
	ix.methodMu.RUnlock()
	if found && cached.generation == generation {
		return cached.method
	}
	method := ix.resolveMethod(class, name, ver)
	ix.methodMu.Lock()
	// A concurrent writer may have invalidated this lookup while it resolved.
	if ix.generation() == generation {
		// The bound keeps a long-lived editor index small (about 12 MB
		// full with names of usual length; keys may be longer, see
		// maxResolvedMethodKeyBytes). At 4096 entries, the summaries after an edit to laravel's
		// Eloquent Model emptied it over a thousand times.
		if ix.methods == nil || ix.methodGeneration != generation || len(ix.methods) >= maxResolvedMethods {
			ix.methods = make(map[resolvedMethodKey]resolvedMethodEntry)
			ix.methodGeneration = generation
		}
		// Lookup names may be slices of an editor buffer; retain only their bytes.
		key.class, key.name = strings.Clone(class), strings.Clone(name)
		ix.methods[key] = resolvedMethodEntry{generation: generation, method: method}
	}
	ix.methodMu.Unlock()
	return method
}

// Memo returns the value cached under key for this index, computing it with
// fn on first use. It serves queries derived from declarations alone that
// many files of a run ask in turn, such as the methods of a class's
// descendants. Only a frozen index keeps values (for as long as no base layer
// changes); otherwise, and on a nil index, fn runs on every call, so an editor index never holds
// on to answers its next edit makes stale. fn may run more than once when
// files ask concurrently: it must be a pure function of the index, and its
// value is shared, so callers must not modify it. Keys must be comparable;
// callers use a key type of their own so that they never collide.
func (ix *Index) Memo(key any, fn func() any) any {
	if ix == nil || !ix.frozen.Load() {
		return fn()
	}
	generation := ix.generation()
	if cached, found := ix.memo.Load(key); found && cached.(memoEntry).generation == generation {
		return cached.(memoEntry).value
	}
	value := fn()
	ix.memo.Store(key, memoEntry{generation: generation, value: value})
	return value
}

type memoEntry struct {
	generation uint64
	value      any
}

// frozenMethodCache holds the methods a frozen index resolved while every
// layer was at generation.
type frozenMethodCache struct {
	generation uint64
	methods    readmap.Map[resolvedMethodKey, *Method]
}

// findFrozenMethod is FindMethod on a frozen index. Its cache is never
// bounded: a frozen index serves a single run, whose lookups would otherwise
// keep evicting each other. It keeps every answer, a method the class
// declares itself included: a run asks for the same few thousand methods
// tens of times each, and the read map serves a repeated lookup without the
// lock its first one takes. A base layer may still change; the cache then
// starts over for the new generation.
func (ix *Index) findFrozenMethod(key resolvedMethodKey, generation uint64) *Method {
	cache := ix.frozenMethods.Load()
	if cache == nil || cache.generation < generation {
		// When another lookup swaps first, its cache is the one to use.
		ix.frozenMethods.CompareAndSwap(cache, &frozenMethodCache{generation: generation})
		cache = ix.frozenMethods.Load()
	}
	if cache.generation != generation {
		// A base layer changed while this lookup ran: its answer is not kept.
		return ix.resolveMethod(key.class, key.name, key.version)
	}
	if method, found := cache.methods.Load(key); found {
		return method
	}
	method := ix.resolveMethod(key.class, key.name, key.version)
	// An answer that a base layer change may have mixed into is not kept.
	if ix.generation() == generation {
		// Lookup names may be slices of an editor buffer; retain only their bytes.
		key.class, key.name = strings.Clone(key.class), strings.Clone(key.name)
		cache.methods.Store(key, method)
	}
	return method
}

func (ix *Index) resolveMethod(class, name string, ver phpversion.Version) *Method {
	// Not names.Fold: method names would compete with class names for the
	// bounded fold cache, and FindMethod already keeps the lookups.
	lname := strings.ToLower(name)
	if c := ix.Class(class, ver); c != nil {
		if ver != 0 && !c.Avail.In(ver) {
			return nil
		}
		if m := c.Methods[lname]; m != nil && !m.Magic && (ver == 0 || m.Avail.In(ver)) {
			return m.at(ver)
		}
	}
	return ix.findComposedMethod(class, lname, ver)
}

func (ix *Index) findComposedMethod(class, name string, ver phpversion.Version) *Method {
	lookup := methodLookup{ix: ix, ver: ver}
	m, conflict := lookup.find(class, name, true)
	if conflict {
		return nil
	}
	if m == nil {
		m = lookup.magic
	}
	if m != nil {
		return m.at(ver)
	}
	return nil
}

// FindProperty looks a property up through the class hierarchy.
func (ix *Index) FindProperty(class, name string, ver phpversion.Version) *Property {
	ix.readClass(class)
	for _, c := range ix.Ancestors(class, ver) {
		if c.Kind == syntax.KindTrait && key(c.FQN) != key(class) {
			l := propertyLookup{ix: ix, ver: ver}
			return l.find(class, name, "")
		}
		if p := c.Props[name]; p != nil {
			return p
		}
	}
	return nil
}

// FindConst looks a class constant (or enum case) up through declarations,
// traits, parents and interfaces, in that order. Imported trait constants
// carry TypeClass on transient copies. Ambiguous trait composition returns nil.
func (ix *Index) FindConst(class, name string, ver phpversion.Version) *ClassConst {
	ix.readClass(class)
	if c := ix.Class(class, ver); c != nil {
		if k := c.Consts[name]; k != nil {
			return k
		}
	}
	l := constantLookup{ix: ix, ver: ver}
	k, _ := l.find(class, name, "")
	return k
}

// Children returns the FQNs of classes directly extending/implementing fqn
// (project symbols only), sorted.
func (ix *Index) Children(fqn string) []string {
	ix.readOther(readExtending, key(fqn))
	return ix.table(&ix.children, ix.buildChildren)[key(fqn)]
}

// HasSelfOut reports whether a class of the project documents the receiver's
// type after a call of a method named name (see Method.SelfOut).
func (ix *Index) HasSelfOut(name string) bool {
	ix.readOther(readSelfOut, key(name))
	return len(ix.table(&ix.selfOut, ix.buildSelfOut)[key(name)]) > 0
}

func (ix *Index) buildSelfOut() map[string][]string {
	out := map[string][]string{}
	for _, cs := range ix.classes {
		for _, c := range cs {
			for name, m := range c.Methods {
				if m.SelfOut != "" {
					out[key(name)] = append(out[key(name)], c.FQN)
				}
			}
		}
	}
	return out
}

func (ix *Index) buildChildren() map[string][]string {
	children := map[string][]string{}
	for _, cs := range ix.classes {
		for _, c := range cs {
			if c.Parent != "" {
				children[key(c.Parent)] = append(children[key(c.Parent)], c.FQN)
			}
			for _, i := range c.Interfaces {
				children[key(i)] = append(children[key(i)], c.FQN)
			}
		}
	}
	// Sorted, so walks that stop at the first match read the same
	// classes on every run.
	for _, list := range children {
		slices.Sort(list)
	}
	return children
}

// table returns the lookup table at p, built by build under the write lock
// the first time after a change of the index. Readers share it: they must
// not modify it. A frozen index reads it without taking the read lock.
func (ix *Index) table(p *atomic.Pointer[map[string][]string], build func() map[string][]string) map[string][]string {
	if ix.frozen.Load() {
		if t := p.Load(); t != nil {
			return *t
		}
	} else {
		ix.mu.RLock()
		t := p.Load()
		ix.mu.RUnlock()
		if t != nil {
			return *t
		}
	}
	ix.mu.Lock()
	defer ix.mu.Unlock()
	// Another reader may have built it while this one waited.
	t := p.Load()
	if t == nil {
		built := build()
		t = &built
		p.Store(t)
	}
	return *t
}

// dropTables runs under the index write lock, after a change.
func (ix *Index) dropTables() {
	ix.children.Store(nil)
	ix.selfOut.Store(nil)
	ix.users.Store(nil)
	ix.aliasedBy.Store(nil)
	ix.restsOnFunction.Store(nil)
	ix.restsOnClass.Store(nil)
}

// Stats returns symbol counts (project layer only).
func (ix *Index) Stats() (files, classes, functions, constants int) {
	defer ix.runlock(ix.rlock())
	for _, cs := range ix.classes {
		classes += len(cs)
	}
	for _, fs := range ix.functions {
		functions += len(fs)
	}
	for _, cs := range ix.constants {
		constants += len(cs)
	}
	return len(ix.files), classes, functions, constants
}

// InferredOnDeclared reports whether the inferred returns of fs rest on a
// function the index declares (see FileSymbols.ReturnDeps): DropStaleInferred
// drops them.
func (ix *Index) InferredOnDeclared(fs *FileSymbols) bool {
	return ix.inferredOnDeclared(fs, "")
}

// inferredOnDeclared is InferredOnDeclared counting no function the file
// at except declares.
func (ix *Index) inferredOnDeclared(fs *FileSymbols, except string) bool {
	defer ix.runlock(ix.rlock())
	for _, d := range fs.ReturnDeps {
		if slices.ContainsFunc(ix.functions[key(d)], func(f *Function) bool { return except == "" || f.File != except }) {
			return true
		}
	}
	return false
}

// Settle applies to fs, declarations not added, what adding them in place
// of the entry of their path would apply to them: inferred returns resting
// on a function the index declares in another file are dropped (see
// DropStaleInferredReplacing), and the type aliases its classes import
// linked.
func (ix *Index) Settle(fs *FileSymbols) {
	ix.DropStaleInferredReplacing(fs)
	ix.linkAliases(fs)
}

// DropStaleInferred clears the body-inferred return types of fs when the
// index declares one of its ReturnDeps (a namespaced function the inference
// took for the global one). Call it before fs is shared with readers.
func (ix *Index) DropStaleInferred(fs *FileSymbols) {
	ix.dropStaleInferred(fs, "")
}

// DropStaleInferredReplacing is DropStaleInferred for fs about to replace
// the entry of its path: the functions that entry declares, which fs may
// declare no more, count not.
func (ix *Index) DropStaleInferredReplacing(fs *FileSymbols) {
	ix.dropStaleInferred(fs, fs.Path)
}

// dropStaleInferred is DropStaleInferred counting no function the file at
// except declares.
func (ix *Index) dropStaleInferred(fs *FileSymbols, except string) {
	if !ix.inferredOnDeclared(fs, except) {
		return
	}
	for _, f := range fs.Functions {
		f.Inferred = ""
	}
	for _, c := range fs.Classes {
		for _, m := range c.Methods {
			m.Inferred = ""
		}
		for _, p := range c.Props {
			p.Inferred = ""
		}
	}
}

func paramsUnchanged(ps []Param, ver phpversion.Version) bool {
	if ver == 0 {
		ver = phpversion.Max
	}
	for _, p := range ps {
		if !p.Avail.In(ver) || p.TypeVer != "" {
			return false
		}
	}
	return true
}

func paramsAt(ps []Param, ver phpversion.Version) []Param {
	if paramsUnchanged(ps, ver) {
		return ps
	}
	out := make([]Param, 0, len(ps))
	if ver == 0 {
		ver = phpversion.Max
	}
	for _, p := range ps {
		if p.Avail.In(ver) {
			p.Type = returnAt(p.Type, decodeVerTypes(p.TypeVer), ver)
			out = append(out, p)
		}
	}
	return out
}

func (m *Method) available(ver phpversion.Version) *Method {
	if ver == 0 || m.Avail.In(ver) {
		return m
	}
	for i := len(m.Variants) - 1; i >= 0; i-- {
		if candidate := m.Variants[i]; candidate.Avail.In(ver) {
			return candidate
		}
	}
	return nil
}

func (c *Class) at(ver phpversion.Version) *Class {
	if ver == 0 {
		return c
	}
	for _, v := range c.InterfacesVer {
		if ver >= v.Until {
			continue
		}
		k := verKey{c, ver}
		if old, ok := verCopies.Load(k); ok {
			return old.(*Class)
		}
		cp := *c
		cp.Interfaces, cp.InterfacesVer = v.Interfaces, nil
		old, _ := verCopies.LoadOrStore(k, &cp)
		return old.(*Class)
	}
	return c
}
