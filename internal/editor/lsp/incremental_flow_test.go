package lsp

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"

	"github.com/janalis/custos/internal/inspection/rules/untrustedshellcommand"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

// An edit that keeps a buffer's declarations updates the flow build: other
// documents are analyzed again only when a contract changed, and the
// summaries match a full build. Any other edit rebuilds them.
func TestIncrementalFlowRefresh(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	wrapper := filepath.Join(root, "wrapper.php")
	if err := os.WriteFile(wrapper, []byte("<?php function invoke($arg) { system($arg); }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + wrapper
	s.docs[uri] = &document{path: wrapper, text: []byte("<?php function invoke($arg) { system($arg); }")}
	findings := func() int {
		f := syntax.Parse("main.php", []byte("<?php invoke($_GET['c']);"), syntax.Options{Version: s.cfg.PHP})
		return len(s.engine.Analyze(f))
	}
	edit := func(src string) bool {
		t.Helper()
		s.docs[uri].text = []byte(src)
		return s.reindexDoc(uri)
	}
	// The buffer holds the file as the build read it: nothing to redo.
	opened := s.flowBuild
	if edit("<?php function invoke($arg) { system($arg); }") || s.flowBuild != opened || s.flowSymbols[wrapper] == nil {
		t.Fatal("opening a saved file summarized it again")
	}
	full := s.flowBuild
	if edit("<?php function invoke($arg) { system($arg); /* typing */ }") {
		t.Fatal("an edit changing no contract reanalysed every document")
	}
	if s.flowBuild == full || findings() != 1 {
		t.Fatal("unchanged contract: build not updated or findings lost")
	}
	engine := s.engine
	if !edit("<?php function invoke($arg) { echo $arg; }") || s.engine == engine || findings() != 0 {
		t.Fatal("removing the sink did not republish the summaries")
	}
	sameAsFull := func() {
		t.Helper()
		files := s.flowBuild.Files()
		srcs := make([][]byte, len(files))
		for i, f := range files {
			if f == wrapper {
				srcs[i] = s.docs[uri].text
			}
		}
		if !project.BuildFlow(context.Background(), files, srcs, syntax.Options{Version: s.cfg.PHP}, s.index, s.flow.Options()).Snapshot.Equal(s.flow) {
			t.Fatal("incremental summaries differ from a full build")
		}
	}
	sameAsFull()
	// A changed declaration rebuilds.
	build := s.flowBuild
	if !edit("<?php function invoke($arg, $more = null) { system($arg); }") || s.flowBuild == build || findings() != 1 {
		t.Fatal("declaration change not rebuilt")
	}
	sameAsFull()
	// Another refresh published meanwhile: the update is dropped and the
	// summaries rebuilt.
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, _ *index.Change) (*project.FlowBuild, bool) {
		next, ok := b.Update(ctx, changed, ix)
		s.flowBuild = nil
		return next, ok
	})
	if !edit("<?php function invoke($arg, $more = null) { system($arg); // concurrent\n}") || s.flowBuild == nil {
		t.Fatal("superseded update not rebuilt")
	}
	s.setFlowUpdater(func(context.Context, *project.FlowBuild, map[string][]byte, *index.Index, *index.Change) (*project.FlowBuild, bool) {
		return nil, false
	})
	if !edit("<?php function invoke($arg, $more = null) { system($arg); // refused\n}") {
		t.Fatal("refused update not rebuilt")
	}
}

// A document changed while its analysis waited for a slot is not analyzed
// for the superseded text.
func TestAnalysisSkippedWhenSupersededWhileWaiting(t *testing.T) {
	var out bytes.Buffer
	s := whiteBox(t, t.TempDir(), &out, untrustedshellcommand.New())
	uri := "file:///w/a.php"
	s.docs[uri] = &document{path: "/w/a.php", text: []byte("<?php system($_GET['c']);"), lines: syntax.NewLineIndex([]byte("<?php system($_GET['c']);")), analyzed: -1}
	defer func(f func(*Server)) { acquireSlot = f }(acquireSlot)
	analyzed := false
	acquireSlot = func(s *Server) {
		s.docs[uri].revision++
		s.sem <- struct{}{}
	}
	s.analyzeNow(uri)
	if s.docs[uri].analyzed != -1 || strings.Contains(out.String(), "publishDiagnostics") {
		t.Fatal("superseded analysis published")
	}
	acquireSlot = func(s *Server) { analyzed = true; s.sem <- struct{}{} }
	s.analyzeNow(uri)
	if !analyzed || !strings.Contains(out.String(), "publishDiagnostics") || len(s.sem) != 0 {
		t.Fatal("current analysis not published or slot kept")
	}
}

// An edited document is analyzed before its summaries are updated, and the
// updates run one at a time: an edit arriving meanwhile is summarized once
// the running update ends, and a failed update does not stop the next.
func TestFlowUpdateAfterAnalysis(t *testing.T) {
	root := t.TempDir()
	var out bytes.Buffer
	s := whiteBox(t, root, &out, untrustedshellcommand.New())
	wrapper := filepath.Join(root, "wrapper.php")
	src := []byte("<?php function invoke($arg) { system($arg); }")
	if err := os.WriteFile(wrapper, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + wrapper
	edit := func(text string) {
		s.mu.Lock()
		s.docs[uri] = &document{uri: uri, path: wrapper, text: []byte(text), lines: syntax.NewLineIndex([]byte(text)), analyzed: -1}
		s.mu.Unlock()
	}
	edit(string(src))
	s.reflow(uri) // records the buffer's symbols
	defer s.setFlowUpdater(nil)
	var updates []string
	running := false
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, _ *index.Change) (*project.FlowBuild, bool) {
		if !strings.Contains(out.String(), "publishDiagnostics") {
			t.Error("summaries updated before the document was analyzed")
		}
		if running {
			t.Error("two updates ran at once")
		}
		running = true
		defer func() { running = false }()
		updates = append(updates, string(changed[wrapper]))
		if len(updates) == 1 {
			edit("<?php function invoke($arg) { system($arg); /* later */ }")
			s.reflow(uri) // queued behind the running update
		}
		return b.Update(ctx, changed, ix)
	})
	edit("<?php function invoke($arg) { system($arg); /* typing */ }")
	out.Reset()
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	s.analyzeChanged(uri)
	if len(updates) != 0 || !s.flowPending[uri] {
		t.Fatal("summaries updated before editing paused")
	}
	s.reflowPending()
	if len(updates) != 2 || !strings.Contains(updates[1], "later") || s.reflowing {
		t.Fatalf("updates: %q reflowing=%v", updates, s.reflowing)
	}
	s.setFlowUpdater(func(context.Context, *project.FlowBuild, map[string][]byte, *index.Index, *index.Change) (*project.FlowBuild, bool) {
		panic("update")
	})
	s.reflow(uri)
	if s.reflowing || !strings.Contains(out.String(), "flow update panicked") {
		t.Fatal("failed update left the queue busy or unreported")
	}
}

// A document opened with other text than the saved file updates the build
// the file was summarized in, its declarations changed or not, and rebuilds
// it when the file cannot be read.
func TestOpenedDocumentUpdatesBuild(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		remove     bool
		rebuilt    bool
	}{
		{"same declarations", "<?php function invoke($arg) { echo $arg; }", false, false},
		{"other declarations", "<?php function invoke($arg, $more = null) { system($arg); }", false, false},
		{"unreadable file", "<?php function invoke($arg) { echo $arg; }", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			wrapper := filepath.Join(root, "wrapper.php")
			if err := os.WriteFile(wrapper, []byte("<?php function invoke($arg) { system($arg); }"), 0o644); err != nil {
				t.Fatal(err)
			}
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			if tc.remove {
				if err := os.Remove(wrapper); err != nil {
					t.Fatal(err)
				}
			}
			old := project.BuildFlowOrdered
			defer s.setFlowBuilder(nil)
			builds := 0
			s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
				builds++
				return old(ctx, files, srcs, opt, ix, options, order)
			})
			uri := "file://" + wrapper
			s.docs[uri] = &document{path: wrapper, text: []byte(tc.text)}
			if !s.reindexDoc(uri) || (builds > 0) != tc.rebuilt {
				t.Fatalf("builds=%d", builds)
			}
		})
	}
}

// Once editing pauses, the summaries of every document edited meanwhile are
// updated together.
func TestFlowUpdateAfterPause(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	var uris []string
	for _, name := range []string{"a.php", "b.php"} {
		path := filepath.Join(root, name)
		src := "<?php function " + strings.TrimSuffix(name, ".php") + "($x) { system($x); }"
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		uri := "file://" + path
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(src + " // edited"), lines: syntax.NewLineIndex([]byte(src + " // edited")), analyzed: -1}
		uris = append(uris, uri)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	defer s.setFlowUpdater(nil)
	updated := make(chan string, 4)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, _ *index.Change) (*project.FlowBuild, bool) {
		for path := range changed {
			// Other white-box servers can still have a deferred update. Only
			// this workspace belongs to the pause being measured here.
			if filepath.Dir(path) == root {
				updated <- filepath.Base(path)
			}
		}
		return b.Update(ctx, changed, ix)
	})
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = 20 * time.Millisecond
	for _, uri := range uris {
		s.analyzeChanged(uri)
	}
	var got []string
	for range uris {
		select {
		case path := <-updated:
			got = append(got, path)
		case <-time.After(testbudget.Of(5 * time.Second)):
			t.Fatalf("updated: %v", got)
		}
	}
	if !slices.Equal(got, []string{"a.php", "b.php"}) {
		t.Fatalf("updated: %v", got)
	}
}

// A declaration edit changes what the index answers the other documents'
// analyses: they are analyzed again even when no summary changed.
func TestDeclarationEditRechecksOthers(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	wrapper := filepath.Join(root, "wrapper.php")
	src := "<?php function invoke($arg) { system($arg); }"
	if err := os.WriteFile(wrapper, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + wrapper
	s.docs[uri] = &document{path: wrapper, text: []byte(src)}
	s.reindexDoc(uri)
	defer s.setFlowUpdater(nil)
	var changes []*index.Change
	s.setFlowUpdater(func(_ context.Context, b *project.FlowBuild, _ map[string][]byte, _ *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b, true
	})
	s.docs[uri].text = []byte(src + " // edited")
	if s.reindexDoc(uri) || len(changes) != 1 || changes[0] != nil {
		t.Fatalf("a body edit leaving every summary as it was: changes %v", changes)
	}
	s.docs[uri].text = []byte("<?php function invoke($arg, $more = null) { system($arg); }")
	if !s.reindexDoc(uri) || len(changes) != 2 || changes[1] == nil {
		t.Fatal("a declaration edit did not ask to analyze the other documents again")
	}
}

// A document opened with a body edit is a body edit, though its inferred
// returns rest on a name the project declares (they are dropped from the
// buffer's declarations and the saved file's alike).
func TestOpenedDocumentWithStaleInferredReturns(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php namespace App; function f() { return strlen('x'); } function g($c) { system($c); }"
	for name, text := range map[string]string{"a.php": src, "b.php": "<?php namespace App; function strlen($s) { return 1; }"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if fs := extractSource(s.cfg, path, []byte(src)); len(fs.ReturnDeps) == 0 {
		t.Fatal("the file's returns rest on no name: the test proves nothing")
	}
	defer s.setFlowUpdater(nil)
	var changes []*index.Change
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b.Update(ctx, changed, ix)
	})
	uri := "file://" + path
	s.docs[uri] = &document{path: path, text: []byte(src + " // edited")}
	s.reindexDoc(uri)
	if len(changes) != 1 || changes[0] != nil {
		t.Fatalf("a body edit was taken for a declaration change: %v", changes)
	}
}

// The saved declarations a document opened with other text is compared
// with are those the build read: a buffer declaring the name a saved
// function's inferred return rests on changes that function.
func TestOpenedDocumentComparedWithSavedDeclarations(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php namespace App; function f() { return strlen('x'); } function g($c) { system($c); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	defer s.setFlowUpdater(nil)
	var changes []*index.Change
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	uri := "file://" + path
	s.docs[uri] = &document{path: path, text: []byte(src + " function strlen($s) { return $s->len(); }")}
	s.reindexDoc(uri)
	if len(changes) != 1 || changes[0] == nil || !changes[0].Holds(index.ReadKey{Kind: 'f', Name: "app\\f"}) {
		t.Fatalf("the function whose inferred return the buffer changes is not reached: %v", changes)
	}
}
