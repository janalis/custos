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

func TestRun(t *testing.T) {
	php, err := exec.LookPath("php")
	if err != nil {
		t.Skip("no php binary")
	}
	defer func(d string) { dir = d }(dir)
	dir = filepath.Join(t.TempDir(), "results")
	kept := func() int {
		entries, _ := os.ReadDir(dir)
		return len(entries)
	}
	for range 2 {
		if out, err := Run(php, "-n", "-r", "echo 1;"); err != nil || string(out) != "1" {
			t.Fatalf("run: %q %v", out, err)
		}
	}
	if kept() != 1 {
		t.Fatalf("%d results kept, want 1", kept())
	}
	// php.ini decides too without -n: kept apart.
	for range 2 {
		if out, err := Run(php, "-r", "echo 1;"); err != nil || string(out) != "1" || kept() != 2 {
			t.Fatalf("run without -n: %q %v, %d kept", out, err, kept())
		}
	}
	// A failing run is not kept.
	if _, err := Run(php, "-n", "-r", "echo 2; exit(3);"); err == nil || kept() != 2 {
		t.Fatalf("failure: %v, %d kept", err, kept())
	}
	// A binary that does not run: an error, nothing kept.
	if _, err := Run(filepath.Join(t.TempDir(), "none"), "-r", "1;"); err == nil || kept() != 2 {
		t.Fatalf("missing binary: %v, %d kept", err, kept())
	}
}
