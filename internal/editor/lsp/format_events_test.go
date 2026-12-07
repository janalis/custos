package lsp

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/janalis/custos/internal/project"

	"github.com/janalis/custos/internal/format"
	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"
	"github.com/janalis/custos/internal/inspection/rules/formatting"
	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// How the server follows format settings across file events and reopens.

// engineIndent returns the indent size the analysis engine gives path (the
// settings the Formatting rule reads), -1 when the file is not formatted.
func engineIndent(t *testing.T, s *Server, path string) int {
	t.Helper()
	s.mu.Lock()
	e := s.engine
	s.mu.Unlock()
	v, ok := e.Config().Format(path)
	if !ok {
		return -1
	}
	return v.(*format.Settings).IndentSize
}

func openDoc(s *Server, path string) string {
	uri := "file://" + path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php\n"}})
	return uri
}

func currentCfg(s *Server) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// A folder holding an .editorconfig deleted as one event: the settings of
// the documents under it drop it, as a delete of the file itself does.
func TestDeletedFolderDropsItsEditorConfig(t *testing.T) {
	for _, tc := range []struct{ name, event string }{
		{"file event (control)", "styled/.editorconfig"},
		{"folder event", "styled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, map[string]string{
				"composer.json":        "{}",
				".editorconfig":        "root = true\n",
				"styled/.editorconfig": "[*.php]\nindent_size = 2\n",
				"styled/a.php":         "<?php\n",
			})
			s := whiteBox(t, root, io.Discard, formatting.New())
			doc := filepath.Join(root, "styled", "a.php")
			openDoc(s, doc)
			if got := engineIndent(t, s, doc); got != 2 {
				t.Fatalf("before: indent %d, want 2", got)
			}
			if tc.event == "styled" {
				if err := os.RemoveAll(filepath.Join(root, "styled")); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(filepath.Join(root, "styled", ".editorconfig")); err != nil {
				t.Fatal(err)
			}
			s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, tc.event), Type: 3}})
			waitFileChanges(t, s)
			if got := engineIndent(t, s, doc); got != 4 {
				t.Fatalf("after deleting %s: indent %d, want 4 (the deleted .editorconfig still applies)", tc.event, got)
			}
		})
	}
}

// An .editorconfig changed while its document is closed: reopened, the
// document takes the new settings, in the project paths or not.
func TestReopenTakesEditorConfigChangedWhileClosed(t *testing.T) {
	for _, tc := range []struct{ name, dir string }{
		{"in project paths", "src"},
		{"outside project paths", "tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, map[string]string{
				"composer.json":           "{}",
				"custos.json":             `{"paths":["src"]}`,
				".editorconfig":           "root = true\n",
				"src/x.php":               "<?php\n",
				tc.dir + "/.editorconfig": "[*.php]\nindent_size = 2\n",
				tc.dir + "/a.php":         "<?php\n",
			})
			s := whiteBox(t, root, io.Discard, formatting.New())
			doc := filepath.Join(root, tc.dir, "a.php")
			uri := openDoc(s, doc)
			if got := engineIndent(t, s, doc); got != 2 {
				t.Fatalf("before: indent %d, want 2", got)
			}
			s.close(uri)
			waitFileChanges(t, s)
			ec := filepath.Join(root, tc.dir, ".editorconfig")
			if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
			waitFileChanges(t, s)
			uri = openDoc(s, doc)
			waitFileChanges(t, s) // the worker configures again
			if got := engineIndent(t, s, doc); got != 3 {
				t.Fatalf("reopened: indent %d, want 3 (stale settings)", got)
			}
			// Configured again, the settings are fresh: another open keeps it.
			configured := currentCfg(s)
			s.close(uri)
			waitFileChanges(t, s)
			openDoc(s, doc)
			if currentCfg(s) != configured {
				t.Error("a document opened again reconfigured with nothing changed")
			}
		})
	}
}

// With format.editorconfig false, an .editorconfig change neither
// reconfigures nor analyzes again.
func TestEditorConfigDisabledIgnoresItsChanges(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json": "{}",
		"custos.json":   `{"format":{"editorconfig":false}}`,
		".editorconfig": "root = true\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "a.php")
	openDoc(s, doc)
	before := currentCfg(s)
	slot := acquireSlot
	t.Cleanup(func() { acquireSlot = slot })
	var analyses atomic.Int32
	acquireSlot = func(s *Server) { analyses.Add(1); slot(s) }
	ec := filepath.Join(root, ".editorconfig")
	if err := os.WriteFile(ec, []byte("root = true\n[*.php]\nindent_size = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	reconfigured := currentCfg(s) != before
	if reconfigured || analyses.Load() != 0 {
		t.Fatalf("editorconfig disabled: reconfigured %v, %d analyses (want false, 0)", reconfigured, analyses.Load())
	}
}

// A document opened below an .editorconfig changed unread, with the
// configuration broken meanwhile: the error is logged and the document
// analyzed with the configuration in use.
func TestReopenWithStaleEditorConfigAndBrokenConfiguration(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	var log lockedLog
	s := whiteBox(t, root, &log, formatting.New())
	readOnce(t, s, filepath.Join(root, "tests", "a.php"))
	ec := filepath.Join(root, "tests", ".editorconfig")
	if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := currentCfg(s)
	doc := filepath.Join(root, "tests", "a.php")
	uri := openDoc(s, doc)
	waitFileChanges(t, s)
	if !strings.Contains(log.String(), "configuration:") {
		t.Errorf("the configuration error was not logged: %q", log.String())
	}
	s.mu.Lock()
	if s.cfg != before || s.docs[uri].analyzed != 1 {
		t.Errorf("configuration replaced %v, analyzed version %d", s.cfg != before, s.docs[uri].analyzed)
	}
	s.mu.Unlock()
	// Tried once: another document there does not load it again.
	writeTree(t, root, map[string]string{"tests/b.php": "<?php\n"})
	openDoc(s, filepath.Join(root, "tests", "b.php"))
	waitFileChanges(t, s)
	if n := strings.Count(log.String(), "configuration:"); n != 1 {
		t.Errorf("the configuration was loaded again: %d errors logged", n)
	}
}

// A document opened while a batch was applied, below an .editorconfig the
// batch changed, makes the change read: no record is left for it.
func TestUnreadEditorConfigWithADocumentOpenedMeanwhile(t *testing.T) {
	s := &Server{docs: map[string]*document{}}
	dir := filepath.Join(string(filepath.Separator), "p", "tests")
	s.readAbove(filepath.Join(dir, "a.php"), nil)
	if s.markUnread([]string{filepath.Join(string(filepath.Separator), "p", "other")}, nil) || s.formatStale != nil {
		t.Fatal("a folder never read was recorded")
	}
	if s.markUnread([]string{dir}, nil) || !s.formatStale[dir] {
		t.Fatal("a folder nothing open lies below was not recorded")
	}
	s.formatStale = nil
	// Not cleaned (a URI spelled with //): the same path.
	s.docs["a"] = &document{path: string(filepath.Separator) + "p" + string(filepath.Separator) + string(filepath.Separator) + "tests" + string(filepath.Separator) + "a.php"}
	if !s.markUnread([]string{dir}, nil) || s.formatStale != nil {
		t.Error("a document opened meanwhile below the folder leaves the change unread")
	}
}

// Reconfigured on an open, the other documents are analyzed with the new
// engine (quick-fixes go by it).
func TestReopenReconfiguringAnalyzesTheOthers(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	other := openDoc(s, filepath.Join(root, "src", "x.php"))
	readOnce(t, s, filepath.Join(root, "tests", "a.php"))
	ec := filepath.Join(root, "tests", ".editorconfig")
	if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	before := currentCfg(s)
	openDoc(s, filepath.Join(root, "tests", "a.php"))
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg == before {
		t.Fatal("the open did not reconfigure: the test proves nothing")
	}
	if s.docs[other].analysisEngine != s.engine {
		t.Error("the other document kept the engine replaced")
	}
}

// An analysis begun before another that published already publishes
// nothing: its findings may miss what the index read since holds.
func TestOlderAnalysisDoesNotPublishOverANewer(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, formatting.New())
	uri := openDoc(s, filepath.Join(root, "a.php"))
	waitFileChanges(t, s)
	s.mu.Lock()
	s.docs[uri].begun = s.analyses + 2 // begun after the next one
	snap := s.docs[uri].snapshot
	s.mu.Unlock()
	if got := s.analyzeNow(uri); got != 0 {
		t.Errorf("published snapshot %d over a newer analysis", got)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[uri].snapshot != snap {
		t.Error("the newer analysis' findings were replaced")
	}
}

// The configuration an open asks for is built by the file event worker,
// in order with the changes of the configuration itself.
func TestReopenReconfiguresOnTheWorker(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	readOnce(t, s, filepath.Join(root, "tests", "a.php"))
	ec := filepath.Join(root, "tests", ".editorconfig")
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	before := currentCfg(s)
	s.diskQueueMu.Lock()
	s.diskWorking = true // held
	s.diskQueueMu.Unlock()
	uri := openDoc(s, filepath.Join(root, "tests", "a.php"))
	if currentCfg(s) != before {
		t.Fatal("the open configured again on the request goroutine")
	}
	s.mu.Lock()
	early := s.docs[uri].analyzed != -1
	s.mu.Unlock()
	if early {
		t.Error("the document was analyzed with the settings replaced")
	}
	s.applyFileChanges()
	if currentCfg(s) == before {
		t.Error("the worker did not configure again")
	}
}

// A folder deleted and created again as single events, outside the
// project paths with nothing open below: a document opened there again
// takes the settings of the new folder.
func TestReopenInAFolderCreatedAgain(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":           "{}",
		"custos.json":             `{"paths":["src"]}`,
		"src/x.php":               "<?php\n",
		"tests/pkg/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/pkg/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "tests", "pkg", "a.php")
	uri := openDoc(s, doc)
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("before: indent %d, want 2", got)
	}
	s.close(uri)
	waitFileChanges(t, s)
	pkg := filepath.Join(root, "tests", "pkg")
	if err := os.RemoveAll(pkg); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + pkg, Type: 3}})
	waitFileChanges(t, s)
	writeTree(t, root, map[string]string{"tests/pkg/.editorconfig": "[*.php]\nindent_size = 3\n", "tests/pkg/a.php": "<?php\n"})
	s.queueFileChanges([]fileChange{{URI: "file://" + pkg, Type: 1}})
	waitFileChanges(t, s)
	openDoc(s, doc)
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 3 {
		t.Errorf("reopened: indent %d, want 3 (the folder created again)", got)
	}
}

// A folder recorded stale counts for the documents at any depth below it,
// and for no other.
func TestFormatStaleAbove(t *testing.T) {
	sep := string(filepath.Separator)
	top := filepath.Join(sep, "p", "tests")
	s := &Server{}
	if s.formatStaleAbove(filepath.Join(top, "a.php")) {
		t.Error("stale with nothing recorded")
	}
	s.formatStale = map[string]bool{top: true}
	if !s.formatStaleAbove(filepath.Join(top, "unit", "deep", "a.php")) {
		t.Error("a document two folders below is not stale")
	}
	if s.formatStaleAbove(filepath.Join(sep, "p", "src", "a.php")) {
		t.Error("a document beside the folder is stale")
	}
}

// readOnce opens and closes path: the settings resolved read the folders
// above it.
func readOnce(t *testing.T, s *Server, path string) {
	t.Helper()
	s.close(openDoc(s, path))
	waitFileChanges(t, s)
}

// Configured again while a document is open, the folders above it count
// as read by the new configuration: an .editorconfig there changed once
// it is closed is taken when it is opened again.
func TestReconfiguredWhileOpenKeepsItsFoldersRead(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "tests", "a.php")
	uri := openDoc(s, doc)
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	s.reanalyzeAll() // as every caller does: the new engine reads its settings
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("before: indent %d, want 2", got)
	}
	s.close(uri)
	waitFileChanges(t, s)
	ec := filepath.Join(root, "tests", ".editorconfig")
	if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	openDoc(s, doc)
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 3 {
		t.Errorf("reopened: indent %d, want 3", got)
	}
}

// With summaries read, a document opened below a stale folder is indexed
// and its summaries queued as an edit's are; the worker analyzes it.
func TestStaleOpenWithFlowIndexesTheBuffer(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	d := FlowDelay
	FlowDelay = time.Hour
	t.Cleanup(func() { FlowDelay = d })
	s := whiteBox(t, root, io.Discard, formatting.New(), untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	readOnce(t, s, filepath.Join(root, "tests", "a.php"))
	ec := filepath.Join(root, "tests", ".editorconfig")
	if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	doc := filepath.Join(root, "tests", "a.php")
	s.mu.Lock()
	clear(s.flowPending) // queued by the first open
	s.mu.Unlock()
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://" + doc, LanguageID: "php", Version: 1, Text: "<?php class Opened {}"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	pending := s.flowPending["file://"+doc]
	fs := s.index.Symbols(doc)
	s.mu.Unlock()
	if !pending || fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Opened" {
		t.Errorf("summaries queued %v, index holds %+v", pending, fs)
	}
	if got := engineIndent(t, s, doc); got != 3 {
		t.Errorf("indent %d, want 3", got)
	}
}

// A stale open while the index builds configures once the build ends: the
// build is not started again.
func TestStaleOpenWaitsForTheIndexBuild(t *testing.T) {
	for _, fails := range []bool{false, true} {
		t.Run(map[bool]string{false: "built", true: "abandoned"}[fails], func(t *testing.T) { staleOpenDuringBuild(t, fails) })
	}
}

func staleOpenDuringBuild(t *testing.T, fails bool) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New(), abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	readOnce(t, s, filepath.Join(root, "tests", "a.php"))
	ec := filepath.Join(root, "tests", ".editorconfig")
	if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	s.mu.Lock()
	s.index = nil // a build of the world again
	s.mu.Unlock()
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.mu.Lock()
	generation := s.indexGeneration
	s.mu.Unlock()
	before := currentCfg(s)
	other := openDoc(s, filepath.Join(root, "src", "x.php"))
	waitFileChanges(t, s)
	s.mu.Lock()
	seen := s.docs[other].snapshot
	s.mu.Unlock()
	doc := filepath.Join(root, "tests", "a.php")
	openDoc(s, doc)
	waitFileChanges(t, s)
	s.mu.Lock()
	restarted, waiting := s.indexGeneration != generation, s.reconfigureLater
	again := s.docs[other].snapshot != seen
	s.mu.Unlock()
	if again {
		t.Error("the open analyzed the others again with the settings replaced")
	}
	if restarted || currentCfg(s) != before || !waiting {
		t.Fatalf("during the build: restarted %v, configured %v, waiting %v", restarted, currentCfg(s) != before, waiting)
	}
	if fails {
		old, recovery := discoverIndexFiles, recoverIndex
		discoverIndexFiles = func([]string, []string) ([]string, error) { return nil, errors.New("unreadable") }
		recoverIndex = func(run func()) { run() } // done when the build returns, the reconfigure queued
		t.Cleanup(func() { discoverIndexFiles, recoverIndex = old, recovery })
	}
	s.buildIndex()
	waitFileChanges(t, s)
	if currentCfg(s) == before {
		t.Fatal("not configured after the build")
	}
	if got := engineIndent(t, s, doc); got != 3 {
		t.Errorf("indent %d, want 3", got)
	}
}

// A folder deleted above an open document while the index builds: the
// settings are taken once the build ends, which does not start again.
func TestFolderDeletedDuringTheIndexBuild(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":        "{}",
		"styled/.editorconfig": "[*.php]\nindent_size = 2\n",
		"styled/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New(), abstractclassinstantiation.New())
	doc := filepath.Join(root, "styled", "a.php")
	openDoc(s, doc)
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.mu.Lock()
	generation := s.indexGeneration
	s.mu.Unlock()
	before := currentCfg(s)
	if err := os.RemoveAll(filepath.Join(root, "styled")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "styled"), Type: 3}})
	waitFileChanges(t, s)
	s.mu.Lock()
	restarted := s.indexGeneration != generation
	s.mu.Unlock()
	if restarted || currentCfg(s) != before {
		t.Fatalf("during the build: restarted %v, configured %v", restarted, currentCfg(s) != before)
	}
	s.buildIndex()
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 4 {
		t.Errorf("after the build: indent %d, want 4", got)
	}
}

// below holds for the paths inside a folder, the filesystem root's too.
func TestBelow(t *testing.T) {
	sep := string(filepath.Separator)
	for _, tc := range []struct {
		path, dir string
		want      bool
	}{
		{sep + "a.php", sep, true},
		{sep + "p" + sep + "a.php", sep + "p", true},
		{sep + "p", sep + "p", false},
		{sep + "pq" + sep + "a.php", sep + "p", false},
	} {
		if got := below(tc.path, tc.dir); got != tc.want {
			t.Errorf("below(%q, %q) = %v", tc.path, tc.dir, got)
		}
	}
}

// A build begun between a stale open and the worker's configuring makes
// the configuring wait for it too.
func TestReconfigureStaleWaitsForABuildBegunSince(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	before := currentCfg(s)
	s.mu.Lock()
	s.indexing = true
	s.mu.Unlock()
	s.mu.Lock()
	s.formatStale = map[string]bool{root: true}
	s.mu.Unlock()
	s.reconfigureStale(false)
	s.mu.Lock()
	waiting := s.reconfigureLater
	s.indexing = false
	s.mu.Unlock()
	if !waiting || currentCfg(s) != before {
		t.Errorf("waiting %v, configured %v", waiting, currentCfg(s) != before)
	}
}

// A configuration built since a stale open asked for one dropped every
// record: the worker does not configure again.
func TestReconfigureStaleAfterAConfigurationSince(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	before := currentCfg(s)
	s.reconfigureStale(false) // formatStale empty
	if currentCfg(s) != before {
		t.Error("configured again with no record left")
	}
}

// An .editorconfig change arriving during an index build with a change of
// the Composer world (the build starts again, the batch not replayed) is
// taken once the build ends.
func TestEditorConfigWithAWorldChangeDuringTheBuild(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":        "{}",
		"styled/.editorconfig": "[*.php]\nindent_size = 2\n",
		"styled/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New(), abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	doc := filepath.Join(root, "styled", "a.php")
	openDoc(s, doc)
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("before: indent %d, want 2", got)
	}
	s.mu.Lock()
	s.index = nil
	s.mu.Unlock()
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	writeTree(t, root, map[string]string{
		"styled/.editorconfig": "[*.php]\nindent_size = 3\n",
		"composer.json":        `{"autoload":{"psr-4":{"App\\":"styled/"}}}`,
	})
	s.queueFileChanges([]fileChange{
		{URI: "file://" + filepath.Join(root, "styled", ".editorconfig"), Type: 2},
		{URI: "file://" + filepath.Join(root, "composer.json"), Type: 2},
	})
	// The world change started the build again on its own goroutine; once
	// it ends (its analysis too), the configuring it put off runs.
	deadline := time.Now().Add(testbudget.Of(10 * time.Second))
	for engineIndent(t, s, doc) != 3 {
		if time.Now().After(deadline) {
			t.Fatalf("after the build: indent %d, want 3", engineIndent(t, s, doc))
		}
		waitFileChanges(t, s)
		time.Sleep(time.Millisecond)
	}
	s.mu.Lock()
	built := !s.indexing && s.index != nil
	s.mu.Unlock()
	if !built {
		t.Error("the build started again published no index")
	}
}

// A forced configuring met by another build stays forced after it, and
// configures once that build ends.
func TestForcedReconfigureMetByABuild(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	before := currentCfg(s)
	s.mu.Lock()
	s.indexing = true
	s.mu.Unlock()
	s.reconfigureStale(true)
	s.mu.Lock()
	later, forced := s.reconfigureLater, s.formatLater
	s.indexing = false
	s.mu.Unlock()
	if !later || !forced || currentCfg(s) != before {
		t.Fatalf("put off %v, still forced %v, configured %v", later, forced, currentCfg(s) != before)
	}
	s.afterIndex() // the build ended
	waitFileChanges(t, s)
	if currentCfg(s) == before {
		t.Error("not configured once the build ended")
	}
}

// A stale request a configuration since already answered is not put off
// until a build running ends.
func TestReconfigureStaleDoneIsNotPutOff(t *testing.T) {
	s := &Server{indexing: true}
	s.reconfigureStale(false)
	if s.reconfigureLater {
		t.Error("an answered request waits for the build")
	}
}

// A stale open put off by a build, whose records a configuration since
// dropped, configures nothing once the build ends.
func TestAfterIndexWithNoRecordLeft(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	before := currentCfg(s)
	s.mu.Lock()
	s.reconfigureLater = true
	s.mu.Unlock()
	s.afterIndex()
	waitFileChanges(t, s)
	if currentCfg(s) != before {
		t.Error("configured again with no record left and no format change")
	}
}

// A folder deleted above an open document that held no .editorconfig,
// nor any folder below it above the document: nothing reconfigures.
func TestDeletedFolderWithoutEditorConfigKeepsTheConfiguration(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":        "{}",
		"legacy/old/a.php":     "<?php\n",
		"styled/.editorconfig": "[*.php]\nindent_size = 2\n",
		"styled/b.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	openDoc(s, filepath.Join(root, "legacy", "old", "a.php"))
	openDoc(s, filepath.Join(root, "styled", "b.php"))
	before := currentCfg(s)
	if err := os.RemoveAll(filepath.Join(root, "legacy")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "legacy"), Type: 3}})
	waitFileChanges(t, s)
	if currentCfg(s) != before {
		t.Error("a folder that held no .editorconfig reconfigured")
	}
}

// An .editorconfig created after the document below it was opened, then
// deleted with its folder: the settings drop it.
func TestDeletedFolderWithAnEditorConfigCreatedSince(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json": "{}",
		"styled/a.php":  "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "styled", "a.php")
	openDoc(s, doc)
	ec := filepath.Join(root, "styled", ".editorconfig")
	writeTree(t, root, map[string]string{"styled/.editorconfig": "[*.php]\nindent_size = 2\n"})
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 1}})
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("created: indent %d, want 2", got)
	}
	if err := os.RemoveAll(filepath.Join(root, "styled")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "styled"), Type: 3}})
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 4 {
		t.Errorf("deleted: indent %d, want 4", got)
	}
}

// An .editorconfig the settings cannot read (a folder so named) makes them
// fail below it: deleting its folder reconfigures as for one read.
func TestDeletedFolderWithAnUnreadableEditorConfig(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":             "{}",
		"styled/.editorconfig/keep": "",
		"styled/a.php":              "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	openDoc(s, filepath.Join(root, "styled", "a.php"))
	before := currentCfg(s)
	if err := os.RemoveAll(filepath.Join(root, "styled")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "styled"), Type: 3}})
	waitFileChanges(t, s)
	if currentCfg(s) == before {
		t.Error("the folder deleted held an .editorconfig failing the settings: not reconfigured")
	}
}

// With .editorconfig files not read, opening looks for none.
func TestReadAboveWithEditorConfigOff(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":        "{}",
		"custos.json":          `{"format":{"editorconfig":false}}`,
		"styled/.editorconfig": "root = true\n",
		"styled/a.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	openDoc(s, filepath.Join(root, "styled", "a.php"))
	s.mu.Lock()
	held, read := s.formatRead[filepath.Join(root, "styled")]
	epoch := s.formatEpoch
	s.mu.Unlock()
	if !read || held {
		t.Errorf("read %v, held %v", read, held)
	}
	// Nor does a folder created change a look.
	writeTree(t, root, map[string]string{"made/a.php": "<?php\n"})
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "made"), Type: 1}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.formatEpoch != epoch {
		t.Error("a folder created moved the epoch with .editorconfig files not read")
	}
}

// A folder deleted holding, below it, the folder of an .editorconfig
// above an open document reconfigures.
func TestDeletedFolderAboveTheOneHoldingAnEditorConfig(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":     "{}",
		"a/b/.editorconfig": "[*.php]\nindent_size = 2\n",
		"a/b/c.php":         "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "a", "b", "c.php")
	openDoc(s, doc)
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("before: indent %d, want 2", got)
	}
	if err := os.RemoveAll(filepath.Join(root, "a")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "a"), Type: 3}})
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 4 {
		t.Errorf("deleted: indent %d, want 4", got)
	}
}

// A dangling .editorconfig link counts as held (its target may come before
// the settings read it): deleting its folder reconfigures.
func TestDeletedFolderWithADanglingEditorConfigLink(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "styled/a.php": "<?php\n"})
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(root, "styled", ".editorconfig")); err != nil {
		t.Skip(err)
	}
	s := whiteBox(t, root, io.Discard, formatting.New())
	openDoc(s, filepath.Join(root, "styled", "a.php"))
	before := currentCfg(s)
	if err := os.RemoveAll(filepath.Join(root, "styled")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "styled"), Type: 3}})
	waitFileChanges(t, s)
	if currentCfg(s) == before {
		t.Error("a dangling link, its target maybe read, did not reconfigure")
	}
}

// A folder read counts as holding an .editorconfig until looked in: a
// delete meanwhile configures again.
func TestFolderHeldUntilLookedIn(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "plain/a.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	dir := filepath.Join(root, "plain")
	s.mu.Lock()
	fresh, epoch := s.readAbove(filepath.Join(dir, "a.php"), nil), s.formatEpoch
	s.mu.Unlock()
	if !heldNow(s, dir) {
		t.Fatal("a folder not looked in yet counts as holding none")
	}
	s.lookHeld(fresh, epoch)
	if heldNow(s, dir) {
		t.Error("a folder holding no .editorconfig counts as holding one")
	}
}

// A folder deleted above an open document, holding no .editorconfig, then
// created again with one where a file closed meanwhile read none: opening
// that file again takes it.
func TestDeletedFolderCreatedAgainWithAnEditorConfig(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json": "{}",
		"custos.json":   `{"exclude":["d"]}`,
		"d/a.php":       "<?php\n",
		"d/sub/c.php":   "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	openDoc(s, filepath.Join(root, "d", "a.php"))
	c := filepath.Join(root, "d", "sub", "c.php")
	openDoc(s, c)
	if got := engineIndent(t, s, c); got != 4 {
		t.Fatalf("before: indent %d, want 4", got)
	}
	s.close("file://" + c)
	waitFileChanges(t, s)
	before := currentCfg(s)
	if err := os.RemoveAll(filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "d"), Type: 3}})
	waitFileChanges(t, s)
	if currentCfg(s) != before {
		t.Fatal("a folder holding no .editorconfig configured again")
	}
	writeTree(t, root, map[string]string{
		"d/a.php":             "<?php\n",
		"d/sub/.editorconfig": "[*.php]\nindent_size = 2\n",
		"d/sub/c.php":         "<?php\n",
	})
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "d"), Type: 1}})
	waitFileChanges(t, s)
	openDoc(s, c)
	waitFileChanges(t, s)
	if got := engineIndent(t, s, c); got != 2 {
		t.Errorf("created again: indent %d, want 2", got)
	}
}

// A folder deleted before it was looked in stays held: its delete
// configures again. A path not absolute (an untitled buffer) reads none.
func TestFolderDeletedBeforeLookedInStaysHeld(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "styled/.editorconfig": "root = true\n", "styled/a.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	dir := filepath.Join(root, "styled")
	s.mu.Lock()
	fresh, epoch := s.readAbove(filepath.Join(dir, "a.php"), nil), s.formatEpoch
	untitled := s.readAbove("untitled:Untitled-1", nil)
	s.mu.Unlock()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	s.lookHeld(fresh, epoch)
	if !heldNow(s, dir) {
		t.Error("a folder deleted before it was looked in counts as holding none")
	}
	s.mu.Lock()
	_, dot := s.formatRead["."]
	s.mu.Unlock()
	if untitled != nil || dot {
		t.Errorf("an untitled buffer read folders: %v", untitled)
	}
}

func heldNow(s *Server, dir string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.formatRead[dir]
}

// The folders above a document are looked in before anything may read
// their .editorconfig: on open, before the document is added; on
// configuring, before the configuration is installed. A folder deleted
// and created again after that sends events.
func TestFoldersLookedInBeforeTheyAreRead(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":        "{}",
		"styled/.editorconfig": "root = true\n",
		"styled/a.php":         "<?php\n",
		"plain/b.php":          "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	styled, plain := filepath.Join(root, "styled"), filepath.Join(root, "plain")
	uri := "file://" + filepath.Join(styled, "a.php")
	var late []string
	seam := lookFolders
	t.Cleanup(func() { lookFolders = seam })
	var before any
	lookFolders = func(dirs []string) map[string]bool {
		s.mu.Lock()
		_, added := s.docs[uri]
		stored := s.cfg != before
		s.mu.Unlock()
		if slices.Contains(dirs, styled) && (before == nil && added || before != nil && stored) {
			late = append(late, "looked in after")
		}
		return seam(dirs)
	}
	openDoc(s, filepath.Join(styled, "a.php"))
	openDoc(s, filepath.Join(plain, "b.php"))
	if len(late) > 0 || !heldNow(s, styled) || heldNow(s, plain) {
		t.Fatalf("open: %v, held %v %v", late, heldNow(s, styled), heldNow(s, plain))
	}
	before = currentCfg(s)
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	if len(late) > 0 || !heldNow(s, styled) || heldNow(s, plain) {
		t.Errorf("configure: %v, held %v %v", late, heldNow(s, styled), heldNow(s, plain))
	}
}

// Configured while an open looked in its folders: they are held until
// looked in again, then recorded. A path not absolute has none above it.
func TestOpenLookedInBeforeAConfiguration(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "plain/a.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	plain := filepath.Join(root, "plain")
	seam := lookFolders
	t.Cleanup(func() { lookFolders = seam })
	calls := 0
	lookFolders = func(dirs []string) map[string]bool {
		calls++
		if calls == 1 {
			s.mu.Lock()
			s.formatEpoch++ // a configuration meanwhile
			s.mu.Unlock()
		}
		return seam(dirs)
	}
	openDoc(s, filepath.Join(plain, "a.php"))
	if calls != 2 || heldNow(s, plain) {
		t.Errorf("looked in %d times, held %v", calls, heldNow(s, plain))
	}
	if got := foldersAbove([]string{"untitled:Untitled-1"}, func(string) bool { return false }); got != nil {
		t.Errorf("an untitled buffer has folders: %v", got)
	}
}

// A file event that may change what a look found, applied while the look
// ran (or a configuration meanwhile): the folders stay held until looked in
// again, after it.
func TestFileEventWhileLookingInKeepsTheFoldersHeld(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "vendor/acme/x.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	acme := filepath.Join(root, "vendor", "acme")
	ec := filepath.Join(acme, ".editorconfig")
	seam := lookFolders
	t.Cleanup(func() { lookFolders = seam })
	first := true
	lookFolders = func(dirs []string) map[string]bool {
		got := seam(dirs)
		if first && slices.Contains(dirs, acme) {
			first = false
			writeTree(t, root, map[string]string{"vendor/acme/.editorconfig": "root = true\n"})
			s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 1}})
			waitFileChanges(t, s)
		}
		return got
	}
	openDoc(s, filepath.Join(acme, "x.php"))
	if !heldNow(s, acme) {
		t.Fatal("open: a look begun before an .editorconfig was created recorded none")
	}
	first = true
	if err := os.Remove(ec); err != nil {
		t.Fatal(err)
	}
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	// The event of the file created during configure's look: it is there.
	if !heldNow(s, acme) {
		t.Error("configure: a look begun before an .editorconfig was created recorded none")
	}
	for _, c := range []struct {
		path string
		typ  int
		want bool
	}{{ec, 2, true}, {filepath.Join(acme, "x.php"), 1, false}, {filepath.Join(root, "vendor"), 1, true}, {filepath.Join(root, "missing"), 1, false}, {acme, 3, false}, {acme, 2, false}} {
		if got := changesALook(fileChange{URI: "file://" + c.path, Type: c.typ}); got != c.want {
			t.Errorf("%s %d: %v", c.path, c.typ, got)
		}
	}
}

// A folder named like a PHP or JSON file, created again with an
// .editorconfig while a look ran: the look is dropped.
func TestFolderNamedLikeAFileCreatedWhileLookingIn(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "lib.json/a.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	lib := filepath.Join(root, "lib.json")
	seam := lookFolders
	t.Cleanup(func() { lookFolders = seam })
	first := true
	lookFolders = func(dirs []string) map[string]bool {
		got := seam(dirs)
		if first && slices.Contains(dirs, lib) {
			first = false
			if err := os.RemoveAll(lib); err != nil {
				t.Fatal(err)
			}
			writeTree(t, root, map[string]string{"lib.json/.editorconfig": "root = true\n", "lib.json/a.php": "<?php\n"})
			s.queueFileChanges([]fileChange{{URI: "file://" + lib, Type: 3}, {URI: "file://" + lib, Type: 1}})
			waitFileChanges(t, s)
		}
		return got
	}
	openDoc(s, filepath.Join(lib, "a.php"))
	if !heldNow(s, lib) {
		t.Error("a look begun before its folder was created again recorded none")
	}
	if !rooted(string(filepath.Separator)+"share") || rooted("untitled:Untitled-1") {
		t.Error("rooted")
	}
}

// The look check of a batch a checkout sends: a thousand PHP files
// created, one stat each.
func BenchmarkChangesALook(b *testing.B) {
	dir := b.TempDir()
	changes := make([]fileChange, 1000)
	for i := range changes {
		path := filepath.Join(dir, fmt.Sprintf("f%d.php", i))
		if err := os.WriteFile(path, []byte("<?php\n"), 0o644); err != nil {
			b.Fatal(err)
		}
		changes[i] = fileChange{URI: "file://" + path, Type: 1}
	}
	b.ReportAllocs()
	for b.Loop() {
		if slices.ContainsFunc(changes, changesALook) {
			b.Fatal("a file created changes a look")
		}
	}
}

// A look the epoch moved past is done again; one moved past every time
// leaves the folders held.
func TestLookHeldLooksAgain(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "plain/a.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	plain := filepath.Join(root, "plain")
	seam := lookFolders
	t.Cleanup(func() { lookFolders = seam })
	for _, c := range []struct {
		moves int
		held  bool
	}{{1, false}, {lookTries, true}} {
		calls := 0
		lookFolders = func(dirs []string) map[string]bool {
			calls++
			if calls <= c.moves {
				s.mu.Lock()
				s.formatEpoch++ // a folder created meanwhile
				s.mu.Unlock()
			}
			return seam(dirs)
		}
		s.mu.Lock()
		s.formatRead = map[string]bool{plain: true}
		epoch := s.formatEpoch
		s.mu.Unlock()
		s.lookHeld([]string{plain}, epoch)
		if heldNow(s, plain) != c.held {
			t.Errorf("epoch moved %d times: held %v", c.moves, !c.held)
		}
	}
}

// configure's looks above many open documents, as deep as a vendor tree.
func BenchmarkConfigureLooks(b *testing.B) {
	root := b.TempDir()
	paths := make([]string, 100)
	for i := range paths {
		paths[i] = filepath.Join(root, "vendor", fmt.Sprintf("p%d", i/10), "src", "a", "b", fmt.Sprintf("f%d.php", i))
		if err := os.MkdirAll(filepath.Dir(paths[i]), 0o755); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		lookIn(foldersAbove(paths, func(string) bool { return false }))
	}
}

// A stale open whose configuring fails drops the stale records; the fix of
// the configuration configures again, and the document takes the change.
func TestStaleOpenAfterAFailedConfiguration(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	var log lockedLog
	s := whiteBox(t, root, &log, formatting.New())
	doc := filepath.Join(root, "tests", "a.php")
	readOnce(t, s, doc)
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("read: indent %d, want 2", got)
	}
	ec := filepath.Join(root, "tests", ".editorconfig")
	writeTree(t, root, map[string]string{"tests/.editorconfig": "[*.php]\nindent_size = 3\n"})
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	// Broken with no event yet (an editor saving it a moment later).
	writeTree(t, root, map[string]string{"custos.json": `{`})
	openDoc(s, doc)
	waitFileChanges(t, s)
	if !strings.Contains(log.String(), "configuration:") {
		t.Fatal("the stale open did not fail to configure")
	}
	if got := engineIndent(t, s, doc); got != 2 {
		t.Fatalf("failed: indent %d, want the settings in use, 2", got)
	}
	s.mu.Lock()
	records := len(s.formatStale)
	s.mu.Unlock()
	if records != 0 {
		t.Fatal("the failed configuring kept the stale records")
	}
	s.close("file://" + doc)
	waitFileChanges(t, s)
	writeTree(t, root, map[string]string{"custos.json": `{"paths":["src"]}`})
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, "custos.json"), Type: 2}})
	waitFileChanges(t, s)
	openDoc(s, doc)
	waitFileChanges(t, s)
	if got := engineIndent(t, s, doc); got != 3 {
		t.Errorf("indent %d, want 3", got)
	}
}

// A nested custos.json created, then deleted, moves the project root of
// the files below it: their project paths follow.
func TestNestedProjectRootFollowed(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"composer.json": "{}", "packages/x/src/A.php": "<?php\n"})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "packages", "x", "src", "A.php")
	uri := openDoc(s, doc)
	waitFileChanges(t, s)
	snapshot := func() any {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.docs[uri].snapshot
	}
	projectPath := func() string {
		s.mu.Lock()
		e := s.engine
		s.mu.Unlock()
		return e.Config().ProjectPath(doc)
	}
	if got := projectPath(); got != "packages/x/src/A.php" {
		t.Fatalf("before: %q", got)
	}
	// A composer.json below the outermost one moves no root: nothing is
	// analyzed again.
	seen := snapshot()
	other := filepath.Join(root, "packages", "y", "composer.json")
	writeTree(t, root, map[string]string{"packages/y/composer.json": "{}"})
	s.queueFileChanges([]fileChange{{URI: "file://" + other, Type: 1}})
	waitFileChanges(t, s)
	if snapshot() != seen {
		t.Error("a composer.json moving no root analyzed the document again")
	}
	nested := filepath.Join(root, "packages", "x", "custos.json")
	writeTree(t, root, map[string]string{"packages/x/custos.json": "{}"})
	s.queueFileChanges([]fileChange{{URI: "file://" + nested, Type: 1}})
	waitFileChanges(t, s)
	if got := projectPath(); got != "src/A.php" {
		t.Errorf("created: %q, want src/A.php", got)
	}
	if snapshot() == seen {
		t.Error("its project path moved: the document was not analyzed again")
	}
	seen = snapshot()
	if err := os.RemoveAll(filepath.Join(root, "packages", "x", "custos.json")); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + nested, Type: 3}})
	waitFileChanges(t, s)
	if got := projectPath(); got != "packages/x/src/A.php" {
		t.Errorf("deleted: %q, want packages/x/src/A.php", got)
	}
	if snapshot() == seen {
		t.Error("deleted: the document was not analyzed again")
	}
}

// A server never configured (its configuration failed to load) finds no
// project root moved.
func TestProjectRootsMovedNeverConfigured(t *testing.T) {
	s := &Server{docs: map[string]*document{}}
	if s.projectRootsMoved([]fileChange{{URI: "file:///p/custos.json", Type: 1}}) {
		t.Error("moved with no roots")
	}
}

// With nothing open, the roots are forgotten as with documents open,
// nothing to compare.
func TestProjectRootsMovedWithNothingOpen(t *testing.T) {
	files := map[string]bool{"/p/composer.json": true}
	roots := project.NewProjectRoots(func(name string) bool { return files[filepath.ToSlash(name)] }, "/p")
	s := &Server{docs: map[string]*document{}, roots: roots}
	path := filepath.FromSlash("/p/x/src/A.php")
	roots.Path(path)
	files["/p/x/custos.json"] = true
	if s.projectRootsMoved([]fileChange{{URI: "file:///p/x/a.log", Type: 2}}) || roots.Path(path) != "x/src/A.php" {
		t.Fatal("a change forgot the roots")
	}
	if s.projectRootsMoved([]fileChange{{URI: "file:///p/x", Type: 3}}) || roots.Path(path) != "src/A.php" {
		t.Error("a folder deleted kept the roots below it")
	}
}

func TestRootChanges(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"var/log/app.log": "", "src/a.php": "<?php\n", "lib.PHP/f": ""})
	p := func(rel string) string { return filepath.Join(dir, rel) }
	for _, c := range []struct {
		path  string
		typ   int
		below []string
	}{
		{"Custos.json", 1, []string{dir}},
		{"pkg/COMPOSER.JSON", 3, []string{p("pkg")}},
		{"vendor/a/b/composer.json", 2, []string{p("vendor/a/b")}},
		{"a.log", 2, nil},
		{"var/log/app.log", 1, nil},
		{"var/log/app.log", 3, []string{p("var/log/app.log")}},
		{"var", 1, []string{p("var")}},
		{"gone", 1, nil},
		{"src/a.php", 1, nil},
		{"lib.PHP", 1, nil}, // taken for a PHP file, not looked at (see changedKind)
	} {
		below := rootChanges([]fileChange{{URI: "file://" + p(c.path), Type: c.typ}})
		if !slices.Equal(below, c.below) {
			t.Errorf("%s %d: %v, want %v", c.path, c.typ, below, c.below)
		}
	}
}

// The root check of a batch a running application sends: a thousand log
// files written, one stat each, no root forgotten.
func BenchmarkRootChanges(b *testing.B) {
	dir := b.TempDir()
	changes := make([]fileChange, 1000)
	for i := range changes {
		path := filepath.Join(dir, fmt.Sprintf("app%d.log", i))
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			b.Fatal(err)
		}
		changes[i] = fileChange{URI: "file://" + path, Type: 1}
	}
	b.ReportAllocs()
	for b.Loop() {
		if below := rootChanges(changes); below != nil {
			b.Fatal("a log file moves a root")
		}
	}
}

// lockedLog is a log the server writes while the test reads it.
type lockedLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *lockedLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// A document opened while a batch's roots are compared (analyzed with the
// roots before maybe) is analyzed again.
func TestProjectRootsMovedWithADocumentOpenedMeanwhile(t *testing.T) {
	var s *Server
	opened := false
	roots := project.NewProjectRoots(func(string) bool {
		if !opened {
			opened = true
			s.mu.Lock()
			s.docs["b"] = &document{path: filepath.FromSlash("/p/y/B.php")}
			s.mu.Unlock()
		}
		return false
	}, "/p")
	s = &Server{docs: map[string]*document{"a": {path: filepath.FromSlash("/p/x/A.php")}}, roots: roots}
	if !s.projectRootsMoved([]fileChange{{URI: "file:///p/y/custos.json", Type: 1}}) {
		t.Error("a document opened meanwhile was not analyzed again")
	}
}

// A custos.json reported changed with nothing open forgets the roots: a
// document opened later takes the new one. A folder deleted with nothing
// open below it does too.
func TestProjectRootsForgottenWithNothingBelow(t *testing.T) {
	files := map[string]bool{"/p/composer.json": true}
	roots := project.NewProjectRoots(func(name string) bool { return files[filepath.ToSlash(name)] }, "/p")
	s := &Server{docs: map[string]*document{"o": {path: filepath.FromSlash("/p/o/O.php")}}, roots: roots}
	path := filepath.FromSlash("/p/x/src/A.php")
	roots.Path(path)
	files["/p/x/custos.json"] = true
	s.projectRootsMoved([]fileChange{{URI: "file:///p/x/custos.json", Type: 2}})
	if got := roots.Path(path); got != "src/A.php" {
		t.Errorf("changed: %q", got)
	}
	delete(files, "/p/x/custos.json")
	s.projectRootsMoved([]fileChange{{URI: "file:///p/x", Type: 3}})
	if got := roots.Path(path); got != "x/src/A.php" {
		t.Errorf("deleted: %q", got)
	}
}

// Paths deleted only forget the roots at or below them: an open document
// elsewhere keeps its root, with no look.
func TestProjectRootsDeletesForgetBelowOnly(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": "{}", "o/O.php": "<?php\n"})
	asked := 0
	roots := project.NewProjectRoots(func(name string) bool {
		asked++
		_, err := os.Stat(name)
		return err == nil
	}, dir)
	doc := filepath.Join(dir, "o", "O.php")
	s := &Server{docs: map[string]*document{"o": {path: doc}}, roots: roots}
	roots.Path(doc)
	n := asked
	if s.projectRootsMoved([]fileChange{{URI: "file://" + filepath.Join(dir, "var", "cache", "a.php"), Type: 3}}) || asked != n {
		t.Errorf("a delete elsewhere looked again: %d looks", asked-n)
	}
}

// A folder created forgets the roots at or below it only: an open
// document elsewhere keeps its root, with no look.
func TestProjectRootsFolderCreatedForgetsBelowOnly(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": "{}", "var/cache/x/f": "", "o/O.php": "<?php\n"})
	asked := 0
	roots := project.NewProjectRoots(func(name string) bool {
		asked++
		_, err := os.Stat(name)
		return err == nil
	}, dir)
	doc := filepath.Join(dir, "o", "O.php")
	s := &Server{docs: map[string]*document{"o": {path: doc}}, roots: roots}
	roots.Path(doc)
	n := asked
	if s.projectRootsMoved([]fileChange{{URI: "file://" + filepath.Join(dir, "var", "cache", "x"), Type: 1}}) || asked != n {
		t.Errorf("a folder created elsewhere looked again: %d looks", asked-n)
	}
}

// A folder deleted above an open document, the event spelling it otherwise
// (another case, a link below the workspace resolved): the document's
// folder gone, its root is looked for again.
func TestProjectRootsFolderDeletedSpelledOtherwise(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": "{}", "packages/x/custos.json": "{}", "packages/x/src/A.php": "<?php\n"})
	roots := project.DiskProjectRoots(dir)
	doc := filepath.Join(dir, "packages", "x", "src", "A.php")
	s := &Server{docs: map[string]*document{"a": {path: doc}}, roots: roots}
	if got := roots.Path(doc); got != "src/A.php" {
		t.Fatalf("before: %q", got)
	}
	if err := os.RemoveAll(filepath.Join(dir, "packages", "x")); err != nil {
		t.Fatal(err)
	}
	// The event names a path inside the workspace that does not reach the
	// document: only its folder gone tells.
	if !s.projectRootsMoved([]fileChange{{URI: "file://" + filepath.Join(dir, "packages", "y"), Type: 3}}) {
		t.Error("the open document's root was kept")
	}
	if got := roots.Path(doc); got != "packages/x/src/A.php" {
		t.Errorf("after: %q", got)
	}
}

// A composer.json written under vendor (composer install) forgets the
// roots below its folder only: an open document elsewhere keeps its root.
func TestProjectRootsMarkerForgetsItsFolderOnly(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": "{}", "o/O.php": "<?php\n", "vendor/a/b/composer.json": "{}"})
	asked := 0
	roots := project.NewProjectRoots(func(name string) bool {
		asked++
		_, err := os.Stat(name)
		return err == nil
	}, dir)
	doc := filepath.Join(dir, "o", "O.php")
	s := &Server{docs: map[string]*document{"o": {path: doc}}, roots: roots}
	roots.Path(doc)
	n := asked
	if s.projectRootsMoved([]fileChange{{URI: "file://" + filepath.Join(dir, "vendor", "a", "b", "composer.json"), Type: 1}}) || asked != n {
		t.Errorf("a vendor composer.json looked again: %d looks", asked-n)
	}
}

// A document not on disk (a diff view) forgets no root: its folder cannot
// be looked at.
func TestProjectRootsSkipADocumentNotOnDisk(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"composer.json": "{}", "o/O.php": "<?php\n"})
	asked := 0
	roots := project.NewProjectRoots(func(name string) bool {
		asked++
		_, err := os.Stat(name)
		return err == nil
	}, dir)
	doc := filepath.Join(dir, "o", "O.php")
	s := &Server{docs: map[string]*document{"o": {path: doc}, "g": {path: "git:/ws/a.php?ref=HEAD"}}, roots: roots}
	roots.Path(doc)
	roots.Path("git:/ws/a.php?ref=HEAD")
	n := asked
	if s.projectRootsMoved([]fileChange{{URI: "file://" + filepath.Join(dir, "var", "a.log"), Type: 3}}) || asked != n {
		t.Errorf("a diff view forgot the roots: %d looks", asked-n)
	}
}

// A custos.json deleted, the event spelling its folder in another case (a
// filesystem ignoring it): the open document below moves to the root above.
func TestProjectRootsMarkerSpelledInAnotherCase(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"packages/x/src/A.php": "<?php\n"}) // the document's folder stays
	marker := filepath.Join(dir, "packages", "x", "custos.json")
	markers := map[string]bool{filepath.Join(dir, "composer.json"): true, marker: true}
	roots := project.NewProjectRoots(func(name string) bool { return markers[name] }, dir)
	doc := filepath.Join(dir, "packages", "x", "src", "A.php")
	s := &Server{docs: map[string]*document{"a": {path: doc}}, roots: roots}
	if got := roots.Path(doc); got != "src/A.php" {
		t.Fatalf("before: %q", got)
	}
	delete(markers, marker)
	if !s.projectRootsMoved([]fileChange{{URI: "file://" + filepath.Join(dir, "Packages", "X", "custos.json"), Type: 3}}) {
		t.Error("the open document's root was kept")
	}
	if got := roots.Path(doc); got != "packages/x/src/A.php" {
		t.Errorf("after: %q", got)
	}
}
