package phpcache

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDo(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("no php binary")
	}
	defer func(d string) { dir = d }(dir)
	dir = filepath.Join(t.TempDir(), "results")
	calls := 0
	compute := func() []byte { calls++; return []byte("out") }
	for range 2 {
		if out := Do(php, []string{"lint", "<?php"}, compute); string(out) != "out" {
			t.Fatalf("result %q", out)
		}
	}
	if calls != 1 {
		t.Fatalf("computed %d times", calls)
	}
	if Do(php, []string{"lint", "<?php 1;"}, compute); calls != 2 {
		t.Fatal("other input read from the cache")
	}
	// A binary that does not run, or no cache: computed every time.
	if Do(filepath.Join(t.TempDir(), "none"), nil, compute); calls != 3 {
		t.Fatal("missing binary cached")
	}
	dir = ""
	if Do(php, []string{"lint", "<?php"}, compute); calls != 4 {
		t.Fatal("cached without a directory")
	}
	// An unwritable cache: computed, not kept.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(file, "results")
	for range 2 {
		Do(php, []string{"x"}, compute)
	}
	if calls != 6 {
		t.Fatalf("computed %d times", calls)
	}
}

func TestCacheIn(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a", "b")
	if got := cacheIn(sub); got != filepath.Join(root, ".cache", "php-results") {
		t.Fatalf("cacheIn %q", got)
	}
	if got := cacheIn(string(filepath.Separator)); got != "" {
		t.Fatalf("no module: %q", got)
	}
}
