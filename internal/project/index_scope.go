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
// Spelled exactly as the build spells it: a path in another case (a
// filesystem ignoring it) is not held, where indexing it would declare its
// file twice.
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
// dir lies above a project path or the vendor directory, or is one a walk
// of them enters (no excluded, hidden or linked folder on the way).
func (sc *Scope) Reaches(dir string) bool {
	dir = absolute(dir)
	if dir == sc.vendor || within(dir, sc.vendor) {
		return !sc.vendorLinked && dir != sc.self && !within(dir, sc.self) && entered(sc.vendor, dir, sc.vendorExclude)
	}
	for _, p := range append([]string{sc.vendor}, sc.project...) {
		if p == dir || within(p, dir) {
			return true
		}
	}
	for _, p := range sc.project {
		if within(dir, p) && !sc.linked[p] && entered(p, dir, sc.exclude) {
			return true
		}
	}
	return false
}

// Formats reports whether the analysis of a project file may read format
// settings in the folder dir: dir holds a project path (an .editorconfig
// applies below it), or the analysis walk of one enters dir (no excluded,
// hidden or linked folder on the way; vendor and node_modules are among
// the default exclusions). Settings elsewhere, in a dependency, are not the
// project's.
func (sc *Scope) Formats(dir string) bool {
	dir = absolute(dir)
	for _, p := range sc.project {
		if AtOrBelow(p, dir) {
			return true
		}
		// In any case (a filesystem may ignore it): p's part of dir as p
		// spells it, the rest as dir does (an excluded or hidden name
		// spelled otherwise below p is missed).
		if rest, ok := trimFolder(dir, p); ok && !sc.linked[p] && entered(p, filepath.Join(p, rest), sc.exclude) {
			return true
		}
	}
	return false
}

// FilesUnder returns the files below the folder dir the build reads,
// entering only the folders it may read files under. A folder it cannot
// read (removed meanwhile) is passed over, the rest still listed.
func (sc *Scope) FilesUnder(dir string) []string {
	var files []string
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil // an unreadable folder: WalkDir skips it
		case d.IsDir():
			if !sc.Reaches(path) {
				return filepath.SkipDir
			}
		case sc.Holds(path):
			files = append(files, path)
		}
		return nil
	})
	return files
}

// Excluded reports whether path, which need not exist, lies below project
// paths whose walks all leave it out: in an excluded, hidden or linked
// folder. One outside every project path is not.
func Excluded(path string, project, exclude []string) bool {
	path = absolute(path)
	below := false
	for _, p := range project {
		p = absolute(p)
		if path == p || within(path, p) && entered(p, filepath.Dir(path), exclude) {
			return false
		}
		below = below || within(path, p)
	}
	return below
}

// within reports whether path lies below the directory dir.
func within(path, dir string) bool {
	return strings.HasPrefix(path, dir+string(filepath.Separator))
}

// walked reports whether a walk of root reaches file: it enters the folder
// holding it, and file, a link, resolves inside root.
func walked(root, file string, exclude []string) bool {
	return (!isLink(file) || linkInside(root, file)) && entered(root, filepath.Dir(file), exclude)
}

// entered reports whether a walk of root enters the folder dir below it: no
// folder from root's child to dir is excluded, hidden or a symbolic link.
func entered(root, dir string, exclude []string) bool {
	rel, _ := filepath.Rel(root, dir)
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
