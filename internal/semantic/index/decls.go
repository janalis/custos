package index

import phpversion "github.com/janalis/custos/internal/php/version"

// ClassDecls returns every declaration of the class-like fqn (matched
// case-insensitively) available at ver (0 = any), across all layers. A file
// indexed in an upper layer shadows the same file path in lower layers, so a
// file re-indexed on top of the project index is not counted twice.
func (ix *Index) ClassDecls(fqn string, ver phpversion.Version) []*Class {
	ix.readClass(fqn)
	var out []*Class
	k := key(fqn)
	for l := ix; l != nil; l = l.base {
		locked := l.rlock()
		for _, c := range l.classes[k] {
			if c.File != "" && shadowedAbove(ix, l, c.File) {
				continue
			}
			if ver == 0 || c.Avail.In(ver) {
				out = append(out, c.at(ver))
			}
		}
		l.runlock(locked)
	}
	return out
}

// SoleClassDecl returns the declaration of fqn available at ver when there
// is exactly one, as ClassDecls would list it, without building the list.
func (ix *Index) SoleClassDecl(fqn string, ver phpversion.Version) (*Class, bool) {
	ix.readClass(fqn)
	var sole *Class
	k := key(fqn)
	for l := ix; l != nil; l = l.base {
		locked := l.rlock()
		for _, c := range l.classes[k] {
			if c.File != "" && shadowedAbove(ix, l, c.File) || ver != 0 && !c.Avail.In(ver) {
				continue
			}
			if sole != nil {
				l.runlock(locked)
				return nil, false
			}
			sole = c
		}
		l.runlock(locked)
	}
	if sole == nil {
		return nil, false
	}
	return sole.at(ver), true
}

// shadowedAbove reports whether a layer above `layer` (starting at top)
// indexes path.
func shadowedAbove(top, layer *Index, path string) bool {
	for u := top; u != nil && u != layer; u = u.base {
		locked := u.rlock()
		_, ok := u.files[path]
		u.runlock(locked)
		if ok {
			return true
		}
	}
	return false
}

// ChildrenAll returns the FQNs of class-likes directly extending or
// implementing fqn across all layers (unlike Children, which only sees the
// top layer), each once.
func (ix *Index) ChildrenAll(fqn string) []string {
	ix.readOther(readExtending, key(fqn))
	var out []string
	seen := map[string]bool{}
	for l := ix; l != nil; l = l.base {
		for _, c := range l.Children(fqn) {
			if k := key(c); !seen[k] {
				seen[k] = true
				out = append(out, c)
			}
		}
	}
	return out
}

// ClassFiles returns the files of ClassDecls: a read of it records only
// that it asked where fqn is declared, which the members of fqn do not
// change.
func (ix *Index) ClassFiles(fqn string, ver phpversion.Version) []string {
	ix.readOther(readClassPresence, key(fqn))
	var files []string
	for _, c := range (&Index{store: ix.store}).ClassDecls(fqn, ver) {
		files = append(files, c.File)
	}
	return files
}

// FunctionFiles is ClassFiles for FunctionDecls.
func (ix *Index) FunctionFiles(fqn string, ver phpversion.Version) []string {
	ix.readOther(readFunctionPresence, key(fqn))
	var files []string
	for _, f := range (&Index{store: ix.store}).FunctionDecls(fqn, ver) {
		files = append(files, f.File)
	}
	return files
}
