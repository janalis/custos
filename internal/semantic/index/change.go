package index

import (
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Change is what a change of one file's declarations may make lookups
// answer differently: the read keys (see Reads) whose answers it may
// change, or all of them.
type Change struct {
	all  bool
	keys map[ReadKey]struct{}
}

// All reports whether the change may reach any lookup.
func (c *Change) All() bool { return c.all }

// Holds reports whether a lookup that recorded key k may answer
// differently.
func (c *Change) Holds(k ReadKey) bool {
	if c.all {
		return true
	}
	_, ok := c.keys[k]
	return ok
}

// Keys returns the keys of a change that is not All, sorted.
func (c *Change) Keys() []ReadKey {
	out := make([]ReadKey, 0, len(c.keys))
	for k := range c.keys {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b ReadKey) int {
		if a.Kind != b.Kind {
			return int(a.Kind) - int(b.Kind)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

func (c *Change) add(kind byte, name string) { c.keys[ReadKey{kind, name}] = struct{}{} }

// Union returns a change holding the keys of c and o: lookups either may
// make answer differently.
func (c *Change) Union(o *Change) *Change {
	out := &Change{all: c.all || o.all, keys: make(map[ReadKey]struct{}, len(c.keys)+len(o.keys))}
	maps.Copy(out.keys, c.keys)
	maps.Copy(out.keys, o.keys)
	return out
}

// Change returns what replacing before, the declarations of a file, by
// after (which ix holds now) may make lookups answer differently:
//   - each class-like, function and constant declared differently, a
//     class-like with every class-like inheriting from it (extending,
//     implementing, using it as a trait, naming it as a mixin or importing
//     its type aliases), since a lookup records only the class it names;
//   - the names class_alias() gives them, and those the file gives;
//   - the questions about classes extending one a changed class inherits
//     from, about methods documenting their receiver type, and about the
//     global variables files bind.
//
// Any other declaration of the file that differs (autoloaders, dynamic
// aliases) makes it All.
func (ix *Index) Change(before, after *FileSymbols) *Change {
	c := &Change{keys: map[ReadKey]struct{}{}}
	ix.change(c, before, after, ix.newHierarchy())
	return c
}

// Changes is Change from each of befores (earlier declarations of the
// file) to after, in one: lookups any of them may make answer differently.
func (ix *Index) Changes(befores []*FileSymbols, after *FileSymbols) *Change {
	h := ix.newHierarchy()
	c := &Change{keys: map[ReadKey]struct{}{}}
	for _, before := range befores {
		ix.change(c, before, after, h)
	}
	return c
}

// hierarchy answers, for the changes of one call, which class-likes
// inherit from one: every class of the index is walked once, the first
// time it is asked, and each answer kept.
type hierarchy struct {
	ix         *Index
	inheritors map[string][]string
	inheriting map[string][]string
}

func (ix *Index) newHierarchy() *hierarchy {
	return &hierarchy{ix: &Index{store: ix.store}, inheriting: map[string][]string{}}
}

// of returns k with the keys inheriting from it (see Index.inheriting).
func (h *hierarchy) of(k string) []string {
	if names, ok := h.inheriting[k]; ok {
		return names
	}
	if h.inheritors == nil {
		h.inheritors = h.ix.inheritors()
	}
	names := h.ix.inheriting(k, h.inheritors)
	h.inheriting[k] = names
	return names
}

// change adds to c what Change(before, after) holds, which classes
// inherit from one told by h.
func (ix *Index) change(c *Change, before, after *FileSymbols, h *hierarchy) {
	if before == nil || after == nil || otherDeclarations(before) != otherDeclarations(after) || !sameFallbacks(before, after) {
		c.all = true
		return
	}
	changed := map[string][2][]*Class{}
	for side, fs := range []*FileSymbols{before, after} {
		for _, cl := range fs.Classes {
			k := key(cl.FQN)
			v := changed[k]
			v[side] = append(v[side], cl)
			changed[k] = v
		}
	}
	plain := &Index{store: ix.store}
	for k, v := range changed {
		if fingerprintClasses(v[0]) == fingerprintClasses(v[1]) {
			continue
		}
		present := !samePresence(v[0], v[1], func(cl *Class) Avail { return cl.Avail })
		if present {
			c.add(readClassPresence, k)
		}
		for _, name := range h.of(k) {
			c.add(readClass, name)
		}
		// The classes extending another change when a class appears,
		// disappears or inherits from others: the questions about the
		// classes it inherits from, before and after, then answer
		// differently.
		hierarchy := present || !sameInheritance(v[0], v[1])
		for _, versions := range v {
			for _, cl := range versions {
				if hierarchy {
					for _, a := range plain.ancestorNames(cl) {
						c.add(readExtending, a)
					}
				}
				for name, m := range cl.Methods {
					if m.SelfOut != "" {
						c.add(readSelfOut, key(name))
					}
				}
			}
		}
	}
	for _, fs := range []*FileSymbols{before, after} {
		for _, a := range fs.ClassAliases {
			if !slices.Contains(before.ClassAliases, a) || !slices.Contains(after.ClassAliases, a) {
				// The alias, and the classes inheriting from it by that
				// name, now resolve elsewhere.
				for _, name := range h.of(key(a[0])) {
					c.add(readClass, name)
				}
				// The classes extending the original and its ancestors
				// gain or lose those inheriting through the alias.
				c.add(readExtending, key(a[1]))
				for _, original := range plain.declarations(key(a[1])) {
					for _, name := range plain.ancestorNames(original) {
						c.add(readExtending, name)
					}
				}
			}
		}
	}
	diffNamed(c, readFunction, before.Functions, after.Functions, func(f *Function) string { return key(f.FQN) }, func(f *Function) *FileSymbols { return &FileSymbols{Functions: []*Function{f}} })
	functions := map[string][2][]*Function{}
	for side, fs := range []*FileSymbols{before, after} {
		for _, f := range fs.Functions {
			v := functions[key(f.FQN)]
			v[side] = append(v[side], f)
			functions[key(f.FQN)] = v
		}
	}
	for k, v := range functions {
		if !samePresence(v[0], v[1], func(f *Function) Avail { return f.Avail }) {
			c.add(readFunctionPresence, k)
			// A namespaced class_alias() or define() function turns the
			// calls of that namespace into plain calls (see
			// DeclarationFallback): aliases and constants of other files
			// appear or go.
			if short := k[strings.LastIndexByte(k, '\\')+1:]; short == "class_alias" || short == "define" {
				c.all = true
				return
			}
		}
	}
	diffNamed(c, readConstant, before.Constants, after.Constants, func(k *Constant) string { return constantKey(k.FQN) }, func(k *Constant) *FileSymbols { return &FileSymbols{Constants: []*Constant{k}} })
	if !sameSet(before.Globals, after.Globals) {
		elsewhere := plain.globalsElsewhere(after.Path)
		if !sameSet(union(elsewhere, before.Globals), union(elsewhere, after.Globals)) {
			c.add(readGlobals, "")
		}
	}
}

// samePresence reports whether a and b declare the same number of
// declarations, available alike.
func samePresence[T any](a, b []T, avail func(T) Avail) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !reflect.DeepEqual(avail(a[i]), avail(b[i])) {
			return false
		}
	}
	return true
}

// sameInheritance reports whether the declarations a and b of one class
// inherit from the same class-likes, the same way each. The questions about
// the classes extending one read some ways only (parents and interfaces);
// comparing every way is a superset.
func sameInheritance(a, b []*Class) bool {
	ways := func(cl *Class) [][]string {
		var versioned, imports []string
		for _, v := range cl.InterfacesVer {
			versioned = append(versioned, v.Interfaces...)
		}
		for _, im := range cl.TypeImports {
			imports = append(imports, im.From)
		}
		return [][]string{{cl.Parent}, cl.Interfaces, versioned, cl.Traits, cl.Mixins, imports}
	}
	for i := range a {
		wa, wb := ways(a[i]), ways(b[i])
		for w := range wa {
			if !sameSet(wa[w], wb[w]) {
				return false
			}
		}
	}
	return true
}

// globalsElsewhere returns the global variables the files of the index but
// path bind, with those of its base layers.
func (ix *Index) globalsElsewhere(path string) []string {
	var out []string
	if ix.base != nil {
		for name := range ix.base.GlobalNames() {
			out = append(out, name)
		}
	}
	defer ix.runlock(ix.rlock())
	for p, fs := range ix.files {
		if p != path {
			out = append(out, fs.Globals...)
		}
	}
	return out
}

func union(a, b []string) []string { return slices.Concat(a, b) }

// sameFallbacks reports whether every alias a and b both give has the same
// fallback in both: one that changes changes whether the alias exists
// (see DeclarationFallback), which Change does not tell.
func sameFallbacks(a, b *FileSymbols) bool {
	fallbacks := func(fs *FileSymbols) map[[2]string]string {
		out := map[[2]string]string{}
		for i, alias := range fs.ClassAliases {
			out[alias] = fs.ClassAliasFallbacks[i]
		}
		return out
	}
	fa, fb := fallbacks(a), fallbacks(b)
	for alias, f := range fa {
		if g, ok := fb[alias]; ok && g != f {
			return false
		}
	}
	return true
}

// otherDeclarations fingerprints what Change does not map to read keys.
func otherDeclarations(fs *FileSymbols) [32]byte {
	x := *fs
	x.Path, x.Digest = "", 0
	x.Classes, x.Functions, x.Constants, x.Globals = nil, nil, nil, nil
	// Change compares the aliases and their fallbacks itself.
	x.ClassAliases, x.ClassAliasFallbacks = nil, nil
	// The return dependencies only decide, when the file is added, whether
	// its inferred returns stay: the declarations then differ.
	x.ReturnDeps = nil
	return Fingerprint(&x)
}

func fingerprintClasses(cs []*Class) [32]byte {
	return Fingerprint(&FileSymbols{Classes: cs})
}

// diffNamed adds kind keys for the declarations of a and b, by name, whose
// fingerprints differ.
func diffNamed[T any](c *Change, kind byte, a, b []T, name func(T) string, wrap func(T) *FileSymbols) {
	prints := func(list []T) map[string][][32]byte {
		out := map[string][][32]byte{}
		for _, d := range list {
			out[name(d)] = append(out[name(d)], Fingerprint(wrap(d)))
		}
		return out
	}
	pa, pb := prints(a), prints(b)
	for _, m := range []map[string][][32]byte{pa, pb} {
		for n := range m {
			if !slices.Equal(pa[n], pb[n]) {
				c.add(kind, n)
			}
		}
	}
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(slices.Compact(a), slices.Compact(b))
}

// inheritors maps each class-like key to the class-likes of this layer that
// read it when their ancestors or members are looked up: extending,
// implementing (in any version), using it as a trait, naming it as a mixin
// or importing its type aliases.
func (ix *Index) inheritors() map[string][]string {
	out := map[string][]string{}
	defer ix.runlock(ix.rlock())
	for k, cs := range ix.classes {
		for _, cl := range cs {
			for _, n := range inheritedNames(cl) {
				out[key(n)] = append(out[key(n)], k)
			}
		}
	}
	return out
}

// inheritedNames lists the class-likes cl reads its ancestors and members
// from.
func inheritedNames(cl *Class) []string {
	names := slices.Concat(cl.Interfaces, cl.Traits, cl.Mixins)
	if cl.Parent != "" {
		names = append(names, cl.Parent)
	}
	for _, v := range cl.InterfacesVer {
		names = append(names, v.Interfaces...)
	}
	for _, im := range cl.TypeImports {
		names = append(names, im.From)
	}
	return names
}

// inheriting returns k with the keys reaching it through inheritors and
// the names class_alias() gives any of them.
func (ix *Index) inheriting(k string, inheritors map[string][]string) []string {
	seen := map[string]bool{k: true}
	out := []string{k}
	for queue := []string{k}; len(queue) > 0; queue = queue[1:] {
		next := slices.Clone(inheritors[queue[0]])
		for _, alias := range ix.AliasesOf(queue[0]) {
			next = append(next, key(alias))
		}
		for _, d := range next {
			if !seen[d] {
				seen[d] = true
				out = append(out, d)
				queue = append(queue, d)
			}
		}
	}
	return out
}

// declarations returns every declaration of the class-like k, those of the
// class a name class_alias() gives resolves to when it has none: the
// questions about the classes extending one walk all of them.
func (ix *Index) declarations(k string) []*Class {
	if decls := ix.ClassDecls(k, 0); len(decls) > 0 {
		return decls
	}
	if c := ix.Class(k, 0); c != nil {
		return ix.ClassDecls(c.FQN, 0)
	}
	return nil
}

// ancestorNames returns the keys of the class-likes cl reads, directly or
// through others the index declares.
func (ix *Index) ancestorNames(cl *Class) []string {
	seen := map[string]bool{key(cl.FQN): true}
	var out []string
	queue := inheritedNames(cl)
	for ; len(queue) > 0; queue = queue[1:] {
		k := key(queue[0])
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
		for _, a := range ix.declarations(k) {
			// A name class_alias() gives resolves to another class.
			if resolved := key(a.FQN); !seen[resolved] {
				seen[resolved] = true
				out = append(out, resolved)
			}
			queue = append(queue, inheritedNames(a)...)
		}
	}
	return out
}
