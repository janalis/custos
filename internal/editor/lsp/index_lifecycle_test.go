package lsp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"
	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// A flow publication during an index rebuild (the old index still in use)
// does not leave the rebuild in progress forever, whether it finishes or
// fails.
func TestRebuildAfterAFlowPublication(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "finishes", true: "fails"}[fail], func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "a.php")
			if err := os.WriteFile(path, []byte("<?php class A {}"), 0o644); err != nil {
				t.Fatal(err)
			}
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			discover, symbols, recovery := discoverIndexFiles, buildIndexSymbols, recoverIndex
			t.Cleanup(func() { discoverIndexFiles, buildIndexSymbols, recoverIndex = discover, symbols, recovery })
			recoverIndex = func(run func()) { run() }
			// An update published while the rebuild runs, on the old index.
			publish := func() {
				s.mu.Lock()
				s.engine = s.engine.WithFlow(s.flow)
				s.mu.Unlock()
			}
			if fail {
				discoverIndexFiles = func([]string, []string) ([]string, error) {
					publish()
					return nil, errors.New("unreadable")
				}
			} else {
				buildIndexSymbols = func(ctx context.Context, root string, files []string, opt syntax.Options, io infer.Options) (*index.Index, []string) {
					publish()
					return symbols(ctx, root, files, opt, io)
				}
			}
			// A Composer change: the rebuild starts, the old index stays.
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			created := filepath.Join(root, "b.php")
			if err := os.WriteFile(created, []byte("<?php class B {}"), 0o644); err != nil {
				t.Fatal(err)
			}
			s.watchedFilesChanged([]fileChange{{URI: "file://" + created, Type: 1}})
			s.buildIndex()
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.indexing || len(s.pending) != 0 {
				t.Fatalf("the rebuild is still in progress: indexing %v, %d changes held back", s.indexing, len(s.pending))
			}
			if fs := s.index.Symbols(created); fs == nil {
				t.Fatal("the change held back during the rebuild was not applied")
			}
		})
	}
}

// An index build replaying a change held back analyzes each open document
// once, whether it finishes or fails.
func TestReplayAnalyzesOnce(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "finishes", true: "fails"}[fail], func(t *testing.T) {
			root := t.TempDir()
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			discover, recovery, slot := discoverIndexFiles, recoverIndex, acquireSlot
			t.Cleanup(func() { discoverIndexFiles, recoverIndex, acquireSlot = discover, recovery, slot })
			recoverIndex = func(run func()) { run() }
			if fail {
				discoverIndexFiles = func([]string, []string) ([]string, error) { return nil, errors.New("unreadable") }
			}
			open := filepath.Join(root, "open.php")
			uri := "file://" + open
			s.docs[uri] = &document{uri: uri, path: open, text: []byte("<?php"), lines: syntax.NewLineIndex([]byte("<?php")), analyzed: -1}
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			created := filepath.Join(root, "b.php")
			if err := os.WriteFile(created, []byte("<?php class B {}"), 0o644); err != nil {
				t.Fatal(err)
			}
			// With a configuration change held back too.
			config := filepath.Join(root, "custos.json")
			if err := os.WriteFile(config, []byte(`{}`), 0o644); err != nil {
				t.Fatal(err)
			}
			// Held back as a build in progress holds them.
			s.mu.Lock()
			s.pending = []fileChange{{URI: "file://" + created, Type: 1}, {URI: "file://" + config, Type: 1}}
			s.mu.Unlock()
			analyses := 0
			acquireSlot = func(s *Server) { analyses++; slot(s) }
			s.buildIndex()
			if analyses != 1 {
				t.Fatalf("the open document was analyzed %d times", analyses)
			}
		})
	}
}

// A panic replaying the changes held back during an index build still
// leaves the open documents analyzed again, whether it finishes or fails.
func TestReplayPanicStillAnalyzes(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "finishes", true: "fails"}[fail], func(t *testing.T) {
			root := t.TempDir()
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			discover, recovery, read := discoverIndexFiles, recoverIndex, readChanged
			t.Cleanup(func() { discoverIndexFiles, recoverIndex, readChanged = discover, recovery, read })
			recoverIndex = func(run func()) { run() }
			if fail {
				discoverIndexFiles = func([]string, []string) ([]string, error) { return nil, errors.New("unreadable") }
			}
			open := filepath.Join(root, "open.php")
			uri := "file://" + open
			s.docs[uri] = &document{uri: uri, path: open, text: []byte("<?php"), lines: syntax.NewLineIndex([]byte("<?php")), analyzed: -1}
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "b.php"), Type: 1}})
			readChanged = func(string) ([]byte, error) { panic("read") }
			s.buildIndex()
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.docs[uri].analyzed == -1 || s.indexing {
				t.Fatalf("a panic replaying the changes left the documents unanalyzed (indexing %v)", s.indexing)
			}
		})
	}
}

// A folder deleted is one event, for the folder: the files the index held
// under it leave it, but not those of a sibling sharing its name's prefix.
func TestFolderDeleted(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"legacy/a.php", "legacy/deep/b.php", "legacyx/c.php"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("<?php class C"+strings.ReplaceAll(filepath.Base(name), ".php", "")+" {}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if err := os.RemoveAll(filepath.Join(root, "legacy")); err != nil {
		t.Fatal(err)
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "legacy"), Type: 3}})
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, held := range map[string]bool{"legacy/a.php": false, "legacy/deep/b.php": false, "legacyx/c.php": true} {
		if got := s.index.Symbols(filepath.Join(root, name)) != nil; got != held {
			t.Errorf("%s indexed: %v, want %v", name, got, held)
		}
	}
}

// A file the index build leaves out (an excluded or hidden folder, a
// vendor test) stays out when it changes on disk; a vendor class does not.
func TestExcludedFileChanged(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"exclude":["generated"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	held := map[string]bool{
		"generated/a.php":             false,
		"src/generated/b.php":         false,
		".hidden/c.php":               false,
		"vendor/acme/lib/tests/d.php": false,
		"vendor/acme/lib/src/e.php":   true,
		"src/f.php":                   true,
	}
	var changes []fileChange
	for name := range held {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
			t.Fatal(err)
		}
		changes = append(changes, fileChange{URI: "file://" + path, Type: 1})
	}
	s.watchedFilesChanged(changes)
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, want := range held {
		if got := s.index.Symbols(filepath.Join(root, name)) != nil; got != want {
			t.Errorf("%s indexed: %v, want %v", name, got, want)
		}
	}
}

// A document the index build never reads (a template, a file in an excluded
// folder) leaves the index when it closes, saved or not, whatever rules run.
func TestClosedOutOfScopeLeavesTheIndex(t *testing.T) {
	for _, name := range []string{"view.phtml", "generated/a.php"} {
		for _, flow := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s flow %v", name, flow), func(t *testing.T) {
				root := t.TempDir()
				if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"exclude":["generated"]}`), 0o644); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				const text = "<?php class Template {}"
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
				rules := map[bool]analysis.Rule{false: unknownFuncRule{}, true: untrustedshellcommand.New()}
				s := whiteBox(t, root, io.Discard, rules[flow])
				uri := "file://" + path
				s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), lines: syntax.NewLineIndex([]byte(text)), analyzed: -1}
				if !s.beginIndexing() {
					t.Fatal("index not requested")
				}
				s.buildIndex() // indexes the open buffer
				if s.index.Symbols(path) == nil {
					t.Fatal("the open buffer was not indexed: the test proves nothing")
				}
				s.close(uri)
				waitFileChanges(t, s)
				s.mu.Lock()
				defer s.mu.Unlock()
				if s.index.Symbols(path) != nil {
					t.Fatal("a closed document the build never reads stayed in the index")
				}
			})
		}
	}
}

// Closing a template the index build never reads, which declares nothing,
// builds nothing again: no other file can have read anything of it.
func TestClosingATemplateDeclaringNothing(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	path := filepath.Join(root, "view.phtml")
	const text = "<?php echo $title; ?><p>body</p>"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	builds := 0
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	defer s.setFlowBuilder(nil)
	// Opened untouched, edited, saved and read saved at a pause, changed on
	// disk while open, or edited and not saved.
	for _, tc := range []struct {
		buffer, disk string
		edits        uint64
	}{{text, text, 0}, {text, text, 1}, {text, text + "<p>checkout</p>", 0}, {text + "<p>unsaved</p>", text, 1}} {
		if err := os.WriteFile(path, []byte(tc.disk), 0o644); err != nil {
			t.Fatal(err)
		}
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(tc.buffer), revision: tc.edits}
		s.indexDoc(uri)
		s.reindexDoc(uri)
		builds = 0
		s.close(uri)
		waitFileChanges(t, s)
		if builds != 0 {
			t.Fatalf("%+v: closing a template declaring nothing ran %d flow builds", tc, builds)
		}
	}
}

// Saving an open document the index build leaves out changes nothing the
// views read: no flow build, no analysis of the others.
func TestSavingAnOpenFileOutOfScope(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":["src"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "tests", "FooTest.php")
	for _, dir := range []string{filepath.Dir(path), filepath.Join(root, "src")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const text = "<?php class FooTest {}"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), lines: syntax.NewLineIndex([]byte(text)), analyzed: -1}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex() // indexes the open buffer
	s.mu.Lock()
	epoch, generation := s.flowEpoch, s.diskGeneration
	s.mu.Unlock()
	s.watchedFilesChanged([]fileChange{{URI: uri, Type: 2}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flowEpoch != epoch || s.diskGeneration != generation || s.index.Symbols(path) == nil {
		t.Fatalf("saving an open document out of scope changed what the views read: epoch %v, disk %v, held %v", s.flowEpoch != epoch, s.diskGeneration != generation, s.index.Symbols(path) != nil)
	}
}

// A folder renamed is two events, for the folders: the files move in the
// index. A file deleted that no watched name or folder holds counts for
// nothing.
func TestFolderRenamed(t *testing.T) {
	root := t.TempDir()
	old, renamed := filepath.Join(root, "legacy"), filepath.Join(root, "old")
	if err := os.MkdirAll(filepath.Join(old, "generated"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.php", "generated/b.php"} {
		if err := os.WriteFile(filepath.Join(old, name), []byte("<?php class C {}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"exclude":["generated"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if err := os.Rename(old, renamed); err != nil {
		t.Fatal(err)
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + old, Type: 3}, {URI: "file://" + renamed, Type: 1}})
	s.mu.Lock()
	for name, want := range map[string]bool{"legacy/a.php": false, "old/a.php": true, "old/generated/b.php": false} {
		if got := s.index.Symbols(filepath.Join(root, name)) != nil; got != want {
			t.Errorf("%s indexed: %v, want %v", name, got, want)
		}
	}
	generation := s.diskGeneration
	s.mu.Unlock()
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "debug.log"), Type: 3}, {URI: "file://" + filepath.Join(root, "empty"), Type: 1}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.diskGeneration != generation {
		t.Fatal("a log file deleted counted as a change the views read")
	}
}

// A file a project path names, which is not a PHP file, is indexed again
// when it changes on disk, as the build reads it.
func TestListedFileChanged(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "helpers.inc")
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","helpers.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("<?php function before() {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if err := os.WriteFile(path, []byte("<?php function after() {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(watchedBases(s.cfg, root), "helpers.inc") {
		t.Fatal("the client is not asked to report the listed file")
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + path, Type: 2}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Functions) != 1 || fs.Functions[0].FQN != "after" {
		t.Fatalf("the listed file was not indexed again: %v", fs)
	}
}

// Changing the files the index build reads (paths, exclude) builds the index
// again.
func TestScopeChangeRebuildsTheIndex(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "generated", "a.php")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("<?php class A {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if s.index.Symbols(path) == nil {
		t.Fatal("not indexed before: the test proves nothing")
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"exclude":["generated"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	before := s.index
	s.mu.Unlock()
	if err := s.configure(); err != nil { // builds it again on its own
		t.Fatal(err)
	}
	deadline := time.Now().Add(testbudget.Of(10 * time.Second))
	for {
		s.mu.Lock()
		ix, indexing := s.index, s.indexing
		s.mu.Unlock()
		if ix != before && !indexing {
			if ix.Symbols(path) != nil {
				t.Fatal("the rebuilt index holds an excluded file")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("excluding a folder did not build the index again")
		}
		time.Sleep(time.Millisecond)
	}
}

// The folders created in a batch take what the index build reads under
// them, each walked once with its parent and only as far as the build
// walks: a project path whose name is excluded elsewhere, a declaration
// stub; not a dependency.
func TestCreatedFolders(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":["src","modules/lib"],"exclude":["lib"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"src", "modules/lib"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	held := map[string]bool{"modules/lib/inner/a.php": true, "src/app/deep/b.php": true, "src/app/ext.stub.php": true, "src/app/lib/c.php": false, "node_modules/pkg/d.php": false}
	for name := range held {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	oldWalk, oldRead := walkCreated, readChanged
	t.Cleanup(func() { walkCreated, readChanged = oldWalk, oldRead })
	var walked []string
	walkCreated = func(scope *project.Scope, dir string) []string {
		walked = append(walked, strings.TrimPrefix(dir, root+string(filepath.Separator)))
		return oldWalk(scope, dir)
	}
	reads := map[string]int{}
	readChanged = func(path string) ([]byte, error) {
		reads[path]++
		return oldRead(path)
	}
	var changes []fileChange
	for _, dir := range []string{"modules/lib/inner", "src/app", "src/app/deep", "src/app/lib", "node_modules", "node_modules/pkg"} {
		changes = append(changes, fileChange{URI: "file://" + filepath.Join(root, dir), Type: 1})
	}
	// The client may report a file created with its folder on its own too.
	deep := filepath.Join(root, "src", "app", "deep", "b.php")
	changes = append(changes, fileChange{URI: "file://" + deep, Type: 1})
	s.watchedFilesChanged(changes)
	if !slices.Equal(walked, []string{"modules/lib/inner", "src/app"}) {
		t.Fatalf("walked %v", walked)
	}
	if reads[deep] != 1 {
		t.Fatalf("a file reported with its folder was read %d times", reads[deep])
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for name, want := range held {
		if got := s.index.Symbols(filepath.Join(root, name)) != nil; got != want {
			t.Errorf("%s indexed: %v, want %v", name, got, want)
		}
	}
}

// The names watched follow the configuration: a file listed later is
// watched from then on.
func TestWatchersFollowTheConfiguration(t *testing.T) {
	root := t.TempDir()
	var out strings.Builder
	s := whiteBox(t, root, &out, untrustedshellcommand.New())
	s.registerWatchers()
	s.registerWatchers() // the same names: nothing sent
	if n := strings.Count(out.String(), "client/registerCapability"); n != 1 || strings.Contains(out.String(), "helpers.inc") {
		t.Fatalf("registered %d times: %s", n, out.String())
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","lib/helpers.inc","bin/console"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "client/unregisterCapability") || !strings.Contains(out.String(), `"**/helpers.inc"`) || !strings.Contains(out.String(), `"**/console"`) {
		t.Fatalf("a file listed later is not watched: %s", out.String())
	}
	// The new watchers come before the old ones go.
	sent := out.String()
	register, unregister := strings.LastIndex(sent, "client/registerCapability"), strings.Index(sent, "client/unregisterCapability")
	if register > unregister || !strings.Contains(sent[register:], `"id":"custos-watch-2"`) || !strings.Contains(sent[unregister:], `"id":"custos-watch-1"`) {
		t.Fatalf("watchers replaced out of order: %s", sent)
	}
}

// A folder created or deleted as one event, holding what the configuration
// or the format settings read, counts as a change of it.
func TestFolderHoldingConfiguration(t *testing.T) {
	root := t.TempDir()
	rules := filepath.Join(root, "rules", "custom.rules")
	if !touches([]string{rules}, []fileChange{{URI: "file://" + filepath.Join(root, "rules"), Type: 3}}) || touches([]string{rules}, []fileChange{{URI: "file://" + filepath.Join(root, "rul"), Type: 3}}) {
		t.Fatal("a folder holding a configuration input is not one of its changes")
	}
	for name, want := range map[string]bool{"styled/deep/.editorconfig": true, "plain/a.php": false, "deps/node_modules/x/.editorconfig": false, "deps/vendor/x/.editorconfig": false, "vendor/acme/.editorconfig": false} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(root, strings.Split(name, "/")[0])
		if got := formatChanges(testConfig(root), nil, []fileChange{{URI: "file://" + dir, Type: 1}}); got != want {
			t.Errorf("%s created: format settings changed %v, want %v", name, got, want)
		}
	}
}

// A project that lies itself under a folder named vendor still follows its
// format settings.
func TestFormatFolderInAProjectUnderVendor(t *testing.T) {
	root := filepath.Join(t.TempDir(), "vendor", "acme", "pkg")
	if err := os.MkdirAll(filepath.Join(root, "styled"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "styled", ".editorconfig"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !formatChanges(testConfig(root), nil, []fileChange{{URI: "file://" + filepath.Join(root, "styled"), Type: 1}}) {
		t.Fatal("a folder created with format settings in a project under vendor/ is ignored")
	}
}

// waitIndex waits for a background index build to publish an index.
func waitIndex(t *testing.T, s *Server) *index.Index {
	t.Helper()
	deadline := time.Now().Add(testbudget.Of(10 * time.Second))
	for {
		s.mu.Lock()
		ix, indexing := s.index, s.indexing
		s.mu.Unlock()
		if ix != nil && !indexing {
			return ix
		}
		if time.Now().After(deadline) {
			t.Fatal("no index was built")
		}
		time.Sleep(time.Millisecond)
	}
}

// A folder deleted and created again in one batch holds what is on disk
// now: its files stay, and one gone with the old folder goes.
func TestFolderRecreated(t *testing.T) {
	root := t.TempDir()
	gen := filepath.Join(root, "gen")
	if err := os.MkdirAll(gen, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.php", "b.php"} {
		if err := os.WriteFile(filepath.Join(gen, name), []byte("<?php function "+strings.TrimSuffix(name, ".php")+"(){}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if err := os.Remove(filepath.Join(gen, "b.php")); err != nil {
		t.Fatal(err)
	}
	// Both events in one batch, or the deletion reported after the
	// creation was applied: the folder there now holds what is on disk.
	for _, batch := range [][]fileChange{{{URI: "file://" + gen, Type: 3}, {URI: "file://" + gen, Type: 1}}, {{URI: "file://" + gen, Type: 3}}} {
		s.watchedFilesChanged(batch)
		s.mu.Lock()
		held := s.index.Symbols(filepath.Join(gen, "a.php")) != nil && s.index.Symbols(filepath.Join(gen, "b.php")) == nil
		s.mu.Unlock()
		if !held {
			t.Fatalf("%v: a folder there again does not hold what is on disk", batch)
		}
	}
}

// A build that failed for a missing project path is tried again when the
// path comes, or when the project paths change.
func TestFailedBuildTriedAgain(t *testing.T) {
	for _, fix := range []string{"create", "create its folder", "configure"} {
		t.Run(fix, func(t *testing.T) {
			root := t.TempDir()
			console := filepath.Join(root, "bin", "console")
			if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":["src","bin/console","lib/src"]}`), 0o644); err != nil {
				t.Fatal(err)
			}
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			s.mu.Lock()
			failed := s.index == nil && s.indexFailed
			s.mu.Unlock()
			if !failed {
				t.Fatal("a missing project path did not fail the build")
			}
			switch fix {
			case "create":
				if err := os.MkdirAll(filepath.Join(root, "lib", "src"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Dir(console), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(console, []byte("<?php function console(){}"), 0o644); err != nil {
					t.Fatal(err)
				}
				s.watchedFilesChanged([]fileChange{{URI: "file://" + console, Type: 1}})
			case "create its folder":
				// Its parent alone: the build would fail again.
				if err := os.MkdirAll(filepath.Join(root, "lib"), 0o755); err != nil {
					t.Fatal(err)
				}
				builds := s.indexGeneration
				s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "lib"), Type: 1}})
				if s.indexGeneration != builds {
					t.Fatal("a folder still missing the project path built the index again")
				}
				// The path there, another still missing: as well.
				if err := os.MkdirAll(filepath.Join(root, "lib", "src"), 0o755); err != nil {
					t.Fatal(err)
				}
				s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "lib", "src"), Type: 1}})
				if s.indexGeneration != builds {
					t.Fatal("a project path created while another is missing built the index again")
				}
				if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":["src","lib/src"]}`), 0o644); err != nil {
					t.Fatal(err)
				}
				s.mu.Lock()
				s.cfg.Paths = []string{"src", "lib/src"}
				s.mu.Unlock()
				s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(root, "lib"), Type: 1}})
			case "configure":
				if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":["src"]}`), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := s.configure(); err != nil {
					t.Fatal(err)
				}
			}
			waitIndex(t, s)
		})
	}
}

// A file reported twice in a batch (by two watchers) is read once; format
// settings of a dependency are not the project's.
func TestFileReportedTwice(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php function a(){}"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := readChanged
	t.Cleanup(func() { readChanged = old })
	reads := 0
	readChanged = func(p string) ([]byte, error) {
		reads++
		return old(p)
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + path, Type: 1}, {URI: "file://" + path, Type: 1}})
	if reads != 1 {
		t.Fatalf("a file reported twice was read %d times", reads)
	}
	if formatChanges(testConfig(root), nil, []fileChange{{URI: "file://" + filepath.Join(root, "node_modules", "x", ".editorconfig"), Type: 1}}) {
		t.Fatal("a dependency's format settings count as the project's")
	}
	if !formatChanges(testConfig(root), nil, []fileChange{{URI: "file://" + filepath.Join(root, ".editorconfig"), Type: 2}}) {
		t.Fatal("the project's format settings do not count")
	}
}

// A configuration stored while the watchers are being registered is the
// one whose names they watch.
func TestWatchersRegisteredDuringAConfiguration(t *testing.T) {
	root := t.TempDir()
	var out strings.Builder
	s := whiteBox(t, root, &out, untrustedshellcommand.New())
	old := watchedNames
	t.Cleanup(func() { watchedNames = old })
	calls := 0
	watchedNames = func(cfg *config.Config, root string) []string {
		calls++
		if calls == 1 { // configure stores another configuration meanwhile
			s.mu.Lock()
			next := *s.cfg
			next.Paths = []string{".", "bin/console"}
			s.cfg = &next
			s.mu.Unlock()
		}
		return old(cfg, root)
	}
	s.registerWatchers()
	if !strings.Contains(out.String(), `"**/console"`) {
		t.Fatalf("the watchers follow the configuration read before: %s", out.String())
	}
}

// A change reported on a folder (some clients do on a save in it) reads
// no file the index holds already; format settings count where the
// analysis reads files: not in a folder named vendor, but in a vendor-dir
// under another name the analysis walks.
func TestFolderChangedAndVendorNames(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "composer.json"), []byte(`{"config":{"vendor-dir":"deps"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "a.php"), []byte("<?php class A {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.mu.Lock()
	ix, cfg := s.index, s.cfg
	s.mu.Unlock()
	if got := replacedFiles(ix, indexScope(cfg), []string{filepath.Join(root, "src")}, map[string]bool{}); len(got) != 0 {
		t.Fatalf("a folder changed, its files the same: %v", got)
	}
	for name, want := range map[string]bool{"src/.editorconfig": true, "vendor/.editorconfig": false, "deps/acme/.editorconfig": true, "vendor-bin/cs/vendor/x/.editorconfig": false} {
		if got := formatChanges(testConfig(root), nil, []fileChange{{URI: "file://" + filepath.Join(root, name), Type: 2}}); got != want {
			t.Errorf("%s changed: format settings changed %v, want %v", name, got, want)
		}
	}
}

// testConfig is a configuration of root over paths ("." without), with
// the default exclusions.
func testConfig(root string, paths ...string) *config.Config {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	return &config.Config{Root: root, Paths: paths, Exclude: config.DefaultExclude}
}

// Format settings count in a folder holding a project path, or one the
// analysis walk of a project path enters: a project path below a folder
// named vendor is the project's, its siblings there are not.
func TestFormatSettingsOfProjectPaths(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		paths   []string
		changed string
		want    bool
	}{
		{[]string{"packages/vendor/acme"}, "packages/vendor/acme/.editorconfig", true},
		{[]string{"packages/vendor/acme"}, "packages/vendor/.editorconfig", true},
		{[]string{"packages/vendor/acme"}, "packages/vendor/other/.editorconfig", false},
		{[]string{"vendor/me/pkg"}, "vendor/me/pkg/.editorconfig", true},
		{[]string{"."}, "../.editorconfig", true},
		{[]string{"."}, "../other/.editorconfig", false},
		{[]string{"."}, "node_modules/x/.editorconfig", false},
		{[]string{"."}, "lib/.git/.editorconfig", false},
	} {
		path := filepath.Join(root, filepath.FromSlash(tc.changed))
		if got := formatChanges(testConfig(root, tc.paths...), nil, []fileChange{{URI: "file://" + path, Type: 2}}); got != tc.want {
			t.Errorf("paths %v, %s changed: %v, want %v", tc.paths, tc.changed, got, tc.want)
		}
	}
	// A folder created above a project path: walked down to it only.
	for name, want := range map[string]bool{"packages/vendor/acme/.editorconfig": true, "packages/vendor/other/.editorconfig": false} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if got := formatChanges(testConfig(root, "packages/vendor/acme"), nil, []fileChange{{URI: "file://" + filepath.Join(root, "packages"), Type: 1}}); got != want {
				t.Fatalf("packages created holding %s: %v, want %v", name, got, want)
			}
		})
	}
}

// An open document outside the project paths is analyzed: the settings
// above it count. Other formatters' files count at the configuration root
// only, where they are read.
func TestFormatSettingsOfOpenDocuments(t *testing.T) {
	root := t.TempDir()
	cfg := testConfig(root, "src")
	doc := filepath.Join(root, "tests", "FooTest.php")
	change := func(name string) []fileChange {
		return []fileChange{{URI: "file://" + filepath.Join(root, filepath.FromSlash(name)), Type: 2}}
	}
	if formatChanges(cfg, nil, change("tests/.editorconfig")) || !formatChanges(cfg, []string{doc}, change("tests/.editorconfig")) {
		t.Fatal("settings above an open document outside the paths told wrong")
	}
	if !formatChanges(cfg, nil, change("pint.json")) || formatChanges(cfg, nil, change("src/pint.json")) {
		t.Fatal("another formatter's settings told wrong")
	}
	// A folder created holding one: walked down to the open document.
	if err := os.MkdirAll(filepath.Join(root, "tests", "unit"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tests", "unit", ".editorconfig"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	created := []fileChange{{URI: "file://" + filepath.Join(root, "tests"), Type: 1}}
	if formatChanges(cfg, nil, created) || !formatChanges(cfg, []string{filepath.Join(root, "tests", "unit", "A.php")}, created) {
		t.Fatal("a folder created above an open document told wrong")
	}
}

// A change of how files parse (the PHP version, short open tags) builds the
// index and the summaries again: those in use were read the old way.
func TestParseOptionsChangeRebuildsTheIndex(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "legacy.php")
	if err := os.WriteFile(path, []byte("<? function legacy() {} ?>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"shortOpenTag":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.mu.Lock()
	before := s.index
	s.flow = &flow.Snapshot{} // summaries read the old way
	s.mu.Unlock()
	if fs := before.Symbols(path); fs != nil && len(fs.Functions) != 0 {
		t.Fatal("short open tags read as PHP while off")
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"shortOpenTag":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	stale := s.flow != nil
	s.mu.Unlock()
	if stale {
		t.Fatal("summaries read the old way stay in use")
	}
	deadline := time.Now().Add(testbudget.Of(10 * time.Second))
	for {
		s.mu.Lock()
		ix, indexing := s.index, s.indexing
		s.mu.Unlock()
		if ix != nil && ix != before && !indexing {
			if fs := ix.Symbols(path); fs == nil || len(fs.Functions) != 1 {
				t.Fatal("the rebuilt index does not read short open tags")
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("turning short open tags on did not build the index again")
		}
		time.Sleep(time.Millisecond)
	}
}

// With no flow nor complexity rule, the index still serves the semantic
// rules: an open document's buffer is indexed at each analysis, with no
// flow bookkeeping left behind.
func TestBufferIndexedWithoutFlow(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php function before(){}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if s.flowEnabled() {
		t.Fatal("the rule runs flow")
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php function after(){}"}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Functions) != 1 || fs.Functions[0].FQN != "after" {
		t.Fatal("the buffer is not indexed")
	}
	if len(s.flowTypedStates) != 0 {
		t.Fatalf("flow states recorded with no flow: %v", s.flowTypedStates)
	}
}

// Without flow, a buffer edit that changes declarations analyzes the other
// open documents again (they read them); one that does not, only itself.
func TestBufferDeclarationsWithoutFlowReanalyze(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for path, text := range map[string]string{a: "<?php class A {}", b: "<?php new A;"} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://" + b, LanguageID: "php", Version: 1, Text: "<?php new A;"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://" + a, LanguageID: "php", Version: 1, Text: "<?php class A {}"}})
	for _, tc := range []struct {
		text  string
		again bool
	}{{"<?php class A { /* body */ }", false}, {"<?php abstract class A {}", true}} {
		s.mu.Lock()
		s.docs["file://"+b].analyzed = -5
		s.docs["file://"+a].text = []byte(tc.text)
		s.mu.Unlock()
		// The document edited is analyzed, then the pause ends: the others
		// are analyzed on the file event worker, held back here.
		release := make(chan struct{})
		old := acquireSlot
		t.Cleanup(func() { acquireSlot = old })
		calls := 0
		acquireSlot = func(s *Server) {
			if calls++; calls > 1 {
				<-release
			}
			old(s)
		}
		returned := make(chan struct{})
		go func() {
			s.analyzeChanged("file://" + a)
			close(returned)
		}()
		select {
		case <-returned:
		case <-time.After(testbudget.Of(5 * time.Second)):
			close(release)
			t.Fatal("the pause waited for the other documents")
		}
		close(release)
		waitFileChanges(t, s)
		acquireSlot = old
		s.mu.Lock()
		again := s.docs["file://"+b].analyzed != -5
		s.mu.Unlock()
		if again != tc.again {
			t.Fatalf("%q: the other document analyzed again %v, want %v", tc.text, again, tc.again)
		}
	}
}

// With an index, closing a document whose edits the index held (a file
// the build reads, not named .php) returns before the documents are
// analyzed again.
func TestClosingAnEditedTemplateReturnsFirst(t *testing.T) {
	for name, rule := range map[string]analysis.Rule{"semantic": abstractclassinstantiation.New(), "flow": untrustedshellcommand.New()} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","view.inc"]}`), 0o644); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "view.inc")
			if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
				t.Fatal(err)
			}
			s := whiteBox(t, root, io.Discard, rule)
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			uri, other := "file://"+path, "file://"+filepath.Join(root, "other.php")
			s.open(didOpenParams{TextDocument: textDocumentItem{URI: other, LanguageID: "php", Version: 1, Text: "<?php"}})
			s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php class Unsaved {}"}})
			waitFileChanges(t, s) // the refresh the opens queued reads the seam swapped below
			s.mu.Lock()
			s.docs[other].analyzed = -5
			s.mu.Unlock()
			release := make(chan struct{})
			released := false
			old := acquireSlot
			t.Cleanup(func() {
				if !released {
					close(release)
				}
				acquireSlot = old
			})
			acquireSlot = func(s *Server) {
				<-release
				old(s)
			}
			closed := make(chan struct{})
			go func() {
				s.close(uri)
				close(closed)
			}()
			select {
			case <-closed:
			case <-time.After(testbudget.Of(5 * time.Second)):
				t.Fatal("closing waited for the documents to be analyzed again")
			}
			close(release)
			released = true
			waitFileChanges(t, s)
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.docs[other].analyzed == -5 || s.index.Symbols(path) != nil && len(s.index.Symbols(path).Classes) != 0 {
				t.Fatal("the close did not restore the index and analyze the documents again")
			}
		})
	}
}

// Opening a file the index does not hold, declaring nothing, changes no
// declaration: the other documents are not analyzed again, and the one
// opened is analyzed before any other would be.
func TestOpeningAnUnindexedFileWithoutFlow(t *testing.T) {
	root := t.TempDir()
	b := filepath.Join(root, "b.php")
	if err := os.WriteFile(b, []byte("<?php new A;"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://" + b, LanguageID: "php", Version: 1, Text: "<?php new A;"}})
	s.mu.Lock()
	s.docs["file://"+b].analyzed = -5
	s.mu.Unlock()
	fresh := "file://" + filepath.Join(root, "new0.php")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: fresh, LanguageID: "php", Version: 1, Text: "<?php echo 1;"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs["file://"+b].analyzed != -5 {
		t.Fatal("opening a file declaring nothing analyzed the others again")
	}
	if s.docs[fresh].analyzed != 1 {
		t.Fatal("the file opened was not analyzed")
	}
}

// A batch that panics partway, some changes applied, still has the
// documents analyzed again.
func TestFileChangesPanicStillAnalyzes(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php function a(){}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	doc := "file://" + filepath.Join(root, "b.php")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: doc, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.mu.Lock()
	s.docs[doc].analyzed = -5
	s.mu.Unlock()
	old := readChanged
	t.Cleanup(func() { readChanged = old })
	readChanged = func(string) ([]byte, error) { panic("unreadable") }
	s.queueFileChanges([]fileChange{{URI: "file://" + path, Type: 2}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[doc].analyzed == -5 {
		t.Fatal("a batch that panicked left the documents as analyzed before")
	}
}

// Without flow, closing a template open under two URIs keeps the buffer
// the other one holds indexed, not the saved file.
func TestClosingOneOfTwoURIsWithoutFlow(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","view.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "view.inc")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	first, second := "file://"+path, "file://localhost"+path
	for _, uri := range []string{first, second} {
		s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php class Unsaved {}"}})
	}
	s.close(first)
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 {
		t.Fatal("closing one URI dropped the buffer the other holds")
	}
}

// An edit replacing a document's text under s.mu alone races with no
// install reading it (run under -race).
func TestIndexPlainReadsTheTextLocked(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + filepath.Join(root, "a.php")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php class A {}"}})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 200 {
			s.mu.Lock()
			s.docs[uri].text = []byte(fmt.Sprintf("<?php class A%d {}", i))
			s.mu.Unlock()
		}
	}()
	for range 200 {
		s.indexPlain(uri)
	}
	<-done
	// And the last text written is the one indexed once the edits end.
	s.indexPlain(uri)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(filepath.Join(root, "a.php")); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "A199" {
		t.Fatal("the buffer indexed is not the last one written")
	}
}

// One path open under two URIs with different texts: the full flow build
// and an index rebuild index the buffer every change takes (see
// preferred), whatever the map order.
func TestTwoURIsIndexTheSameBuffer(t *testing.T) {
	old := FlowDelay
	FlowDelay = time.Hour
	t.Cleanup(func() { FlowDelay = old })
	for _, flowOn := range []bool{true, false} {
		root := t.TempDir()
		path := filepath.Join(root, "a.php")
		if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
			t.Fatal(err)
		}
		rules := []analysis.Rule{abstractclassinstantiation.New()}
		if flowOn {
			rules = []analysis.Rule{untrustedshellcommand.New()}
		}
		s := whiteBox(t, root, io.Discard, rules...)
		s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://" + path, LanguageID: "php", Version: 1, Text: "<?php class First {}"}})
		s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://localhost" + path, LanguageID: "php", Version: 1, Text: "<?php class Second {}"}})
		seen := map[string]int{}
		for range 40 {
			if flowOn {
				if s.index == nil {
					s.beginIndexing()
					s.buildIndex()
				}
				s.refreshFlow()
			} else {
				if !s.beginIndexing() {
					t.Fatal("index not requested")
				}
				s.buildIndex()
			}
			s.mu.Lock()
			seen[s.index.Symbols(path).Classes[0].FQN]++
			s.mu.Unlock()
		}
		if len(seen) != 1 {
			t.Errorf("flow %v: indexed %v; every change takes the same buffer", flowOn, seen)
		}
	}
}

// With summaries, closing one of two URIs of a file no disk event reads
// keeps indexed the buffer the other holds, unsaved.
func TestClosingOneURIKeepsTheOtherBufferWithFlow(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","view.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "view.inc")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	first, second := "file://"+path, "file://localhost"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: first, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: second, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.reindexDoc(first)
	// The second buffer changes, not indexed yet: the close comes first.
	s.mu.Lock()
	s.docs[second].text = []byte("<?php class Unsaved {}")
	s.mu.Unlock()
	s.close(first)
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 {
		t.Fatal("closing one URI dropped the buffer the other holds")
	}
}

// The change a close of one of two URIs queues, applied once that URI is
// open again, indexes the buffer every other install takes (none opened
// or edited here: the smallest URI's), not the one it names.
func TestDiskEventIndexesTheBufferOthersTake(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	first, second := "file://"+path, "file://localhost"+path
	s.mu.Lock()
	s.docs[first] = &document{uri: first, path: path, text: []byte("<?php class First {}")}
	s.docs[second] = &document{uri: second, path: path, text: []byte("<?php class Second {}")}
	s.mu.Unlock()
	s.queueFileChanges([]fileChange{{URI: second, Type: 2, closed: true}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "First" {
		t.Errorf("indexed %+v, want the buffer of %s", fs, first)
	}
}

// One path open under two URIs: once an edit indexed one buffer, every
// later install of the path (a file read again, a close's change, a
// rebuild) takes that buffer, not the other.
func TestTwoURIsKeepTheBufferEdited(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	first, second := "file://"+path, "file://localhost"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: first, LanguageID: "php", Version: 1, Text: "<?php class First {}"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: second, LanguageID: "php", Version: 1, Text: "<?php"}})
	var p didChangeParams
	p.TextDocument = versionedTextDocumentIdentifierInt{URI: second, Version: 2}
	p.ContentChanges = append(p.ContentChanges, struct {
		Range *lspRange `json:"range"`
		Text  string    `json:"text"`
	}{Text: "<?php class Second {}"})
	s.change(p)
	s.indexPlain(second)
	s.mu.Lock()
	text, _ := s.openBuffer(path)
	uris := s.bufferURIs()
	s.mu.Unlock()
	if string(text) != "<?php class Second {}" {
		t.Errorf("a file read again takes %q, not the buffer edited", text)
	}
	if uris[path] != second {
		t.Errorf("a rebuild takes %s, not the buffer edited", uris[path])
	}
}

// One path open under two URIs: the buffer edited last stays the one taken
// after the pause installs both again, whatever the order of their URIs.
func TestTwoURIsKeepTheBufferEditedAfterThePause(t *testing.T) {
	old := FlowDelay
	FlowDelay = time.Hour
	t.Cleanup(func() { FlowDelay = old })
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	first, second := "file://"+path, "file://localhost"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: first, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: second, LanguageID: "php", Version: 1, Text: "<?php"}})
	edit := func(uri, text string) {
		var p didChangeParams
		p.TextDocument = versionedTextDocumentIdentifierInt{URI: uri, Version: 2}
		p.ContentChanges = append(p.ContentChanges, struct {
			Range *lspRange `json:"range"`
			Text  string    `json:"text"`
		}{Text: text})
		s.change(p)
	}
	edit(second, "<?php class Second {}")
	edit(first, "<?php class First {}")
	// The pause installs the documents in the order of their URIs.
	s.reindexDoc(first)
	s.reindexDoc(second)
	s.mu.Lock()
	text, _ := s.openBuffer(path)
	s.mu.Unlock()
	if string(text) != "<?php class First {}" {
		t.Errorf("after the pause a file read again takes %q, not the buffer edited last", text)
	}
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "First" {
		t.Errorf("after the pause the index holds %+v, not the buffer edited last", fs)
	}
}

// With no summary rule, the installs of a path open under two URIs, in any
// order, index the buffer edited last.
func TestTwoURIsKeepTheBufferEditedWithoutFlow(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	first, second := "file://"+path, "file://localhost"+path
	s.mu.Lock()
	s.docs[first] = &document{uri: first, path: path, text: []byte("<?php class First {}")}
	s.docs[second] = &document{uri: second, path: path, text: []byte("<?php class Second {}")}
	s.touch(s.docs[first])
	s.mu.Unlock()
	s.indexPlain(first)
	s.indexPlain(second)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "First" {
		t.Errorf("the index holds %+v, not the buffer edited last", fs)
	}
}

// A full flow build installs a path still open under another URI once the
// URI it listed closed: the build reads that buffer, not the disk.
func TestFlowBuildInstallsAPathByAnyURI(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	second := "file://localhost" + path
	s.mu.Lock()
	s.docs[second] = &document{uri: second, path: path, text: []byte("<?php class Second {}")}
	s.mu.Unlock()
	fs, text, ok, _ := s.installBuffer(s.index, s.cfg, path)
	if !ok || string(text) != "<?php class Second {}" || len(fs.Classes) != 1 {
		t.Fatalf("installed %v %q, want the buffer of %s", ok, text, second)
	}
}

// Opening a file again under another URI (a peek at its saved text) keeps
// indexed the buffer already open, edited and unsaved: only an edit
// switches.
func TestOpeningASecondViewKeepsTheBufferEdited(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	first, second := "file://localhost"+path, "file://"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: first, LanguageID: "php", Version: 1, Text: "<?php class Edited {}"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: second, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Edited" {
		t.Errorf("the index holds %+v, not the buffer open first", fs)
	}
}

// Closing one of two URIs of a path keeps what the path's buffer was read
// as (typed states, the runs since): the other URI holds it open.
func TestClosingOneURIKeepsThePathsFlowState(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, untrustedshellcommand.New())
	path := "/p/a.inc"
	first, second := "file://"+path, "file://localhost"+path
	s.mu.Lock()
	s.docs[first] = &document{uri: first, path: path, text: []byte("<?php")}
	s.docs[second] = &document{uri: second, path: path, text: []byte("<?php")}
	s.flowTypedStates = map[string][]typedState{path: {{}}}
	s.flowSince = map[string]typedSince{path: {runs: 1}}
	s.flowEdited = map[string]*index.FileSymbols{path: {Path: path}}
	s.mu.Unlock()
	s.close(first)
	s.mu.Lock()
	defer s.mu.Unlock()
	_, since := s.flowSince[path]
	if len(s.flowTypedStates[path]) != 1 || !since || s.flowEdited[path] == nil {
		t.Error("closing one URI dropped the flow state of the path the other holds")
	}
}

// Views of one path opened, edited, closed and opened again: the buffer
// indexed is that of the view still open edited (or opened first) last.
func TestClosingTheViewEditedLastFallsBackToTheOneBefore(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	a, b := "file://localhost"+path, "file://"+path
	edit := func(uri, text string) {
		var p didChangeParams
		p.TextDocument = versionedTextDocumentIdentifierInt{URI: uri, Version: 2}
		p.ContentChanges = append(p.ContentChanges, struct {
			Range *lspRange `json:"range"`
			Text  string    `json:"text"`
		}{Text: text})
		s.change(p)
	}
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: a, LanguageID: "php", Version: 1, Text: "<?php"}})
	edit(a, "<?php class Edited {}")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: b, LanguageID: "php", Version: 1, Text: "<?php"}})
	edit(b, "<?php class Other {}")
	s.close(b)
	waitFileChanges(t, s)
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: b, LanguageID: "php", Version: 1, Text: "<?php"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	text, _ := s.openBuffer(path)
	s.mu.Unlock()
	if string(text) != "<?php class Edited {}" {
		t.Errorf("the buffer taken is %q, not the one of the view edited last still open", text)
	}
	s.mu.Lock()
	fs := s.index.Symbols(path)
	s.mu.Unlock()
	if fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Edited" {
		t.Errorf("the index holds %+v, not the view edited last still open", fs)
	}
}

// The first view of a path closed, a view opened beside the remaining one
// stays below it: the one open longer keeps its buffer indexed.
func TestReopeningBesideTheRemainingViewKeepsIt(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	x, y := "file://"+path, "file://localhost"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: x, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: y, LanguageID: "php", Version: 1, Text: "<?php class Unsaved {}"}})
	s.close(x)
	waitFileChanges(t, s)
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: x, LanguageID: "php", Version: 1, Text: "<?php"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	text, _ := s.openBuffer(path)
	fs := s.index.Symbols(path)
	s.mu.Unlock()
	if string(text) != "<?php class Unsaved {}" {
		t.Errorf("the buffer taken is %q, not the one of the view open longer", text)
	}
	if fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Unsaved" {
		t.Errorf("the index holds %+v, not the view open longer", fs)
	}
}

// A view opened again with no close (outside the protocol), with the same
// text: it keeps its rank (the view edited last stays the one indexed) and
// its edits.
func TestOpeningAViewAgainKeepsItsRank(t *testing.T) {
	old := Debounce
	Debounce = time.Hour
	t.Cleanup(func() { Debounce = old })
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	a, b := "file://localhost"+path, "file://"+path
	edit := func(uri, text string) {
		var p didChangeParams
		p.TextDocument = versionedTextDocumentIdentifierInt{URI: uri, Version: 2}
		p.ContentChanges = append(p.ContentChanges, struct {
			Range *lspRange `json:"range"`
			Text  string    `json:"text"`
		}{Text: text})
		s.change(p)
	}
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: a, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: b, LanguageID: "php", Version: 1, Text: "<?php"}})
	edit(b, "<?php class Other {}")
	// Edited last, a debounce pending when the view is opened again.
	edit(a, "<?php class Edited {}")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: a, LanguageID: "php", Version: 3, Text: "<?php class Edited {}"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Edited" {
		t.Errorf("the index holds %+v, not the view edited last, opened again", fs)
	}
	if s.docs[a].revision == 0 {
		t.Error("a view edited, then opened again with its text, counts as never edited")
	}
}

// A view never edited opened again with the same text counts as never
// edited, and leaves the view indexed as it was; with another text, it
// counts as edited, and is indexed.
func TestOpeningAViewAgainWithTheSameText(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	a, b := "file://localhost"+path, "file://"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: a, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: b, LanguageID: "php", Version: 1, Text: "<?php class B {}"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: b, LanguageID: "php", Version: 2, Text: "<?php class B {}"}})
	s.mu.Lock()
	same := s.docs[b].revision
	held := s.index.Symbols(path)
	s.mu.Unlock()
	if same != 0 {
		t.Error("a view opened again with the same text counts as edited")
	}
	if held == nil || len(held.Classes) != 0 {
		t.Errorf("a view opened again with the same text took the index: %+v", held)
	}
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: b, LanguageID: "php", Version: 3, Text: "<?php class Changed {}"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[b].revision == 0 {
		t.Error("a view opened again with another text counts as never edited")
	}
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Changed" {
		t.Errorf("the index holds %+v, not the view opened again with another text", fs)
	}
}

// Views never edited tie on touched: one opened again with its text keeps
// how long it is open, and stays above a view opened after it.
func TestOpeningAViewAgainKeepsHowLongItIsOpen(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	x, y, z := "file://first"+path, "file://localhost"+path, "file://"+path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: x, LanguageID: "php", Version: 1, Text: "<?php"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: y, LanguageID: "php", Version: 1, Text: "<?php class Older {}"}})
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: z, LanguageID: "php", Version: 1, Text: "<?php class Newer {}"}})
	s.close(x)
	waitFileChanges(t, s)
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: y, LanguageID: "php", Version: 2, Text: "<?php class Older {}"}})
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Older" {
		t.Errorf("the index holds %+v, not the view open longer", fs)
	}
}

// formatChanges reports whether changes reconfigure the format settings.
func formatChanges(cfg *config.Config, open []string, changes []fileChange) bool {
	changed, _, _ := formatConfigChanged(cfg, open, nil, changes)
	return changed
}
