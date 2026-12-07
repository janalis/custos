package project

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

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
	return &ProjectRoots{exists: exists, fallback: filepath.Clean(fallback), roots: map[string]string{}}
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
	abs := make([]string, len(paths))
	for i, path := range paths {
		abs[i] = filepath.Clean(r.abs(path))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if slices.ContainsFunc(abs, func(path string) bool { return !AtOrBelow(path, r.fallback) }) {
		clear(r.roots)
		return
	}
	maps.DeleteFunc(r.roots, func(dir, _ string) bool {
		return slices.ContainsFunc(abs, func(path string) bool { return AtOrBelow(dir, path) })
	})
}

// AtOrBelow reports whether path is dir or lies below it, both clean, in
// any case (a filesystem may ignore it: forgetting more on one that does
// not costs a look only).
func AtOrBelow(path, dir string) bool {
	_, ok := trimFolder(path, dir)
	return ok
}

// trimFolder returns what path holds past the folder dir (no leading
// separator: "" for dir itself), and whether path is at or below dir, as
// AtOrBelow.
func trimFolder(path, dir string) (string, bool) {
	if dir == "." { // relative paths: those not climbing out (nor rooted)
		ok := filepath.VolumeName(path) == "" && !strings.HasPrefix(path, string(filepath.Separator)) &&
			path != ".." && !strings.HasPrefix(path, ".."+string(filepath.Separator))
		switch {
		case !ok:
			return "", false
		case path == ".":
			return "", true
		}
		return path, true
	}
	// The bytes alike first (most of a path below a folder), back to a
	// rune's start: last only matters as a separator, one byte.
	i := 0
	for i < len(path) && i < len(dir) && path[i] == dir[i] {
		i++
	}
	for i > 0 && i < len(dir) && !utf8.RuneStart(dir[i]) {
		i--
	}
	last := rune(0)
	if i > 0 {
		last = rune(dir[i-1])
	}
	path, dir = path[i:], dir[i:]
	for dir != "" {
		if path == "" {
			return "", false
		}
		if path[0] < utf8.RuneSelf && dir[0] < utf8.RuneSelf { // ASCII
			if lower(path[0]) != lower(dir[0]) {
				return "", false
			}
			path, dir, last = path[1:], dir[1:], rune(dir[0])
			continue
		}
		p, n := utf8.DecodeRuneInString(path)
		d, m := utf8.DecodeRuneInString(dir)
		if p == utf8.RuneError && n == 1 || d == utf8.RuneError && m == 1 {
			if n != m || path[0] != dir[0] { // not UTF-8: byte for byte
				return "", false
			}
		} else if !sameLetter(p, d) {
			return "", false
		}
		path, dir, last = path[n:], dir[m:], d
	}
	switch {
	case path == "" || last == filepath.Separator:
		return path, true
	case path[0] == filepath.Separator:
		return path[1:], true
	}
	return "", false
}

// lower returns the ASCII letter c in lower case, other bytes as they are.
func lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// sameLetter reports whether a and b are the same letter in any case
// (Unicode simple folding, as strings.EqualFold).
func sameLetter(a, b rune) bool {
	if a == b {
		return true
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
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
	for d := dir; config.MarksRoots(dir, d); d = filepath.Dir(d) {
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
