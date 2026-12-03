package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Scope tells which files an index build of a project reads (see
// IndexSourcesSkipping): below a project path through no excluded, hidden
// or linked folder, or in the vendor directory through none of the folders
// its walk skips, for a PHP file; a project path itself, for any file. File
// events use it to leave out what the build left out.
type Scope struct {
	vendor, self           string
	vendorLinked           bool
	exclude, vendorExclude []string
	// project holds the project paths, absolute; linked those a walk never
	// enters (a symbolic link to a folder is not walked).
	project []string
	linked  map[string]bool
}

// IndexScope returns the scope of an index build of root over paths with
// exclude.
func IndexScope(root string, paths, exclude []string) *Scope {
	vendor := absolute(filepath.Join(root, vendorDir(root)))
	sc := &Scope{
		vendor: vendor, self: filepath.Join(vendor, "janalis", "custos"), vendorLinked: isLink(vendor),
		exclude: exclude, vendorExclude: append([]string{"node_modules", "tests", "Tests", "test"}, exclude...),
		linked: map[string]bool{},
	}
	for _, p := range paths {
		p = absolute(p)
		sc.project = append(sc.project, p)
		sc.linked[p] = isLink(p)
	}
	return sc
}

// isLink reports whether path is a symbolic link.
func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// Holds reports whether the build reads the file at path.
func (sc *Scope) Holds(path string) bool {
	path = absolute(path)
	// A walk reads PHP files only; a project path may name another.
	php := strings.HasSuffix(path, ".php")
	if within(path, sc.vendor) {
		return php && !sc.vendorLinked && !within(path, sc.self) && walked(sc.vendor, path, sc.vendorExclude)
	}
	for _, p := range sc.project {
		if path == p || php && !sc.linked[p] && within(path, p) && walked(p, path, sc.exclude) {
			return true
		}
	}
	return false
}

// Reaches reports whether the build may read a file below the folder dir:
// one in scope there, or a project path or the vendor directory below it.
func (sc *Scope) Reaches(dir string) bool {
	dir = absolute(dir)
	if sc.Holds(filepath.Join(dir, "x.php")) {
		return true
	}
	for _, p := range append([]string{sc.vendor}, sc.project...) {
		if p == dir || within(p, dir) {
			return true
		}
	}
	return false
}

// within reports whether path lies below the directory dir.
func within(path, dir string) bool {
	return strings.HasPrefix(path, dir+string(filepath.Separator))
}

// walked reports whether a walk of root reaches file: no folder between
// them is excluded, hidden or a symbolic link (never entered), and file, a
// link, resolves inside root.
func walked(root, file string, exclude []string) bool {
	if isLink(file) && !linkInside(root, file) {
		return false
	}
	rel, _ := filepath.Rel(root, filepath.Dir(file))
	if rel == "." {
		return true
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for i, part := range parts {
		sub := strings.Join(parts[:i+1], "/")
		if hidden(part) || excluded(exclude, sub) || isLink(filepath.Join(root, filepath.FromSlash(sub))) {
			return false
		}
	}
	return true
}
