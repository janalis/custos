package lsp

import (
	"io"
	"path/filepath"
	"testing"
)

// A root found above the workspace: a custos.json or composer.json created
// in the workspace folder moves the root there.
func TestMarkerCreatedBelowTheRootMovesIt(t *testing.T) {
	for _, tc := range []struct{ name, marker string }{
		{"composer.json", "app/pkg/composer.json"},
		{"custos.json", "app/pkg/custos.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			top := t.TempDir()
			dir := filepath.Join(top, "app", "pkg")
			writeTree(t, top, map[string]string{"custos.json": `{}`, "app/pkg/a.php": "<?php"})
			s := whiteBox(t, dir, io.Discard)
			s.mu.Lock()
			root := s.cfg.Root
			s.mu.Unlock()
			if root != top {
				t.Fatalf("root %s: not the case tested", root)
			}
			writeTree(t, top, map[string]string{tc.marker: `{}`})
			s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(top, tc.marker), Type: 1}})
			want := filepath.Dir(filepath.Join(top, tc.marker))
			waitFor(t, s, tc.marker+" created: root kept", func() bool { return s.cfg.Root == want })
		})
	}
}

// The root moved: the index is built again for the files of the new one.
func TestRootMoveBuildsTheIndexAgain(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "app")
	writeTree(t, top, map[string]string{"custos.json": `{}`, "app/a.php": "<?php", "other/b.php": "<?php function outside() {}"})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.mu.Lock()
	starts, outside := s.indexStarts, s.index.Symbols(filepath.Join(top, "other", "b.php")) != nil
	s.mu.Unlock()
	if !outside {
		t.Fatal("the old root's files not indexed: not the case tested")
	}
	writeTree(t, top, map[string]string{"app/custos.json": `{}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 1}})
	waitFor(t, s, "root moved: index not built again", func() bool {
		return s.indexStarts > starts && !s.indexing && s.index != nil && s.index.Symbols(filepath.Join(top, "other", "b.php")) == nil
	})
}

// A composer.json created half written in the workspace waits for the save
// completing it to move the root.
func TestHalfWrittenComposerJSONBelowTheRootWaits(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "app")
	writeTree(t, top, map[string]string{"custos.json": `{}`, "app/a.php": "<?php"})
	s := whiteBox(t, dir, io.Discard)
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	writeTree(t, top, map[string]string{"app/composer.json": `{"require": {`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "composer.json"), Type: 1}})
	s.mu.Lock()
	kept := s.cfg == cfg
	s.mu.Unlock()
	if !kept {
		t.Fatal("configured for a half-written composer.json")
	}
	writeTree(t, top, map[string]string{"app/composer.json": `{"require": {"php": "^8.3"}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "composer.json"), Type: 2}})
	waitFor(t, s, "composer.json completed: root kept", func() bool { return s.cfg.Root == dir && s.cfg.PHP == v83(t) })
}

// The root moved and the new build failing (a project path missing): the
// old root's index is read no more.
func TestRootMoveReadsNoOldIndex(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "app")
	writeTree(t, top, map[string]string{"custos.json": `{}`, "app/a.php": "<?php", "other/b.php": "<?php function outside() {}"})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	writeTree(t, top, map[string]string{"app/custos.json": `{"paths": ["src"]}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 1}})
	waitFor(t, s, "root moved, build failed: old index read", func() bool {
		return s.cfg.Root == dir && !s.indexing && s.indexFailed && s.index == nil && s.flow == nil
	})
}
