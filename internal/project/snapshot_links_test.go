package project

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/nestednotoperators"
	"github.com/janalis/custos/internal/inspection/rules/securityadvisories"
	"github.com/janalis/custos/internal/semantic/index"
)

// A link that is not itself to be analyzed does not fail the capture: one to
// a file without PHP code is ignored, any other recorded as skipped.
func TestSnapshotSkipsLinks(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "custos.json"), `{"exclude": ["generated"]}`)
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "# Notes")
	for _, d := range []string{"src", "lib", "shared"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(dir, "src", "a.php"), "<?php class A {}")
	writeFile(t, filepath.Join(dir, "shared", "b.php"), "<?php class B {}")
	link := func(target, name string) {
		t.Helper()
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	link("AGENTS.md", "CLAUDE.md")
	link("shared", "lib/shared")
	link("shared", "lib/generated")
	link(t.TempDir(), "lib/.cache")
	link(filepath.Join(t.TempDir(), "gone"), "lib/gone")
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	rules := []analysis.Rule{nestednotoperators.New()}
	capture := func(paths ...string) (*Snapshot, error) {
		return CaptureSnapshot(context.Background(), root, rules, paths, nil)
	}
	s, err := capture()
	if err != nil || strings.Join(s.Files, " ") != "shared/b.php src/a.php" || strings.Join(s.Skipped, "|") != "lib/gone (symlink)|lib/shared (symlink)" || s.SkippedCount != 2 {
		t.Fatalf("whole project: %+v %v", s, err)
	}
	// A PHP link is skipped by the walk that only indexes, not when it is
	// to be analyzed.
	link("../src/a.php", "lib/link.php")
	s, err = capture("src")
	if err != nil || strings.Join(s.Files, " ") != "src/a.php" || s.SkippedCount != 3 {
		t.Fatalf("one directory: %+v %v", s, err)
	}
	for _, p := range []string{"", "lib", "lib/link.php", "lib/shared"} {
		if s, err := capture(p); err == nil {
			t.Errorf("%q accepted: %v", p, s.Files)
		}
	}
}

// A skipped link of the project hides only what autoloading reaches through
// it: the rules that need to know every declaration still run. One to a PHP
// file the index lacks, which the command line indexes, and one below the
// vendor directory, whatever walk meets it, may declare any name.
func TestSnapshotLinksKeepTheWorldComplete(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"composer.json":                  `{"autoload": {"psr-4": {"App\\": "src/"}}}`,
		"vendor/composer/installed.json": `{"packages": []}`,
		"src/A.php":                      "<?php namespace App; class A {}",
		"storage/b.php":                  "<?php class B {}",
		"generated/c.php":                "<?php function c() {}",
		"vendor/acme/lib/d.php":          "<?php function d() {}",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, name), src)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	writeFile(t, filepath.Join(dir, "custos.json"), `{"exclude": ["generated"]}`)
	world := func(paths ...string) index.World {
		t.Helper()
		s, err := CaptureSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, append(paths, "src"), nil)
		if err != nil {
			t.Fatal(err)
		}
		return s.world()
	}
	link := func(target, name string) {
		t.Helper()
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	link(filepath.Join(dir, "storage"), "public")
	link(filepath.Join(t.TempDir(), "NOTES.md"), "CLAUDE.md")
	link("storage/b.php", "helper.php")
	if w := world(); !w.Complete || w.Unseen(`App\Extra\Thing`) {
		t.Errorf("links outside autoloading: %+v", w)
	}
	link("../storage", "src/Extra")
	if w := world(); !w.Complete || !w.Unseen(`App\Extra\Thing`) {
		t.Errorf("link below an autoloaded directory: %+v", w)
	}
	link("vendor/acme/lib/d.php", "package.php")
	if w := world(); !w.Complete {
		t.Error("link to an indexed vendor file: incomplete")
	}
	for _, d := range []string{"lib", "tools"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link("../storage/b.php", "lib/up.php")
	link(filepath.Join(dir, "storage", "b.php"), "absolute.php")
	link("lib/up.php", "chain.php")
	writeFile(t, filepath.Join(dir, "storage", "v1..2.php"), "<?php class V {}")
	link(filepath.Join(dir, "storage", "v1..2.php"), "version.php")
	link("../lib", "tools/lib")
	link("tools/lib/up.php", "through.php")
	link("lib/../storage/./gone.php", "gone.php")
	link("storage", "directory.php")
	link("loop.php", "loop.php")
	if w := world(); !w.Complete {
		t.Error("links to indexed files, or to none: incomplete")
	}
	hiding := map[string]string{
		"excluded.php":     "generated/c.php",
		"lib/excluded.php": "../generated/c.php",
		"absolute2.php":    filepath.Join(dir, "generated", "c.php"),
		"climbing.php":     "../c.php",
		"outside.php":      filepath.Join(t.TempDir(), "c.php"),
	}
	if runtime.GOOS != "windows" { // which drops `..` as it makes the link
		hiding["dots.php"] = dir + "/storage/../storage/b.php" // storage may be a link
	}
	for name, target := range hiding {
		link(target, name)
		if w := world(); w.Complete {
			t.Errorf("%s, a link to a PHP file left out: complete", name)
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	link("../../storage", "vendor/acme/legacy")
	for _, paths := range [][]string{nil, {"vendor/acme"}} {
		if w := world(paths...); w.Complete {
			t.Errorf("link below the vendor directory, paths %v: complete", paths)
		}
	}
}

// composer.lock is an optional input: a link leading out of the root is not
// read, and does not fail the capture.
func TestSnapshotLeavesALinkedLockUnread(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	writeFile(t, outside, "secret")
	writeFile(t, filepath.Join(dir, "a.php"), "<?php")
	if err := os.Symlink(outside, filepath.Join(dir, "composer.lock")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	s, err := BuildSnapshot(context.Background(), root, []analysis.Rule{nestednotoperators.New()}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := s.Sources["composer.lock"]; ok || s.Hashes["composer.lock"] != "unreadable" {
		t.Fatalf("linked lock captured: %q %q", b, s.Hashes["composer.lock"])
	}
}

// A file named itself is PHP whatever its name, unless a rule reads it by
// that name; below a directory the extension tells.
func TestSnapshotNamedFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "composer.json"), "{}")
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "bin", "console"), "<?php class Console {}")
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	rules := []analysis.Rule{securityadvisories.New()}
	for p, want := range map[string]string{"bin/console": "bin/console", "bin": "", "composer.json": ""} {
		s, err := CaptureSnapshot(context.Background(), root, rules, []string{p}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(s.OwnFiles, " "); got != want {
			t.Errorf("%s: PHP files %q, want %q", p, got, want)
		}
	}
}
