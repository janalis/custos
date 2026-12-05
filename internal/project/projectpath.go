package project

import (
	"maps"
	"os"
	"path/filepath"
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
// asking exists once per directory until Reset (a custos.json or
// composer.json created or deleted since may move a root).
type ProjectRoots struct {
	exists   func(name string) bool
	fallback string
	abs      bool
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
	r.abs = true
	return r
}

// Path returns path relative to its project root (see ProjectPaths).
func (r *ProjectRoots) Path(path string) string {
	if r.abs {
		path, _ = filepath.Abs(path)
	}
	rel, err := filepath.Rel(r.rootOf(filepath.Dir(path)), path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		rel = path
	}
	return strings.ReplaceAll(filepath.ToSlash(rel), `\`, "/")
}

// Reset forgets every root found: they are looked for again.
func (r *ProjectRoots) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.roots)
}

// Forget forgets the roots of the folders at or below path (a root lies
// above its folder): path deleted, only they may move.
func (r *ProjectRoots) Forget(path string) {
	if r.abs {
		path, _ = filepath.Abs(path)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	maps.DeleteFunc(r.roots, func(dir, _ string) bool {
		rel, err := filepath.Rel(path, dir)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	})
}

// rootOf walks up from dir under the lock: a Reset waits for a walk, so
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
