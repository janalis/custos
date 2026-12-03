package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// IndexScope returns whether the file at path is one an index build of
// root over paths with exclude reads (see IndexSourcesSkipping): below a
// project path through no excluded or hidden folder, or in the vendor
// directory through none of the folders its walk skips, for a PHP file; a
// project path itself, for any file. File events use it
// to leave out what the build left out.
func IndexScope(root string, paths, exclude []string) func(path string) bool {
	vendor := absolute(filepath.Join(root, vendorDir(root)))
	self := filepath.Join(vendor, "janalis", "custos")
	vendorExclude := append([]string{"node_modules", "tests", "Tests", "test"}, exclude...)
	project := make([]string, len(paths))
	for i, p := range paths {
		project[i] = absolute(p)
	}
	return func(path string) bool {
		path = absolute(path)
		// A walk reads PHP files only; a project path may name another.
		php := strings.HasSuffix(path, ".php")
		if within(path, vendor) {
			return php && !within(path, self) && walked(vendor, path, vendorExclude)
		}
		for _, p := range project {
			if path == p || php && within(path, p) && walked(p, path, exclude) {
				return true
			}
		}
		return false
	}
}

// within reports whether path lies below the directory dir.
func within(path, dir string) bool {
	return strings.HasPrefix(path, dir+string(filepath.Separator))
}

// walked reports whether a walk of root reaches file: no folder between
// them is excluded, hidden or a symbolic link (never entered), and file, a
// link, resolves inside root.
func walked(root, file string, exclude []string) bool {
	if info, err := os.Lstat(file); err == nil && info.Mode()&fs.ModeSymlink != 0 && !linkInside(root, file) {
		return false
	}
	rel, _ := filepath.Rel(root, filepath.Dir(file))
	if rel == "." {
		return true
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for i, part := range parts {
		if hidden(part) || excluded(exclude, strings.Join(parts[:i+1], "/")) {
			return false
		}
		if info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(strings.Join(parts[:i+1], "/")))); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return false
		}
	}
	return true
}
