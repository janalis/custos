package lsp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// TestComposerChangeRebuildsWorld: a change to composer.json or to the
// installed.json of the vendor directory rebuilds the index, so its world
// follows the installed packages.
func TestComposerChangeRebuildsWorld(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if s.index.World().Complete {
		t.Fatal("complete world without Composer metadata")
	}
	installed := filepath.Join(dir, "vendor", "composer", "installed.json")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, src := range map[string]string{filepath.Join(dir, "composer.json"): `{}`, installed: `{"packages": []}`} {
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + installed, Type: 1}})
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		ix, busy := s.index, s.indexing
		s.mu.Unlock()
		if !busy && ix != nil && ix.World().Complete {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("world not recomputed")
		}
		time.Sleep(time.Millisecond)
	}
}

// TestComposerChangeOutsideWorld: a composer.json edit the world does not
// read (a description) keeps the index; one it reads rebuilds it.
func TestComposerChangeOutsideWorld(t *testing.T) {
	dir := t.TempDir()
	composer := filepath.Join(dir, "composer.json")
	write := func(src string) {
		t.Helper()
		if err := os.WriteFile(composer, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"name": "acme/app", "autoload": {"psr-4": {"App\\": "src/"}}}`)
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	generation := s.indexGeneration
	changed := []fileChange{{URI: "file://" + composer, Type: 2}}
	write(`{"autoload": {"psr-4": {"App\\": "src/"}}, "name": "acme/app", "description": "An app"}`)
	s.watchedFilesChanged(changed)
	if s.indexGeneration != generation {
		t.Fatal("composer.json edit outside the world rebuilt the index")
	}
	for _, src := range []string{
		`{"autoload": {"psr-4": {"App\\": "lib/"}}}`,
		`{"autoload": {"psr-4": {"App\\": "lib/"}}, "config": {"vendor-dir": "deps"}}`,
		`{`,
	} {
		write(src)
		s.watchedFilesChanged(changed)
		waitIndexed(t, s, generation+1)
		generation = s.indexGeneration
	}
}

// TestRebuildKeepsBuffers: an index rebuilt from disk indexes the open
// buffers again, flow rules on or not.
func TestRebuildKeepsBuffers(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	lib := filepath.Join(dir, "lib.php")
	s.docs["file://"+lib] = &document{uri: "file://" + lib, path: lib, text: []byte("<?php\nfunction unsaved_helper() {}\n")}
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if s.index.Function("unsaved_helper", s.cfg.PHP) == nil {
		t.Fatal("open buffer's declarations dropped by the rebuild")
	}
}

// waitIndexed waits for an index build of at least generation to end.
func waitIndexed(t *testing.T, s *Server, generation uint64) {
	t.Helper()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		done := s.indexGeneration >= generation && !s.indexing
		s.mu.Unlock()
		if done {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no index build %d", generation)
		}
		time.Sleep(time.Millisecond)
	}
}

// A change held back during an index build was looked at as it arrived:
// replayed, it rebuilds no index (composer install creates vendor, then
// installed.json, which restarted the build that replays it).
func TestReplayRebuildsNothing(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	writeTree(t, dir, map[string]string{"composer.json": `{}`, "vendor/composer/installed.json": `{"packages": []}`})
	s.mu.Lock()
	s.pending = []fileChange{{URI: "file://" + filepath.Join(dir, "vendor", "composer", "installed.json"), Type: 2}, {URI: "file://" + filepath.Join(dir, "vendor"), Type: 1}}
	generation := s.indexGeneration
	s.mu.Unlock()
	s.buildIndex()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexing || s.indexGeneration != generation {
		t.Fatal("a replayed change built the index again")
	}
}

// One batch changing the configuration and the world during an index
// build starts one build: the configuration's, which reads the world too.
func TestConfigurationAndWorldBuildOnce(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if !s.beginIndexing() { // a build in progress
		t.Fatal("no index wanted")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{}`, "vendor/composer/installed.json": `{"packages": []}`})
	s.mu.Lock()
	starts := s.indexStarts
	s.mu.Unlock()
	s.diskMu.Lock() // as the file event worker
	s.applyChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 1}, {URI: "file://" + filepath.Join(dir, "vendor", "composer", "installed.json"), Type: 1}})
	s.diskMu.Unlock()
	s.mu.Lock()
	builds := s.indexStarts - starts // counted as they begin
	s.mu.Unlock()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy := s.indexing
		s.mu.Unlock()
		if !busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("index not built")
		}
		time.Sleep(time.Millisecond)
	}
	if builds != 1 {
		t.Fatalf("%d builds begun", builds)
	}
}

// composer.json edited as a build runs, read by its world, then the edit
// undone: replayed, the change is compared with the world that build read,
// and builds again.
func TestReplayRebuildsAComposerEditUndone(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"composer.json": `{}`})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	undone := project.ComposerWorldKey(dir)
	if !s.beginIndexing() { // a build begun as composer.json is undone
		t.Fatal("no index wanted")
	}
	// Edited once the build began, before its world reads it; undone after:
	// equal to the world as the build began, held back.
	discover, world := discoverIndexFiles, composerWorld
	t.Cleanup(func() { discoverIndexFiles, composerWorld = discover, world })
	discoverIndexFiles = func(paths, exclude []string) ([]string, error) {
		discoverIndexFiles = discover
		writeTree(t, dir, map[string]string{"composer.json": `{"autoload":{"psr-4":{"A\\":"src/"}}}`})
		return discover(paths, exclude)
	}
	composerWorld = func(root string, paths, indexed []string, skipped project.Skipped, ix *index.Index) index.World {
		composerWorld = world
		w := world(root, paths, indexed, skipped, ix)
		writeTree(t, dir, map[string]string{"composer.json": `{}`})
		s.mu.Lock()
		s.pending = append(s.pending, fileChange{URI: "file://" + filepath.Join(dir, "composer.json"), Type: 2})
		s.mu.Unlock()
		return w
	}
	s.mu.Lock()
	starts := s.indexStarts
	s.mu.Unlock()
	s.buildIndex()
	s.mu.Lock()
	rebuilt := s.indexStarts != starts
	s.mu.Unlock()
	if !rebuilt {
		t.Fatal("the world of an edit undone kept")
	}
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, key := s.indexing, s.worldKey
		s.mu.Unlock()
		if !busy {
			if key != undone {
				t.Fatal("the world published is not the one on disk")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("index not built")
		}
		time.Sleep(time.Millisecond)
	}
}

// A batch changing the configuration during an index build, whose new
// build then fails (a project path missing): the rest of the batch is
// applied to the index kept, not lost.
func TestBatchOfAFailedBuildApplied(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"a.php": "<?php class A {}"})
	a := filepath.Join(dir, "a.php")
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if s.index.Symbols(a) == nil {
		t.Fatal("a.php not indexed")
	}
	if !s.beginIndexing() { // a build in progress
		t.Fatal("no index wanted")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": [".", "lib"]}`})
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	s.diskMu.Lock() // as the file event worker: the build ends after
	s.applyChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 1}, {URI: "file://" + a, Type: 3}})
	s.diskMu.Unlock()
	// The replay runs once the build is abandoned, on its own goroutine.
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, ix, failed := s.indexing, s.index, s.indexFailed
		s.mu.Unlock()
		if !busy && ix != nil && ix.Symbols(a) == nil {
			if !failed {
				t.Fatal("the build did not fail: not the case tested")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("building %v, failed %v: a.php deleted, still indexed", busy, failed)
		}
		time.Sleep(time.Millisecond)
	}
}

// A folder above installed.json reported changed or created rebuilds the
// world only when the installed.json read changed.
func TestWorldChangedByAFolderStamp(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Proj")
	writeTree(t, root, map[string]string{"composer.json": "{}", "vendor/composer/installed.json": "{}"})
	s := &Server{index: index.New(nil), worldKey: project.ComposerWorldKey(root), worldStamp: installedStamp(root)}
	vendor := "file://" + filepath.Join(root, "vendor")
	for _, typ := range []int{1, 2} {
		if s.worldChanged(root, []fileChange{{URI: vendor, Type: typ}}) {
			t.Errorf("vendor %d, installed.json the same: world rebuilt", typ)
		}
	}
	writeTree(t, root, map[string]string{"vendor/composer/installed.json": `{"packages": []}`})
	for _, typ := range []int{1, 2} {
		if !s.worldChanged(root, []fileChange{{URI: vendor, Type: typ}}) {
			t.Errorf("vendor %d, installed.json changed: world kept", typ)
		}
	}
	if installedStamp(filepath.Join(root, "none")) != "" {
		t.Error("a stamp without installed.json")
	}
}

// A build records the installed.json it read: a folder above it reported
// changed afterwards, the file the same, rebuilds nothing.
func TestBuildRecordsTheInstalledRead(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": `{}`, "vendor/composer/installed.json": `{"packages": []}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if s.worldChanged(dir, []fileChange{{URI: "file://" + filepath.Join(dir, "vendor"), Type: 2}}) {
		t.Fatal("vendor changed, installed.json the same: world rebuilt")
	}
}

// A build failing with a composer.json change held back builds no more:
// the world was compared as it arrived, and a failed build read none.
func TestFailedBuildReplayBuildsNoMore(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"composer.json": `{"autoload":{"psr-4":{"A\\":"src/"}}}`})
	var mu sync.Mutex
	builds := 0
	discover := discoverIndexFiles
	t.Cleanup(func() { discoverIndexFiles = discover })
	discoverIndexFiles = func([]string, []string) ([]string, error) {
		mu.Lock()
		builds++
		mu.Unlock()
		return nil, errors.New("unreadable")
	}
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.mu.Lock()
	s.pending = []fileChange{{URI: "file://" + filepath.Join(dir, "composer.json"), Type: 2}}
	s.mu.Unlock()
	s.buildIndex()
	time.Sleep(testbudget.Of(50 * time.Millisecond)) // a build begun again would have run by now
	mu.Lock()
	defer mu.Unlock()
	if builds != 1 {
		t.Fatalf("%d builds", builds)
	}
}

// The batch beginning an index build (vendor moved into place) is not
// replayed once it is published: the build read it from disk.
func TestBatchBeginningABuildNotReplayed(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	writeTree(t, dir, map[string]string{"composer.json": `{}`, "vendor/composer/installed.json": `{"packages": []}`})
	moved := fileChange{URI: "file://" + filepath.Join(dir, "vendor"), Type: 1}
	s.diskMu.Lock() // as the file event worker: the build publishes after
	s.applyChanges([]fileChange{moved})
	s.mu.Lock()
	pending, unread, busy := slices.Clone(s.pending), slices.Clone(s.unread), s.indexing
	s.mu.Unlock()
	s.diskMu.Unlock()
	if !busy || len(pending) != 0 || !slices.Equal(unread, []fileChange{moved}) {
		t.Fatalf("building %v, pending %v, unread %v", busy, pending, unread)
	}
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, unread := s.indexing, s.unread
		s.mu.Unlock()
		if !busy {
			if unread != nil {
				t.Fatal("unread kept after the build")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("index not built")
		}
		time.Sleep(time.Millisecond)
	}
}

// A batch beginning a build that a configuration needing no index ended
// before it was held: applied, not held for a build that will not come.
func TestBatchOfABuildEndedApplied(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	s.mu.Lock()
	s.indexing = false
	s.mu.Unlock()
	writeTree(t, dir, map[string]string{"a.php": "<?php class A {}"})
	s.applyOrHold([]fileChange{{URI: "file://" + filepath.Join(dir, "a.php"), Type: 1}}, true, true)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.unread != nil {
		t.Fatal("held for no build")
	}
}

// Changes queued during a build a later batch replaced replay before that
// batch when its build fails: a file deleted then created stays indexed.
func TestFailedBuildReplaysInOrder(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"a.php": "<?php class A {}"})
	a := filepath.Join(dir, "a.php")
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if !s.beginIndexing() { // build A in progress
		t.Fatal("no index wanted")
	}
	s.diskMu.Lock() // as the file event worker: the builds end after
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	s.applyChanges([]fileChange{{URI: "file://" + a, Type: 3}}) // queued during A
	writeTree(t, dir, map[string]string{"a.php": "<?php class A {}", "custos.json": `{"paths": [".", "lib"]}`})
	s.applyChanges([]fileChange{{URI: "file://" + a, Type: 1}, {URI: "file://" + filepath.Join(dir, "custos.json"), Type: 1}}) // begins B, which fails
	s.diskMu.Unlock()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, ix, failed := s.indexing, s.index, s.indexFailed
		s.mu.Unlock()
		if !busy && failed && ix != nil && ix.Symbols(a) != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("building %v, failed %v: a.php there, not indexed", busy, failed)
		}
		time.Sleep(time.Millisecond)
	}
}

// While an index builds, a folder above installed.json is compared with
// the installed.json there as the build began: the first build included.
func TestStampDuringABuild(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": `{}`, "vendor/composer/installed.json": `{"packages": []}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() { // the first build: no world published
		t.Fatal("semantic rule enabled but no index wanted")
	}
	vendor := []fileChange{{URI: "file://" + filepath.Join(dir, "vendor"), Type: 2}}
	if s.worldChanged(dir, vendor) {
		t.Error("vendor changed, installed.json as the build began: build restarted")
	}
	writeTree(t, dir, map[string]string{"vendor/composer/installed.json": `{"packages": [{}]}`})
	if !s.worldChanged(dir, vendor) {
		t.Error("vendor changed, installed.json since: build kept")
	}
	s.buildIndex()
}

// While an index builds, composer.json is compared with the one there as
// the build began: a save changing nothing it reads, the first build's
// included, restarts nothing.
func TestComposerKeyDuringABuild(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": `{"autoload":{"psr-4":{"A\\":"src/"}}}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() { // the first build: no world published
		t.Fatal("semantic rule enabled but no index wanted")
	}
	composer := []fileChange{{URI: "file://" + filepath.Join(dir, "composer.json"), Type: 2}}
	writeTree(t, dir, map[string]string{"composer.json": `{"description": "x", "autoload":{"psr-4":{"A\\":"src/"}}}`})
	if s.worldChanged(dir, composer) {
		t.Error("composer.json saved, its world the same: build restarted")
	}
	writeTree(t, dir, map[string]string{"composer.json": `{"autoload":{"psr-4":{"B\\":"src/"}}}`})
	if !s.worldChanged(dir, composer) {
		t.Error("composer.json autoload changed: build kept")
	}
	s.buildIndex()
}

// A failed build tried again as a project path comes, failing too: the
// batch is applied to the index kept, and retries no more.
func TestFailedRetryApplied(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"a.php": "<?php class A {}", "custos.json": `{"paths": [".", "lib"]}`})
	a := filepath.Join(dir, "a.php")
	s.mu.Lock()
	s.indexing = true
	s.mu.Unlock()
	if err := s.configure(); err != nil { // lib missing: the build fails
		t.Fatal(err)
	}
	waitIdle := func(what string) {
		t.Helper()
		deadline := time.Now().Add(testbudget.Of(5 * time.Second))
		for {
			s.mu.Lock()
			busy := s.indexing
			s.mu.Unlock()
			if !busy {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
			time.Sleep(time.Millisecond)
		}
	}
	waitIdle("first build not ended")
	// An index kept, holding a.php.
	s.mu.Lock()
	ix := index.New(nil)
	ix.Add(extractSource(s.cfg, a, []byte("<?php class A {}")))
	s.index, s.engine = ix, s.engine.WithIndex(ix)
	failed := s.indexFailed
	s.mu.Unlock()
	if !failed {
		t.Fatal("the build did not fail: not the case tested")
	}
	var mu sync.Mutex
	builds := 0
	discover := discoverIndexFiles
	t.Cleanup(func() { discoverIndexFiles = discover })
	discoverIndexFiles = func([]string, []string) ([]string, error) {
		mu.Lock()
		builds++
		mu.Unlock()
		return nil, errors.New("unreadable")
	}
	if err := os.Mkdir(filepath.Join(dir, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	s.diskMu.Lock() // as the file event worker
	s.applyChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "lib"), Type: 1}, {URI: "file://" + a, Type: 3}})
	s.diskMu.Unlock()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, ix := s.indexing, s.index
		s.mu.Unlock()
		if !busy && ix != nil && ix.Symbols(a) == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("a.php deleted, still indexed")
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(testbudget.Of(50 * time.Millisecond)) // a retry again would have run by now
	mu.Lock()
	defer mu.Unlock()
	if builds != 1 {
		t.Fatalf("%d retries", builds)
	}
}

// A project path created while a build that fails runs: the build is tried
// again once it fails (the change was queued meanwhile).
func TestPathCreatedDuringAFailingBuildRetries(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src"]}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	builds := 0
	discover := discoverIndexFiles
	t.Cleanup(func() { discoverIndexFiles = discover })
	discoverIndexFiles = func(paths, exclude []string) ([]string, error) {
		mu.Lock()
		builds++
		first := builds == 1
		mu.Unlock()
		if first { // src created as it fails
			if err := os.Mkdir(filepath.Join(dir, "src"), 0o755); err != nil {
				t.Error(err)
			}
			s.mu.Lock()
			s.pending = append(s.pending, fileChange{URI: "file://" + filepath.Join(dir, "src"), Type: 1})
			s.mu.Unlock()
			return nil, errors.New("src missing")
		}
		return discover(paths, exclude)
	}
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, failed, ix := s.indexing, s.indexFailed, s.index
		s.mu.Unlock()
		if !busy && !failed && ix != nil {
			return
		}
		if time.Now().After(deadline) {
			mu.Lock()
			n := builds
			mu.Unlock()
			t.Fatalf("%d builds, failed %v: not tried again", n, failed)
		}
		time.Sleep(time.Millisecond)
	}
}

// installed.json changed as a build runs, read by its world, then put back
// with only its folder reported: replayed, the folder event is compared
// with the installed.json that build read, and builds again.
func TestReplayRebuildsAnInstalledPutBack(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": `{}`, "vendor/composer/installed.json": `{"packages": []}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("semantic rule enabled but no index wanted")
	}
	s.buildIndex()
	if !s.beginIndexing() {
		t.Fatal("no index wanted")
	}
	discover, world := discoverIndexFiles, composerWorld
	t.Cleanup(func() { discoverIndexFiles, composerWorld = discover, world })
	discoverIndexFiles = func(paths, exclude []string) ([]string, error) {
		discoverIndexFiles = discover
		writeTree(t, dir, map[string]string{"vendor/composer/installed.json": `{"packages": [{"name": "a/b"}]}`})
		return discover(paths, exclude)
	}
	composerWorld = func(root string, paths, indexed []string, skipped project.Skipped, ix *index.Index) index.World {
		composerWorld = world
		w := world(root, paths, indexed, skipped, ix)
		writeTree(t, dir, map[string]string{"vendor/composer/installed.json": `{"packages": []}`})
		s.mu.Lock()
		s.pending = append(s.pending, fileChange{URI: "file://" + filepath.Join(dir, "vendor"), Type: 2})
		s.mu.Unlock()
		return w
	}
	s.mu.Lock()
	starts := s.indexStarts
	s.mu.Unlock()
	s.buildIndex()
	s.mu.Lock()
	rebuilt := s.indexStarts != starts
	s.mu.Unlock()
	if !rebuilt {
		t.Fatal("the world of an installed.json put back kept")
	}
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, stamp := s.indexing, s.worldStamp
		s.mu.Unlock()
		if !busy {
			if stamp != installedStamp(dir) {
				t.Fatal("the world published is not the one on disk")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("index not built")
		}
		time.Sleep(time.Millisecond)
	}
}

// The installed.json stamp of a large vendor directory (a folder event
// above it reads it once a batch).
func BenchmarkInstalledStamp(b *testing.B) {
	dir := b.TempDir()
	var sb strings.Builder
	sb.WriteString(`{"packages": [`)
	for i := range 4000 {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"name": "vendor/package-%d", "version": "1.2.%d", "autoload": {"psr-4": {"Vendor\\\\Package%d\\\\": "src/"}}, "description": "%s"}`, i, i, i, strings.Repeat("x", 800))
	}
	sb.WriteString(`]}`)
	writeTree(b, dir, map[string]string{"vendor/composer/installed.json": sb.String()})
	b.SetBytes(int64(sb.Len()))
	b.ReportAllocs()
	for b.Loop() {
		if installedStamp(dir) == "" {
			b.Fatal("no stamp")
		}
	}
}

// installed.json named in a batch after a folder above it, its content
// unchanged: the world is rebuilt for it whatever the order.
func TestInstalledNamedAfterItsFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Proj")
	writeTree(t, root, map[string]string{"composer.json": "{}", "vendor/composer/installed.json": "{}"})
	s := &Server{index: index.New(nil), worldKey: project.ComposerWorldKey(root), worldStamp: installedStamp(root)}
	if !s.worldChanged(root, []fileChange{
		{URI: "file://" + filepath.Join(root, "vendor", "composer"), Type: 2},
		{URI: "file://" + filepath.Join(root, "vendor", "composer", "installed.json"), Type: 2},
	}) {
		t.Fatal("installed.json named after its folder: world kept")
	}
}

// With no world published (a first build failed), a folder above
// installed.json is compared with the one the last build began with.
func TestStampWithNoWorldPublished(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Proj")
	writeTree(t, root, map[string]string{"composer.json": "{}", "vendor/composer/installed.json": "{}"})
	s := &Server{buildKey: project.ComposerWorldKey(root), buildStamp: installedStamp(root)}
	vendor := []fileChange{{URI: "file://" + filepath.Join(root, "vendor"), Type: 2}, {URI: "file://" + filepath.Join(root, "composer.json"), Type: 2}}
	if s.worldChanged(root, vendor) {
		t.Fatal("nothing changed since the failed build began: build begun again")
	}
}

// A vendor folder swapped for one whose installed.json has the same size
// and times: told apart by its content.
func TestStampTellsASwapKeepingTimes(t *testing.T) {
	root := t.TempDir()
	installed := filepath.Join(root, "vendor", "composer", "installed.json")
	writeTree(t, root, map[string]string{"vendor/composer/installed.json": `{"v": "1.2.3"}`})
	when := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(installed, when, when); err != nil {
		t.Fatal(err)
	}
	before := installedStamp(root)
	writeTree(t, root, map[string]string{"vendor/composer/installed.json": `{"v": "1.2.4"}`})
	if err := os.Chtimes(installed, when, when); err != nil {
		t.Fatal(err)
	}
	if installedStamp(root) == before {
		t.Fatal("a different installed.json, same size and times: same stamp")
	}
	// Unreadable (a folder by that name): as if missing.
	if err := os.Remove(installed); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(installed, 0o755); err != nil {
		t.Fatal(err)
	}
	if installedStamp(root) != "" {
		t.Fatal("a stamp for an unreadable installed.json")
	}
}
