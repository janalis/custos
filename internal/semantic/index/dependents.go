package index

import (
	"maps"
	"slices"
	"strconv"
)

// Dependents returns, sorted, the paths of the files of this index and its
// bases, other than the one changed, whose settled symbols rest on what
// changed from before to after (either nil for a file added or removed):
// inferred returns resting on a function one of them declares and the
// other not (see ReturnDeps), or type aliases imported from a class whose
// aliases differ (see TypeImports), directly, through class_alias names or
// through the imports of other classes. Adding or removing a file settles
// its own symbols only: these are to be extracted and added again.
func (ix *Index) Dependents(before, after *FileSymbols) []string {
	functions := map[string]bool{}
	was, is := declared(before), declared(after)
	for k := range was {
		if !is[k] {
			functions[k] = true
		}
	}
	for k := range is {
		if !was[k] {
			functions[k] = true
		}
	}
	classes := map[string]bool{}
	old, now := aliases(before), aliases(after)
	// A class declared or no more, with aliases or none, changes what an
	// import from its name resolves to (a declaration hides an alias).
	for k, a := range old {
		if b, ok := now[k]; !ok || !maps.Equal(a, b) {
			classes[k] = true
		}
	}
	for k, a := range now {
		if b, ok := old[k]; !ok || !maps.Equal(a, b) {
			classes[k] = true
		}
	}
	// An alias named for another class now: imports from it link to that.
	wasNamed, isNamed := named(before), named(after)
	for k, o := range wasNamed {
		if isNamed[k] != o {
			classes[k] = true
		}
	}
	for k, o := range isNamed {
		if wasNamed[k] != o {
			classes[k] = true
		}
	}
	if len(functions) == 0 && len(classes) == 0 {
		return nil
	}
	changed := ""
	if after != nil {
		changed = after.Path
	} else if before != nil {
		changed = before.Path
	}
	out := map[string]bool{}
	// Imports name a class or an alias of it: the aliases of a class changed
	// are changed too. A file importing from one changed: its classes, and
	// the aliases naming them, are changed in turn (an alias imported from
	// one of them links through the change). Inferred returns are no part of
	// what an import links to.
	queue := slices.Collect(maps.Keys(classes))
	mark := func(k string) {
		if !classes[k] {
			classes[k] = true
			queue = append(queue, k)
		}
	}
	chained := map[string]bool{}
	found := func(fn bool, k string) {
		for _, path := range ix.resting(fn, k, changed) {
			out[path] = true
			// Found by a function first, a file's classes are chained once
			// it is found importing from a class changed.
			if fn || chained[path] {
				continue
			}
			chained[path] = true
			if fs := ix.Symbols(path); fs != nil {
				for _, c := range fs.Classes {
					mark(key(c.FQN))
				}
			}
		}
	}
	for k := range functions {
		found(true, k)
	}
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		for _, alias := range ix.aliasesOf(k) {
			mark(alias)
		}
		found(false, k)
	}
	return slices.Sorted(maps.Keys(out))
}

// resting returns the paths of the files of this index and its bases that
// rest on the function (fn) or class of key k (see buildRestsOn), as the
// layer that holds each one shows it, but changed.
func (ix *Index) resting(fn bool, k, changed string) []string {
	var out []string
	for layer := ix; layer != nil; layer = layer.base {
		p, build := &layer.restsOnClass, layer.buildRestsOnClass
		if fn {
			p, build = &layer.restsOnFunction, layer.buildRestsOnFunction
		}
		for _, path := range layer.table(p, build)[k] {
			// Checked with no layer held: lookups lock the layers top down.
			if path != changed && !ix.shadows(layer, path) {
				out = append(out, path)
			}
		}
	}
	return out
}

// buildRestsOnFunction maps the key of each function inferred returns rest
// on (see ReturnDeps) to the paths of the files whose returns do.
func (ix *Index) buildRestsOnFunction() map[string][]string {
	out := map[string][]string{}
	for path, fs := range ix.files {
		for _, d := range fs.ReturnDeps {
			k := key(d)
			if list := out[k]; len(list) == 0 || list[len(list)-1] != path {
				out[k] = append(list, path)
			}
		}
	}
	return out
}

// buildRestsOnClass maps the key of each class type aliases are imported
// from (see TypeImports) to the paths of the files importing them.
func (ix *Index) buildRestsOnClass() map[string][]string {
	out := map[string][]string{}
	for path, fs := range ix.files {
		for _, c := range fs.Classes {
			for _, imp := range c.TypeImports {
				k := key(imp.From)
				if list := out[k]; len(list) == 0 || list[len(list)-1] != path {
					out[k] = append(list, path)
				}
			}
		}
	}
	return out
}

// aliasesOf returns the keys of the aliases class_alias gives the class
// of key k, in this index and its bases.
func (ix *Index) aliasesOf(k string) []string {
	var out []string
	for layer := ix; layer != nil; layer = layer.base {
		for _, alias := range layer.table(&layer.aliasedBy, layer.buildAliasedBy)[k] {
			out = append(out, key(alias))
		}
	}
	return out
}

// declared returns the keys of the functions fs declares.
func declared(fs *FileSymbols) map[string]bool {
	out := map[string]bool{}
	if fs != nil {
		for _, f := range fs.Functions {
			out[key(f.FQN)] = true
		}
	}
	return out
}

// aliases returns, by key of each class of fs, the type aliases its
// declarations (several in one file, conditional) declare and import
// (where from), each one's prefixed with its position: what an alias
// imported from it is linked to.
func aliases(fs *FileSymbols) map[string]map[string]string {
	out := map[string]map[string]string{}
	if fs != nil {
		seen := map[string]int{}
		for _, c := range fs.Classes {
			k := key(c.FQN)
			n := strconv.Itoa(seen[k])
			seen[k]++
			a := out[k]
			if a == nil {
				a = make(map[string]string, len(c.TypeAliases)+len(c.TypeImports))
				out[k] = a
			}
			for name, def := range c.TypeAliases {
				a[n+"="+name] = def
			}
			for name, im := range c.TypeImports {
				a[n+"<"+name] = key(im.From) + "::" + im.Name
			}
		}
	}
	return out
}

// shadows reports whether a layer from ix down to, but not including,
// below holds path, whose entry in below it then hides.
func (ix *Index) shadows(below *Index, path string) bool {
	for layer := ix; layer != below; layer = layer.base {
		locked := layer.rlock()
		_, ok := layer.files[path]
		layer.runlock(locked)
		if ok {
			return true
		}
	}
	return false
}

// named returns, by alias key, the keys of the classes the class_alias
// calls of fs (nil for none) name for it, in order.
func named(fs *FileSymbols) map[string]string {
	out := map[string]string{}
	if fs != nil {
		for _, a := range fs.ClassAliases {
			out[key(a[0])] += key(a[1]) + ";"
		}
	}
	return out
}
