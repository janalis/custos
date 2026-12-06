package project

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/janalis/custos/internal/project/config"
)

// ProjectPaths returns analysis.Config.ProjectPath: a file path relative to
// its project root, with forward slashes. The root is the nearest ancestor
// directory holding custos.json, else the outermost one holding
// composer.json (a package or fixture application nested in a project stays
// part of it), else fallback. A file outside its root keeps its path.
// exists reports whether a file exists; it is asked once per directory.
func ProjectPaths(exists func(name string) bool, fallback string) func(path string) string {
	return NewProjectRoots(exists, fallback).Path
}

// DiskProjectPaths is ProjectPaths over the filesystem for absolute or
// working-directory-relative paths, falling back to fallback (made
// absolute).
func DiskProjectPaths(fallback string) func(path string) string {
	return DiskProjectRoots(fallback).Path
}

// ProjectRoots finds the project root of each folder as ProjectPaths does,
// asking exists once per directory until Forget (a custos.json or
// composer.json created or deleted since may move a root).
type ProjectRoots struct {
	exists   func(name string) bool
	fallback string
	absolute bool
	mu       sync.Mutex
	roots    map[string]string
}

// NewProjectRoots returns the roots exists finds, else fallback.
func NewProjectRoots(exists func(name string) bool, fallback string) *ProjectRoots {
	return &ProjectRoots{exists: exists, fallback: fallback, roots: map[string]string{}}
}

// DiskProjectRoots returns the roots on the filesystem, of absolute or
// working-directory-relative paths, else fallback (made absolute).
func DiskProjectRoots(fallback string) *ProjectRoots {
	fallback, _ = filepath.Abs(fallback)
	r := NewProjectRoots(func(name string) bool {
		_, err := os.Stat(name)
		return err == nil
	}, fallback)
	r.absolute = true
	return r
}

// abs returns path absolute, for roots on the filesystem (kept as it is
// when it cannot be: the working directory gone).
func (r *ProjectRoots) abs(path string) string {
	if r.absolute {
		if a, err := filepath.Abs(path); err == nil {
			path = a
		}
	}
	return path
}

// Path returns path relative to its project root (see ProjectPaths).
func (r *ProjectRoots) Path(path string) string {
	path = r.abs(path)
	rel, err := filepath.Rel(r.rootOf(filepath.Dir(path)), path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		rel = path
	}
	return strings.ReplaceAll(filepath.ToSlash(rel), `\`, "/")
}

// Forget forgets the roots of the folders at or below paths (a root lies
// above its folder): only they may move. A path outside the fallback (the
// workspace spelled otherwise: a link resolved) forgets every one. One pass
// over the roots found, under one lock.
func (r *ProjectRoots) Forget(paths ...string) {
	// In any case: a filesystem may ignore it (forgetting more on one that
	// does not costs a look only).
	abs := make([]string, len(paths))
	for i, path := range paths {
		abs[i] = strings.ToLower(r.abs(path))
	}
	fallback := strings.ToLower(r.fallback)
	r.mu.Lock()
	defer r.mu.Unlock()
	if slices.ContainsFunc(abs, func(path string) bool { return !atOrBelow(path, fallback) }) {
		clear(r.roots)
		return
	}
	maps.DeleteFunc(r.roots, func(dir, _ string) bool {
		dir = strings.ToLower(dir)
		return slices.ContainsFunc(abs, func(path string) bool { return atOrBelow(dir, path) })
	})
}

// atOrBelow reports whether path is dir or lies below it.
func atOrBelow(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// rootOf walks up from dir under the lock: a Forget waits for a walk, so
// none stores a root found before it.
func (r *ProjectRoots) rootOf(dir string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if root, ok := r.roots[dir]; ok {
		return root
	}
	root := r.fallback
	for d := dir; ; d = filepath.Dir(d) {
		if r.exists(filepath.Join(d, config.FileName)) {
			root = d
			break
		}
		if r.exists(filepath.Join(d, "composer.json")) {
			root = d
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	r.roots[dir] = root
	return root
}
