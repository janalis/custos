package index

import (
	"maps"
	"slices"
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
	// Imports name a class or an alias of it: the aliases of the classes
	// changed are changed too.
	targets := ix.aliasTargets(len(classes) > 0)
	widen(classes, targets)
	var out, importers []string
	held := map[string]*FileSymbols{}
	for layer := ix; layer != nil; layer = layer.base {
		var found, importing []string
		locked := layer.rlock()
		for path, fs := range layer.files {
			switch {
			case path == changed:
			case rests(fs, functions, classes):
				found = append(found, path)
				hold(held, path, fs)
			case len(classes) > 0 && imports(fs):
				importing = append(importing, path)
				hold(held, path, fs)
			}
		}
		layer.runlock(locked)
		// Checked with no layer held: lookups lock the layers top down.
		for _, path := range found {
			if !ix.shadows(layer, path) {
				out = append(out, path)
			}
		}
		for _, path := range importing {
			if !ix.shadows(layer, path) {
				importers = append(importers, path)
			}
		}
	}
	// An alias imported from a class importing it from one changed is
	// linked through both: the classes of a file resting on one changed are
	// changed in turn.
	for _, path := range out {
		mark(held[path], classes, targets)
	}
	for grew := true; grew; {
		grew = false
		rest := importers[:0]
		for _, path := range importers {
			if fs := held[path]; rests(fs, nil, classes) {
				out = append(out, path)
				mark(fs, classes, targets)
				grew = true
			} else {
				rest = append(rest, path)
			}
		}
		importers = rest
	}
	slices.Sort(out)
	return out
}

// rests reports whether fs's settled symbols rest on one of the functions
// or classes marked changed.
func rests(fs *FileSymbols, functions, classes map[string]bool) bool {
	for _, d := range fs.ReturnDeps {
		if functions[key(d)] {
			return true
		}
	}
	for _, c := range fs.Classes {
		for _, imp := range c.TypeImports {
			if classes[key(imp.From)] {
				return true
			}
		}
	}
	return false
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

// aliases returns, by key of each class of fs, the type aliases it
// declares and imports (where from): what an alias imported from it is
// linked to.
func aliases(fs *FileSymbols) map[string]map[string]string {
	out := map[string]map[string]string{}
	if fs != nil {
		for _, c := range fs.Classes {
			a := make(map[string]string, len(c.TypeAliases)+len(c.TypeImports))
			for name, def := range c.TypeAliases {
				a["="+name] = def
			}
			for name, im := range c.TypeImports {
				a["<"+name] = key(im.From) + "::" + im.Name
			}
			out[key(c.FQN)] = a
		}
	}
	return out
}

// hold records fs as the file at path the scan reads, unless a layer above,
// scanned first, gave one: that one hides it.
func hold(held map[string]*FileSymbols, path string, fs *FileSymbols) {
	if _, ok := held[path]; !ok {
		held[path] = fs
	}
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

// imports reports whether a class of fs imports type aliases.
func imports(fs *FileSymbols) bool {
	for _, c := range fs.Classes {
		if len(c.TypeImports) > 0 {
			return true
		}
	}
	return false
}

// mark adds the classes of fs to classes, and the aliases naming them.
func mark(fs *FileSymbols, classes map[string]bool, targets map[string][]string) {
	for _, c := range fs.Classes {
		classes[key(c.FQN)] = true
	}
	widen(classes, targets)
}

// named returns, by alias key, the key of the class each class_alias call
// of fs (nil for none) names.
func named(fs *FileSymbols) map[string]string {
	out := map[string]string{}
	if fs != nil {
		for _, a := range fs.ClassAliases {
			out[key(a[0])] = key(a[1])
		}
	}
	return out
}

// aliasTargets returns, when wanted, the keys of the classes each alias of
// the index and its bases may name, by alias key.
func (ix *Index) aliasTargets(wanted bool) map[string][]string {
	out := map[string][]string{}
	for layer := ix; wanted && layer != nil; layer = layer.base {
		locked := layer.rlock()
		for k, list := range layer.aliases {
			for _, a := range list {
				out[k] = append(out[k], key(a.original))
			}
		}
		layer.runlock(locked)
	}
	return out
}

// widen adds to classes the aliases naming one of them, and those naming
// these in turn.
func widen(classes map[string]bool, targets map[string][]string) {
	for grew := true; grew; {
		grew = false
		for alias, originals := range targets {
			if !classes[alias] && slices.ContainsFunc(originals, func(o string) bool { return classes[o] }) {
				classes[alias] = true
				grew = true
			}
		}
	}
}
