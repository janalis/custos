package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// IndexScope holds exactly the files an index build reads.
func TestIndexScopeMatchesTheBuild(t *testing.T) {
	root := t.TempDir()
	names := []string{
		"src/a.php", "src/generated/b.php", "generated/c.php", "src/.hidden/d.php",
		"src/var/cache/e.php", "lib/f.php", "outside.php",
		"vendor/acme/lib/src/g.php", "vendor/acme/lib/tests/h.php", "vendor/acme/lib/generated/i.php",
		"vendor/janalis/custos/j.php", "vendor/.bin/k.php",
		"src/view.phtml", "lib/listed.inc", "vendor/acme/lib/src/l.inc",
	}
	for _, name := range names {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "shared.php"), []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		"src/shared.php": filepath.Join(outside, "shared.php"), // outside: skipped
		"src/alias.php":  filepath.Join(root, "src", "a.php"),  // inside: read
		"src/linked":     outside,                              // a folder: never entered
		"shared":         outside,                              // a project path: never entered
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	names = append(names, "src/shared.php", "src/alias.php", "src/linked/shared.php", "shared/shared.php")
	paths := []string{filepath.Join(root, "src"), filepath.Join(root, "shared"), filepath.Join(root, "lib", "f.php"), filepath.Join(root, "lib", "listed.inc")}
	exclude := []string{"generated", "var/cache"}
	built := IndexSources(root, nil, paths, exclude)
	for i, f := range built {
		built[i] = absolute(f)
	}
	scope := IndexScope(root, paths, exclude)
	for _, name := range names {
		path := filepath.Join(root, name)
		if got, want := scope.Holds(path), slices.Contains(built, absolute(path)); got != want {
			t.Errorf("%s in scope: %v, read by the build: %v", name, got, want)
		}
	}
	if len(built) != 5 {
		t.Fatalf("the build read %v: the test proves less than it claims", built)
	}
}

// Reaches holds the folders a file the build reads may lie under.
func TestIndexScopeReaches(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"app/src", "vendor"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	scope := IndexScope(root, []string{filepath.Join(root, "app", "src")}, []string{"generated"})
	for dir, want := range map[string]bool{
		"app": true, "app/src": true, "app/src/deep": true, "vendor/acme": true, ".": true,
		"app/src/generated": false, "app/other": false, "node_modules": false, "app/src/.cache": false,
	} {
		if got := scope.Reaches(filepath.Join(root, dir)); got != want {
			t.Errorf("Reaches(%s) = %v, want %v", dir, got, want)
		}
	}
}
