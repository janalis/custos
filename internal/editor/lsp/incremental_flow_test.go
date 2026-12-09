package lsp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/testing/testbudget"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/possiblynullaccess"
	"github.com/janalis/custos/internal/inspection/rules/repeatedunicodeprefixscan"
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

// Inferred returns resting on a function the project declares are
// dropped from saved declarations read again as the index holds them now,
// maybe not as the build read them: a document opened with other text than
// its saved file, whose returns rest on one before or after the edit,
// rebuilds the summaries. A later edit updates them.
func TestStaleInferredReturnsRebuild(t *testing.T) {
	const saved = "<?php namespace App; function f() { return strlen('x'); } function g($c) { system($c); }"
	for _, tc := range []struct{ name, other, buffer string }{
		{"declared elsewhere", "<?php namespace App; function strlen($s) { return 1; }", saved + " // edited"},
		{"declared by the buffer", "", saved + " function strlen($s) { return $s->len(); }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			path := filepath.Join(root, "a.php")
			if err := os.WriteFile(path, []byte(saved), 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.other != "" {
				if err := os.WriteFile(filepath.Join(root, "b.php"), []byte(tc.other), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			if fs := extractSource(s.cfg, path, []byte(saved)); len(fs.ReturnDeps) == 0 {
				t.Fatal("the file's returns rest on no name: the test proves nothing")
			}
			defer s.setFlowUpdater(nil)
			updates := 0
			s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
				updates++
				return b.UpdateDeclarations(ctx, changed, ix, change)
			})
			builds := 0
			defer s.setFlowBuilder(nil)
			s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
				builds++
				return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
			})
			uri := "file://" + path
			s.docs[uri] = &document{path: path, text: []byte(tc.buffer)}
			s.reindexDoc(uri)
			if updates != 0 || builds != 1 {
				t.Fatalf("updates %d, builds %d", updates, builds)
			}
			// The declarations the build read are now known: the next edit
			// updates it.
			s.docs[uri].text = []byte(tc.buffer + " // again")
			s.reindexDoc(uri)
			if updates != 1 || builds != 1 {
				t.Fatalf("after the rebuild: updates %d, builds %d", updates, builds)
			}
		})
	}
}

// A document opened with a body edit is a body edit though its classes
// import type aliases: the saved declarations are linked as the buffer's.
func TestOpenedDocumentWithTypeImports(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "b.php")
	src := "<?php /** @phpstan-import-type Id from A */ class B { /** @return Id */ function m() { return 1; } }"
	for name, text := range map[string]string{"a.php": "<?php /** @phpstan-type Id int */ class A {}", "b.php": src} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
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

// A declaration change no other file sees (a global another file binds
// already) leaves the other documents' analyses as they were.
func TestUnseenDeclarationEditKeepsOthers(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "wrapper.php")
	src := "<?php function invoke($arg) { system($arg); }"
	for name, text := range map[string]string{"wrapper.php": src, "other.php": "<?php function other() { global $shared; }"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	defer s.setFlowUpdater(nil)
	var changes []*index.Change
	s.setFlowUpdater(func(_ context.Context, b *project.FlowBuild, _ map[string][]byte, _ *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b, true
	})
	uri := "file://" + path
	s.docs[uri] = &document{path: path, text: []byte("<?php function invoke($arg) { global $shared; system($arg); }")}
	if s.reindexDoc(uri) || len(changes) != 1 || changes[0] == nil {
		t.Fatalf("an edit no other file sees asked to analyze the others again: %v", changes)
	}
}

// A document opened as saved whose inferred returns rest on a function the
// project declares rebuilds the summaries: its declarations are settled
// now, maybe not as the build read them.
func TestOpenedSavedDocumentWithStaleInferredReturns(t *testing.T) {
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
	builds := 0
	defer s.setFlowBuilder(nil)
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	uri := "file://" + path
	s.docs[uri] = &document{path: path, text: []byte(src)}
	if !s.reindexDoc(uri) || builds != 1 {
		t.Fatalf("builds %d", builds)
	}
}

// Files changed on disk change the index in place, which no update is
// told: the build in use is no longer updated, and no update or build that
// started before is published, until the full build that follows is.
func TestFlowEpoch(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path, other := filepath.Join(root, "wrapper.php"), filepath.Join(root, "other.php")
	src := "<?php function invoke($arg) { system($arg); }"
	for p, text := range map[string]string{path: src, other: "<?php function other() {}"} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	current := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.flowEpoch == s.flowBuildEpoch && s.flowEpoch > 0
	}
	if !current() {
		t.Fatal("the build of the index is not current")
	}
	uri := "file://" + path
	s.docs[uri] = &document{path: path, text: []byte(src)}
	s.reindexDoc(uri)
	updates, builds := 0, 0
	var during []bool
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		updates++
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	defer s.setFlowBuilder(nil)
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		during = append(during, current())
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	if err := os.WriteFile(other, []byte("<?php function other($a) {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + other, Type: 2}})
	if builds != 1 || during[0] || !current() {
		t.Fatalf("builds %d, current while building %v, after %v", builds, during, current())
	}
	edit := func(text string) {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.reindexDoc(uri)
	}
	// A build of an epoch past is built again rather than updated.
	s.mu.Lock()
	s.flowEpoch++
	s.mu.Unlock()
	edit(src + " // one")
	if updates != 0 || builds != 2 || !current() {
		t.Fatalf("updates %d, builds %d", updates, builds)
	}
	// An update a full build superseded is not published.
	s.mu.Lock()
	published := s.flowBuild
	s.mu.Unlock()
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		next, ok := b.Update(ctx, changed, ix)
		s.mu.Lock()
		s.flowCancel()
		s.mu.Unlock()
		return next, ok
	})
	edit(src + " // two")
	s.mu.Lock()
	if s.flowBuild != published || !s.flowAfter[uri] {
		t.Fatal("an update a full build superseded was published, or its document not kept for after it")
	}
	s.mu.Unlock()
	// Nor is a full build during which declarations were typed: its
	// provider of its own did not forget what they reach.
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		s.mu.Lock()
		s.flowTyped++
		s.mu.Unlock()
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	s.refreshFlow()
	s.mu.Lock()
	if s.flowBuild != published {
		t.Fatal("a full build during which declarations were typed was published")
	}
	s.mu.Unlock()
	// Nor is a full build that read an index changed meanwhile.
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		s.mu.Lock()
		s.flowEpoch++
		s.mu.Unlock()
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	s.refreshFlow()
	s.mu.Lock()
	if s.flowBuild != published {
		t.Fatal("a full build that read an index changed meanwhile was published")
	}
	s.mu.Unlock()
	// Nor is a full build a later one superseded.
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		s.mu.Lock()
		s.flowCancel()
		s.mu.Unlock()
		return project.BuildFlowRecorded(context.Background(), files, srcs, opt, ix, options, order)
	})
	s.refreshFlow()
	s.mu.Lock()
	if s.flowBuild != published {
		t.Fatal("a full build a later one superseded was published")
	}
	s.mu.Unlock()
}

// When no build can tell the project's files, the summaries stay as they
// are, and none is updated, until a build can.
func TestFlowEpochWithoutDiscovery(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(src, "wrapper.php")
	for p, text := range map[string]string{filepath.Join(root, "custos.json"): `{"paths":["src"]}`, path: "<?php function invoke($arg) { system($arg); }"} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	// A build asked for in the epoch of the build in use (a declaration
	// change refused) keeps it to update.
	s.refreshFlow()
	s.mu.Lock()
	if s.flowBuildEpoch != s.flowEpoch {
		s.mu.Unlock()
		t.Fatal("a failed discovery in the build's epoch stopped its updates")
	}
	s.mu.Unlock()
	s.watchedFilesChanged([]fileChange{{URI: "file://" + path, Type: 3}})
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flowBuildEpoch == s.flowEpoch {
		t.Fatal("a failed discovery left a build to update")
	}
}

// Declarations typed between pauses replace those the dependency answers
// were looked up against, which the update after the pause does not tell
// when they are typed back: at the pause, the answers resting on any of
// them are forgotten.
func TestTypedDeclarationsDropDependencyAnswers(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	files := map[string]string{
		"vendor/lib/f.php": "<?php namespace Lib; function pass($x) { return \\App\\make($x); }",
		"src/make.php":     "<?php namespace App; function make($x) { return $x; }",
		"src/caller.php":   "<?php function run() { system(\\Lib\\pass($_GET['x'])); }",
	}
	for name, text := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.mu.Lock()
	vendor := s.flow.Options().Vendor
	ix := s.index
	s.mu.Unlock()
	if vendor == nil || !vendor.Records() {
		t.Fatal("the editor's dependency summaries do not record")
	}
	make := filepath.Join(root, "src/make.php")
	uri := "file://" + make
	type0 := func(text string) {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.indexDoc(uri)
	}
	s.docs[uri] = &document{uri: uri, path: make, text: []byte(files["src/make.php"])}
	s.reindexDoc(uri)
	// A signature typed, then typed back before the pause.
	type0("<?php namespace App; function make($x, $y = 0) { return $x; }")
	type0("<?php namespace App; function make($x, $y = 0, $z = 1) { return $x; }")
	type0(files["src/make.php"])
	if len(vendor.Pending()) != 0 {
		t.Fatal("answers forgotten before the pause")
	}
	s.typedChanges(ix, make, ix.Symbols(make))
	if _, ok := vendor.Pending()[`lib\pass`]; !ok {
		t.Fatalf("pending %v", vendor.Pending())
	}
	// The update after the pause summarizes the caller again, which looks
	// the answer up again, and settles it.
	s.reindexDoc(uri)
	if len(vendor.Pending()) != 0 {
		t.Fatalf("pending after the update %v", vendor.Pending())
	}
	// A buffer the index did not hold declaring the dependency's function
	// too: where it is declared changes.
	fresh := filepath.Join(root, "src/fresh.php")
	ufresh := "file://" + fresh
	s.docs[ufresh] = &document{uri: ufresh, path: fresh, text: []byte("<?php namespace Lib; function pass($x) { return $x; }")}
	s.indexDoc(ufresh)
	s.typedChanges(ix, fresh, ix.Symbols(fresh))
	if _, ok := vendor.Pending()[`lib\pass`]; !ok {
		t.Fatalf("a new buffer forgot nothing: pending %v", vendor.Pending())
	}
}

// An update published after earlier ones were not records, for each file
// whose edit it did, the declarations of that edit, not those typed since.
func TestPublishedUpdateRecordsEditedDeclarations(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	a, b := filepath.Join(root, "a.php"), filepath.Join(root, "b.php")
	for p, text := range map[string]string{a: "<?php function fa() {}", b: "<?php function fb($c) { system($c); }"} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	ua, ub := "file://"+a, "file://"+b
	s.docs[ua] = &document{uri: ua, path: a, text: []byte("<?php function fa() {}")}
	s.docs[ub] = &document{uri: ub, path: b, text: []byte("<?php function fb($c) { system($c); }")}
	s.reindexDoc(ua)
	s.reindexDoc(ub)
	defer s.setFlowUpdater(nil)
	calls := 0
	s.setFlowUpdater(func(ctx context.Context, build *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		next, ok := build.UpdateDeclarations(ctx, changed, ix, change)
		if calls++; calls == 1 {
			// A full build starts meanwhile: the update is not published,
			// and what it did stays owed.
			s.mu.Lock()
			s.flowCancel()
			s.flowCtx, s.flowCancel = context.WithCancel(s.lifetime())
			s.mu.Unlock()
		}
		return next, ok
	})
	edited := "<?php function fa($x = 0) {}"
	s.mu.Lock()
	s.docs[ua].text = []byte(edited)
	s.mu.Unlock()
	s.reindexDoc(ua)
	// The buffer of a.php changes again before the next pause.
	s.mu.Lock()
	s.docs[ua].text = []byte("<?php function fa($x = 0, $y = 1) {}")
	s.mu.Unlock()
	s.indexDoc(ua)
	s.mu.Lock()
	s.docs[ub].text = []byte("<?php function fb($c) { system($c); } // edited")
	s.mu.Unlock()
	s.reindexDoc(ub)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !index.SameDeclarations(s.flowSymbols[a], extractSource(s.cfg, a, []byte(edited))) {
		t.Fatal("the declarations recorded are not those of the edit the update did")
	}
}

// A pause while the full build of the current epoch runs does not restart
// it: the document is updated once it ends. Closing a document forgets the
// declarations typed into it.
func TestPauseDuringRefresh(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "wrapper.php")
	src := "<?php function invoke($arg) { system($arg); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src)}
	builds := 0
	defer s.setFlowBuilder(nil)
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	s.mu.Lock()
	s.flowEpoch++
	s.flowRefreshing = s.flowEpoch
	ctx := s.flowCtx
	s.mu.Unlock()
	if s.reindexDoc(uri) || builds != 0 || !s.flowAfter[uri] {
		t.Fatalf("builds %d, after %v", builds, s.flowAfter)
	}
	s.refreshEnded(context.Background()) // a build a later one replaced
	if s.flowRefreshing == 0 {
		t.Fatal("a build replaced ended the one in progress")
	}
	s.refreshEnded(ctx)
	if s.flowRefreshing != 0 || s.flowAfter != nil || !s.flowPending[uri] {
		t.Fatalf("refreshing %d, after %v, pending %v", s.flowRefreshing, s.flowAfter, s.flowPending)
	}
	s.mu.Lock()
	s.docs[uri].text = []byte("<?php function invoke($arg, $b = 0) { system($arg); }")
	s.mu.Unlock()
	s.indexDoc(uri)
	if len(s.flowTypedStates[path]) == 0 {
		t.Fatal("the declarations replaced were not recorded")
	}
	epoch := s.flowEpoch
	s.close(uri)
	waitFileChanges(t, s)
	if len(s.flowTypedStates[path]) != 0 || s.flowSince[path] != (typedSince{}) || s.flowEdited[path] != nil || s.flowEpoch == epoch {
		t.Fatal("closing the document kept the declarations typed into it, or left the build to update")
	}
}

// A reconfigure drops the build in use and starts the one it owes: a pause
// meanwhile waits for that build instead of starting another, which would
// cancel it at each pause and publish none while typing goes on.
func TestPauseAfterReconfigureWaitsForTheBuild(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "wrapper.php")
	src := "<?php function invoke($arg) { system($arg); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src)}
	s.reindexDoc(uri)
	if s.flowBuild == nil || s.flowBuildEpoch != s.flowEpoch {
		t.Fatalf("no build published: %v %d %d", s.flowBuild == nil, s.flowBuildEpoch, s.flowEpoch)
	}
	builds := 0
	defer s.setFlowBuilder(nil)
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	s.mu.Lock()
	// As a reconfigure leaves it, with the build it owes running.
	s.flowBuild, s.flowSymbols = nil, nil
	ctx, cancel := context.WithCancel(s.lifetime())
	s.flowCtx, s.flowCancel, s.flowRefreshing = ctx, cancel, s.flowEpoch
	s.mu.Unlock()
	s.mu.Lock()
	s.docs[uri].text = []byte("<?php function invoke($arg) { exec($arg); }")
	s.mu.Unlock()
	s.reindexDoc(uri)
	if builds != 0 || !s.flowAfter[uri] {
		t.Fatalf("builds %d, after %v", builds, s.flowAfter)
	}
	s.refreshEnded(ctx)
	if s.flowAfter != nil || !s.flowPending[uri] {
		t.Fatalf("after %v, pending %v", s.flowAfter, s.flowPending)
	}
}

// A declaration typed, then typed back, before the pause reaches the
// summaries a flow update or build made meanwhile against it: the update
// is told the change. Without one, a body edit stays one.
func TestTypedBackDeclarationsReachTheUpdate(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php function fa($c) { system($c); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src)}
	s.reindexDoc(uri)
	var changes []*index.Change
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	typeBack := func(run bool) {
		for i, text := range []string{"<?php function fa($c) { system($c); } class Typed {}", src} {
			s.mu.Lock()
			s.docs[uri].text = []byte(text)
			s.mu.Unlock()
			s.indexDoc(uri)
			if i == 0 && run {
				// A build runs while the index holds the declarations.
				s.mu.Lock()
				s.flowRuns++
				s.mu.Unlock()
			}
		}
		s.reindexDoc(uri)
	}
	typeBack(false)
	if len(changes) != 1 || changes[0] != nil {
		t.Fatalf("declarations no run read made a change: %v", changes)
	}
	typeBack(true)
	if len(changes) != 2 || changes[1] == nil || !changes[1].Holds(index.ReadKey{Kind: 'c', Name: "typed"}) {
		t.Fatalf("the update was not told the declarations typed back: %v", changes)
	}
	// Of two states typed, only the one a run read is told.
	for i, text := range []string{"<?php function fa($c) { system($c); } class Unread {}", "<?php function fa($c) { system($c); } class Read {}", src} {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.indexDoc(uri)
		if i == 1 {
			s.mu.Lock()
			s.flowRuns++
			s.mu.Unlock()
		}
	}
	s.reindexDoc(uri)
	last := changes[len(changes)-1]
	if last == nil || !last.Holds(index.ReadKey{Kind: 'c', Name: "read"}) || last.Holds(index.ReadKey{Kind: 'c', Name: "unread"}) {
		t.Fatalf("the update was told states no run read: %v", last)
	}
}

// A document just opened as saved, whose declarations were typed and typed
// back while a flow run read them, is updated with that change.
func TestOpenedSavedDocumentWithTypedDeclarations(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php function fa($c) { system($c); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	var changes []*index.Change
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src + " class Typed {}")}
	s.indexDoc(uri)
	s.mu.Lock()
	s.flowRuns++ // a run reads the declarations typed
	s.docs[uri].text = []byte(src)
	s.mu.Unlock()
	s.indexDoc(uri)
	s.reindexDoc(uri)
	if len(changes) != 1 || changes[0] == nil || !changes[0].Holds(index.ReadKey{Kind: 'c', Name: "typed"}) {
		t.Fatalf("the document opened as saved was not updated with what was typed: %v", changes)
	}
}

// An update a full build superseded, which ended already, has its document
// updated at the next pause.
func TestSupersededUpdateAfterTheBuildEnded(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php function fa($c) { system($c); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src)}
	s.reindexDoc(uri)
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		next, ok := b.Update(ctx, changed, ix)
		// A full build started, and ended, meanwhile.
		s.mu.Lock()
		s.flowCancel()
		s.flowCtx, s.flowCancel = context.WithCancel(s.lifetime())
		s.mu.Unlock()
		return next, ok
	})
	s.mu.Lock()
	s.docs[uri].text = []byte(src + " // edited")
	s.mu.Unlock()
	s.reindexDoc(uri)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.flowPending[uri] || s.flowAfter[uri] {
		t.Fatalf("pending %v, after %v", s.flowPending, s.flowAfter)
	}
}

// The update after a pause reading a buffer newer than the declarations
// indexed last records those as typed: a run read them.
func TestUpdateRecordsTheDeclarationsItReplaces(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php function fa($c) { system($c); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src)}
	s.reindexDoc(uri)
	var changes []*index.Change
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		changes = append(changes, change)
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	s.mu.Lock()
	s.docs[uri].text = []byte(src + " class Typed {}")
	s.mu.Unlock()
	s.indexDoc(uri)
	s.mu.Lock()
	s.flowRuns++                   // a run reads the declarations typed
	s.docs[uri].text = []byte(src) // typed back, not indexed before the pause
	s.mu.Unlock()
	s.reindexDoc(uri)
	if len(changes) != 1 || changes[0] == nil || !changes[0].Holds(index.ReadKey{Kind: 'c', Name: "typed"}) {
		t.Fatalf("the declarations the update replaced were not recorded: %v", changes)
	}
	// A full build published reads every buffer: the states typed before
	// it are forgotten.
	s.mu.Lock()
	s.docs[uri].text = []byte(src + " class Again {}")
	s.mu.Unlock()
	s.indexDoc(uri)
	s.refreshFlow()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.flowTypedStates[path]) != 0 {
		t.Fatalf("states typed before a published build kept: %d", len(s.flowTypedStates[path]))
	}
}

// Without a rule reading flow summaries, the declarations typed are only
// forgotten.
func TestTypedChangesWithoutFlow(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	for p, text := range map[string]string{filepath.Join(root, "custos.json"): `{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, path: "<?php function fa() {}"} {
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if s.engine.NeedsFlow() {
		t.Fatal("the rule reads flow summaries: the test proves nothing")
	}
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php function fa() {} class Typed {}")}
	s.indexDoc(uri)
	s.mu.Lock()
	s.docs[uri].text = []byte("<?php function fa() {}")
	s.mu.Unlock()
	s.indexDoc(uri)
	if s.typedChanges(s.index, path, s.index.Symbols(path)) != nil || len(s.flowTypedStates[path]) != 0 {
		t.Fatal("declarations typed made a change without flow")
	}
}

// Closing a document whose file is not named .php, which no disk event
// reads again, leaves the build in use no longer updated.
func TestClosingANonPHPFileDocument(t *testing.T) {
	// Pauses run only when the test calls them: none outlives a step.
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = time.Hour
	root := t.TempDir()
	// Listed: the index build reads it (a template it would not).
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","view.phtml"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "view.phtml")
	uri := "file://" + path
	const saved = "<?php class Saved {}"
	if err := os.WriteFile(path, []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	for _, tc := range []struct {
		text  string
		edits uint64
		moves bool
	}{
		{saved, 0, false},                    // opened as saved, closed untouched
		{"<?php class Restored {}", 0, true}, // a buffer restored unsaved
		{saved, 1, false},                    // edited, saved and read as saved by both views
		{saved + " // edited", 1, true},      // a body edited: summaries read it
	} {
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(tc.text), revision: tc.edits}
		s.indexDoc(uri)
		s.reindexDoc(uri) // the pause after opening
		s.mu.Lock()
		epoch := s.flowEpoch
		s.mu.Unlock()
		builds := 0
		s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
			builds++
			return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
		})
		s.close(uri)
		waitFileChanges(t, s)
		s.setFlowBuilder(nil)
		s.mu.Lock()
		moved := s.flowEpoch != epoch
		s.mu.Unlock()
		// All files are built again, after the epoch moved, only when
		// something built may rest on the buffer.
		if moved != tc.moves || builds > 0 != tc.moves {
			t.Fatalf("%q, %d edits: closing moved the epoch %v, builds %d", tc.text, tc.edits, moved, builds)
		}
		// The index holds the saved file again.
		if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Saved" {
			t.Fatalf("%q: the index does not hold the saved file", tc.text)
		}
	}
	// A body edited and read at a pause, then reverted with no pause: the
	// summaries rest on the edit, so everything is built again.
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved + " function body() { return 1; }"), revision: 1}
	s.indexDoc(uri)
	s.reindexDoc(uri)
	s.mu.Lock()
	s.docs[uri].text = []byte(saved + " function body() { return 2; }")
	s.mu.Unlock()
	s.reindexDoc(uri)
	s.mu.Lock()
	s.docs[uri].text = []byte(saved)
	s.mu.Unlock()
	s.indexDoc(uri)
	s.mu.Lock()
	reverted := s.flowEpoch
	s.mu.Unlock()
	s.close(uri)
	waitFileChanges(t, s)
	if s.flowEpoch == reverted {
		t.Fatal("closing after a body read at a pause was reverted built nothing again")
	}
	// Saved, read as saved, but an update for the document is still queued:
	// it may read an older buffer, so everything is built again.
	for _, queue := range []func(){
		func() { s.flowPending[uri] = true },
		func() { s.flowAfter = map[string]bool{uri: true} },
		func() { s.reflowQueue = map[string]bool{uri: true} },
	} {
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved), revision: 1}
		s.indexDoc(uri)
		s.reindexDoc(uri)
		s.mu.Lock()
		if s.flowPending == nil {
			s.flowPending = map[string]bool{}
		}
		queue()
		queued := s.flowEpoch
		s.mu.Unlock()
		s.close(uri)
		waitFileChanges(t, s)
		s.mu.Lock()
		moved := s.flowEpoch != queued
		delete(s.flowPending, uri)
		s.flowAfter, s.reflowQueue = nil, nil
		s.mu.Unlock()
		if !moved {
			t.Fatal("closing with an update queued built nothing again")
		}
	}
	// Saved, read as saved, but an edit of the document is owed on the
	// build's chain (its update was canceled): the next update would do it.
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved), revision: 1}
	s.indexDoc(uri)
	s.reindexDoc(uri)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := s.flowBuild.Update(canceled, map[string][]byte{path: []byte(saved + " // edited")}, s.index); ok || !s.flowBuild.Owes(path) {
		t.Fatal("no edit owed")
	}
	s.mu.Lock()
	owing := s.flowEpoch
	s.mu.Unlock()
	s.close(uri)
	waitFileChanges(t, s)
	if s.flowEpoch == owing {
		t.Fatal("closing with an edit owed built nothing again")
	}
	// Declarations typed and typed back before closing: answers may rest on
	// them, so everything is built again.
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved)}
	s.indexDoc(uri)
	s.reindexDoc(uri)
	for _, text := range []string{"<?php class Saved {} class Typed {}", saved} {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.indexDoc(uri)
	}
	s.mu.Lock()
	epoch := s.flowEpoch
	s.mu.Unlock()
	s.close(uri)
	waitFileChanges(t, s)
	if s.flowEpoch == epoch {
		t.Fatal("closing after declarations typed back built nothing again")
	}
	// The other open documents are analyzed again against the file saved.
	other := filepath.Join(root, "other.php")
	uother := "file://" + other
	s.docs[uother] = &document{uri: uother, path: other, text: []byte("<?php function o() {}"), lines: syntax.NewLineIndex([]byte("<?php function o() {}")), analyzed: -1}
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Edited {}"), revision: 1}
	s.indexDoc(uri)
	s.close(uri)
	waitFileChanges(t, s)
	if s.docs[uother].analyzed == -1 {
		t.Fatal("closing an edited document did not analyze the others again")
	}
	delete(s.docs, uother)
	// A buffer whose file is not saved leaves no declarations behind.
	unsaved := filepath.Join(root, "unsaved.inc")
	uunsaved := "file://" + unsaved
	s.docs[uunsaved] = &document{uri: uunsaved, path: unsaved, text: []byte("<?php class Gone {}"), revision: 1}
	s.indexDoc(uunsaved)
	s.close(uunsaved)
	waitFileChanges(t, s)
	if s.index.Symbols(unsaved) != nil {
		t.Fatal("a closed buffer never saved left its declarations")
	}
}

// A document closed while its pause reads the saved file is not indexed
// back: the index holds its file.
func TestDocumentClosedDuringItsPause(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	src := "<?php function fa($c) { system($c); }"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(src + " class Unsaved {}")}
	old := readSaved
	t.Cleanup(func() { readSaved = old })
	readSaved = func(p string) ([]byte, error) {
		s.mu.Lock()
		delete(s.docs, uri)
		s.mu.Unlock()
		return old(p)
	}
	if s.reindexDoc(uri) {
		t.Fatal("a document closed during its pause was updated")
	}
	if fs := s.index.Symbols(path); fs != nil && len(fs.Classes) != 0 {
		t.Fatal("the closed buffer's declarations were indexed back")
	}
}

// A document opened as saved updates the build when dependency answers are
// pending: the summaries that consulted them are made again.
func TestOpenedSavedDocumentWithPendingAnswers(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	files := map[string]string{
		"vendor/lib/f.php": "<?php namespace Lib; function pass($x) { return \\App\\make($x); }",
		"src/make.php":     "<?php namespace App; function make($x) { return $x; }",
		"src/caller.php":   "<?php function run() { system(\\Lib\\pass($_GET['x'])); }",
	}
	for name, text := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	updates := 0
	defer s.setFlowUpdater(nil)
	s.setFlowUpdater(func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
		updates++
		return b.UpdateDeclarations(ctx, changed, ix, change)
	})
	make := filepath.Join(root, "src/make.php")
	uri := "file://" + make
	// Opened as saved, a signature typed and typed back while nothing ran.
	s.docs[uri] = &document{uri: uri, path: make, text: []byte("<?php namespace App; function make($x, $y = 0) { return $x; }")}
	s.indexDoc(uri)
	s.mu.Lock()
	s.docs[uri].text = []byte(files["src/make.php"])
	s.mu.Unlock()
	s.indexDoc(uri)
	s.reindexDoc(uri)
	if updates != 1 {
		t.Fatalf("updates %d", updates)
	}
}

// Equal declarations typed in a row are one state.
func TestEqualStatesTypedInARow(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php function fa() {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php function fa() {}")}
	for _, text := range []string{"<?php function fa() { $a = 1; }", "<?php function fa() { $a = 2; }", "<?php function fa() { $a = 3; }"} {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.indexDoc(uri)
	}
	if n := len(s.flowTypedStates[path]); n != 1 {
		t.Fatalf("states %d", n)
	}
}

// Closing a buffer the index never held, declaring nothing and never saved,
// builds nothing again; before the project is indexed, there is nothing to
// put back.
func TestClosingAnUnsavedEmptyBuffer(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	path := filepath.Join(root, "untitled.inc")
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php")}
	s.close(uri) // no index yet
	waitFileChanges(t, s)
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php")}
	s.indexDoc(uri)
	builds := 0
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds++
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	s.close(uri)
	waitFileChanges(t, s)
	s.setFlowBuilder(nil)
	if builds != 0 || s.index.Symbols(path) != nil {
		t.Fatalf("closing a buffer that declared nothing built %d times, or left an entry", builds)
	}
	// Closed before its first install: the index holds nothing for it.
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php")}
	s.close(uri)
	waitFileChanges(t, s)
	if s.index.Symbols(path) != nil {
		t.Fatal("closing a buffer never installed left an entry")
	}
}

// Without rules reading summaries, closing a document still takes its saved
// declarations back into the index.
func TestClosingWithoutFlow(t *testing.T) {
	root := t.TempDir()
	// Listed: the index build reads it (a template it would not).
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","a.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "a.inc")
	if err := os.WriteFile(path, []byte("<?php class Saved {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, possiblynullaccess.New())
	uri := "file://" + path
	// Before any index, closing puts nothing back.
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php"), revision: 1}
	s.close(uri)
	waitFileChanges(t, s)
	// An index kept from rules turned off since.
	s.index = index.New(nil)
	if s.flowEnabled() {
		t.Fatal("the rule reads summaries: the test proves nothing")
	}
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Unsaved {}"), revision: 1}
	s.indexDoc(uri)
	s.close(uri)
	waitFileChanges(t, s)
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Saved" {
		t.Fatal("the index kept the closed buffer's declarations")
	}
	// Closed again as saved, edited or not: the entry stays.
	for _, revision := range []uint64{0, 1} {
		held := s.index.Symbols(path)
		s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Saved {}"), revision: revision}
		s.close(uri)
		waitFileChanges(t, s)
		if s.index.Symbols(path) != held {
			t.Fatalf("closing as saved (revision %d) replaced the entry", revision)
		}
	}
	// Changed on disk while open, closed unedited: the index takes the
	// file as saved.
	if err := os.WriteFile(path, []byte("<?php class OnDisk {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Saved {}")}
	s.close(uri)
	waitFileChanges(t, s)
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "OnDisk" {
		t.Fatal("closing a file changed on disk while open kept the old declarations")
	}
	// A file the index does not hold stays out.
	outside := filepath.Join(t.TempDir(), "Outside.inc")
	if err := os.WriteFile(outside, []byte("<?php class Outside {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	uoutside := "file://" + outside
	s.docs[uoutside] = &document{uri: uoutside, path: outside, text: []byte("<?php class Outside {}"), revision: 1}
	s.close(uoutside)
	waitFileChanges(t, s)
	if s.index.Symbols(outside) != nil {
		t.Fatal("closing a file the index did not hold indexed it")
	}
	// A PHP file created on disk while open is read on close, as a disk
	// change.
	created := filepath.Join(root, "Created.php")
	if err := os.WriteFile(created, []byte("<?php class Created {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	ucreated := "file://" + created
	s.docs[ucreated] = &document{uri: ucreated, path: created, text: []byte("<?php class Created {}")}
	s.close(ucreated)
	waitFileChanges(t, s)
	if fs := s.index.Symbols(created); fs == nil || len(fs.Classes) != 1 {
		t.Fatal("closing a PHP file created while open did not index it")
	}
}

// A file whose inferred returns rest on a project function, closed as
// saved, keeps its entry: the saved declarations are compared as indexed.
func TestClosingKeepsSettledInferredReturns(t *testing.T) {
	root := t.TempDir()
	// Listed: the index build reads it (a template it would not).
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","a.inc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "a.inc")
	// The inference takes strlen for the global function; the project
	// declares N\strlen.
	const text = `<?php namespace N; class Saved { function m() { return strlen("x"); } }`
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, possiblynullaccess.New())
	s.index = index.New(nil)
	addSource(s.index, s.cfg, filepath.Join(root, "b.php"), []byte(`<?php namespace N; function strlen($s) { return "s"; }`))
	addSource(s.index, s.cfg, path, []byte(text))
	if !s.index.InferredOnDeclared(extractSource(s.cfg, path, []byte(text))) {
		t.Fatal("the inferred return does not rest on N\\strlen: the test proves nothing")
	}
	held := s.index.Symbols(path)
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), revision: 1}
	s.close(uri)
	waitFileChanges(t, s)
	if s.index.Symbols(path) != held {
		t.Fatal("closing an unchanged file replaced its entry")
	}
}

// Closing an edited document builds again unless the complexity view, as
// the summaries, last read the file saved.
func TestClosingAfterTheComplexityViewRead(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"paths":[".","view.inc"],"rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "view.inc")
	const saved = "<?php function f($s) { return $s; }"
	if err := os.WriteFile(path, []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New(), repeatedunicodeprefixscan.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if !s.engine.NeedsFlow() || !s.engine.NeedsComplexity() {
		t.Fatal("the rules do not read both views: the test proves nothing")
	}
	uri := "file://" + path
	set := func(text string) {
		s.mu.Lock()
		s.docs[uri].text = []byte(text)
		s.mu.Unlock()
		s.indexDoc(uri)
	}
	for _, tc := range []struct {
		read    string
		rebuild bool
	}{
		{saved + " // edited", true}, // the view read the edit, the summaries the file saved
		{saved, false},               // both read the file saved
	} {
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved), revision: 1}
		s.indexDoc(uri)
		s.reindexDoc(uri)
		set(tc.read)
		s.refreshComplexity()
		set(saved)
		s.mu.Lock()
		epoch := s.flowEpoch
		s.mu.Unlock()
		s.close(uri)
		waitFileChanges(t, s)
		s.mu.Lock()
		moved := s.flowEpoch != epoch
		s.mu.Unlock()
		if moved != tc.rebuild {
			t.Fatalf("view read %q: closing built again %v", tc.read, moved)
		}
	}
}

// Without an index (not built yet, or its build failed), closing an edited
// document builds the complexity view again unless it read the file saved.
func TestClosingWithoutAnIndex(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "view.inc")
	const saved = "<?php function f($s) { return $s; }"
	if err := os.WriteFile(path, []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	if s.index != nil || !s.engine.NeedsComplexity() {
		t.Fatal("an index, or no complexity view: the test proves nothing")
	}
	uri := "file://" + path
	for _, tc := range []struct {
		read    string
		rebuild bool
	}{
		{saved + " // edited", true},
		{saved, false},
	} {
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(tc.read), revision: 1}
		s.refreshComplexity()
		s.mu.Lock()
		s.docs[uri].text = []byte(saved)
		built := s.complexityBuilt
		s.mu.Unlock()
		s.close(uri)
		waitFileChanges(t, s)
		s.mu.Lock()
		rebuilt := s.complexityBuilt != built
		s.mu.Unlock()
		if rebuilt != tc.rebuild {
			t.Fatalf("view read %q: closing built it again %v", tc.read, rebuilt)
		}
	}
	// While an index build runs, which analyzes every document once it
	// ends, closing analyzes nothing.
	other := filepath.Join(root, "other.php")
	uother := "file://" + other
	s.docs[uother] = &document{uri: uother, path: other, text: []byte("<?php"), lines: syntax.NewLineIndex([]byte("<?php")), analyzed: -1}
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved + " // edited"), revision: 1}
	s.refreshComplexity()
	s.mu.Lock()
	s.docs[uri].text = []byte(saved)
	s.indexing = true
	s.mu.Unlock()
	s.close(uri)
	waitFileChanges(t, s)
	s.mu.Lock()
	held := len(s.pending)
	s.indexing, s.pending = false, nil
	analyzed := s.docs[uother].analyzed
	s.mu.Unlock()
	// Not a PHP file: its close queues no file change either.
	if held != 0 || analyzed != -1 {
		t.Fatal("closing during an index build analyzed the documents")
	}
}

// An index build that fails or panics replays the changes queued meanwhile
// and analyzes the open documents again, as one that succeeds does once it
// ends, on a goroutine of its own.
func TestAbandonedIndexAnalyzesAgain(t *testing.T) {
	for _, tc := range []struct {
		name    string
		breakIt func()
	}{
		{"discovery fails", func() {
			discoverIndexFiles = func([]string, []string) ([]string, error) { return nil, errors.New("unreadable") }
		}},
		{"the build panics", func() {
			buildIndexSymbols = func(context.Context, string, []string, syntax.Options, infer.Options) (*index.Index, []string) {
				panic("index")
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "a.php")
			if err := os.WriteFile(path, []byte("<?php class Saved {}"), 0o644); err != nil {
				t.Fatal(err)
			}
			s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
			// A first build: the index holds an unsaved buffer.
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			uri := "file://" + path
			s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Unsaved {}"), revision: 1}
			s.indexDoc(uri)
			other := filepath.Join(root, "other.php")
			uother := "file://" + other
			s.docs[uother] = &document{uri: uother, path: other, text: []byte("<?php"), lines: syntax.NewLineIndex([]byte("<?php")), analyzed: -1}
			discover, symbols, recovery := discoverIndexFiles, buildIndexSymbols, recoverIndex
			t.Cleanup(func() { discoverIndexFiles, buildIndexSymbols, recoverIndex = discover, symbols, recovery })
			recoverIndex = func(run func()) { run() } // done when the build returns
			tc.breakIt()
			// Closed during a build that fails: the close is replayed.
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.close(uri)
			waitFileChanges(t, s) // held back: the build is in progress
			s.buildIndex()
			s.mu.Lock()
			analyzed := s.docs[uother].analyzed
			fs := s.index.Symbols(path)
			indexing := s.indexing
			s.mu.Unlock()
			if indexing || analyzed == -1 || fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Saved" {
				t.Fatalf("indexing %v, analyzed %d, index %v", indexing, analyzed, fs)
			}
			// Nothing queued: the documents are analyzed again all the same.
			s.mu.Lock()
			s.docs[uother].analyzed = -1
			s.mu.Unlock()
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			s.mu.Lock()
			analyzed = s.docs[uother].analyzed
			s.mu.Unlock()
			if analyzed == -1 {
				t.Fatal("a failed build with nothing queued analyzed nothing again")
			}
		})
	}
}

// A file renamed to another case: the old name leaves the index even where
// the filesystem ignores case (it then still opens the file).
func TestRenamedToAnotherCase(t *testing.T) {
	root := t.TempDir()
	old, renamed := filepath.Join(root, "a.php"), filepath.Join(root, "A.php")
	if err := os.WriteFile(old, []byte("<?php class Back {}"), 0o644); err != nil {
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
	defer s.mu.Unlock()
	if s.index.Symbols(old) != nil || s.index.Symbols(renamed) == nil {
		t.Fatal("the index does not hold the file under its new name only")
	}
}

// Watched-file batches apply in the order they arrive: a delete, then the
// file created again, leaves it indexed.
func TestFileEventsInOrder(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php class Back {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	for range 50 {
		// The worker may not start before both are queued.
		s.diskMu.Lock()
		s.queueFileChanges([]fileChange{{URI: "file://" + path, Type: 3}})
		s.queueFileChanges([]fileChange{{URI: "file://" + path, Type: 1}})
		s.diskMu.Unlock()
		waitFileChanges(t, s)
		s.mu.Lock()
		held := s.index.Symbols(path) != nil
		s.mu.Unlock()
		if !held {
			t.Fatal("a delete applied after the create that followed it")
		}
	}
}

// waitFileChanges waits until the file events queued are applied.
func waitFileChanges(t testing.TB, s *Server) {
	t.Helper()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.diskQueueMu.Lock()
		idle := !s.diskWorking
		s.diskQueueMu.Unlock()
		if idle {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the file events were never applied")
		}
		time.Sleep(time.Millisecond)
	}
}

// A burst of file-event batches is applied in one pass: one flow build, not
// one per batch.
func TestFileEventsCoalesce(t *testing.T) {
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, untrustedshellcommand.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	var builds atomic.Int32
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds.Add(1)
		return project.BuildFlowRecorded(ctx, files, srcs, opt, ix, options, order)
	})
	s.diskMu.Lock()
	for i := range 5 {
		path := filepath.Join(root, fmt.Sprintf("f%d.php", i))
		if err := os.WriteFile(path, []byte("<?php"), 0o644); err != nil {
			t.Fatal(err)
		}
		s.queueFileChanges([]fileChange{{URI: "file://" + path, Type: 1}})
	}
	s.diskMu.Unlock()
	waitFileChanges(t, s)
	// The worker may have taken the first batch alone before the others.
	if n := builds.Load(); n == 0 || n > 2 {
		t.Fatalf("%d flow builds for a burst of 5 batches", n)
	}
}

// A document closed then reopened before its close applies: the index takes
// the reopened buffer's declarations, whatever rules run.
func TestReopenedBeforeItsCloseApplies(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config string
		rule   analysis.Rule
		build  bool
	}{
		{"no flow", "", possiblynullaccess.New(), false},
		{"complexity only", `{"rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`, repeatedunicodeprefixscan.New(), true},
		// The flow build ending the handler installs every buffer again too:
		// this case holds the end result, the two above the close itself.
		{"flow", "", untrustedshellcommand.New(), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.config != "" {
				if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(tc.config), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(root, "a.php")
			if err := os.WriteFile(path, []byte("<?php class OnDisk {}"), 0o644); err != nil {
				t.Fatal(err)
			}
			s := whiteBox(t, root, io.Discard, tc.rule)
			if tc.build {
				if !s.beginIndexing() {
					t.Fatal("index not requested")
				}
				s.buildIndex()
			} else {
				s.index = index.New(nil)
			}
			uri := "file://" + path
			s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Closed {}"), revision: 1}
			addSource(s.index, s.cfg, path, []byte("<?php class Closed {}"))
			s.diskMu.Lock() // the worker is busy
			s.close(uri)
			s.mu.Lock()
			// Reopened under another spelling of its URI.
			reopened := "file://localhost" + path
			s.docs[reopened] = &document{uri: reopened, path: path, text: []byte("<?php class Reopened {}"), lines: syntax.NewLineIndex([]byte("<?php class Reopened {}")), analyzed: -1}
			s.mu.Unlock()
			s.diskMu.Unlock()
			waitFileChanges(t, s)
			s.mu.Lock()
			defer s.mu.Unlock()
			if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Reopened" {
				t.Fatalf("the index does not hold the reopened buffer: %v", fs)
			}
		})
	}
}

// A document closed whose file is gone leaves the index.
func TestClosingADeletedFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "gone.php")
	s := whiteBox(t, root, io.Discard, possiblynullaccess.New())
	s.index = index.New(nil)
	uri := "file://" + path
	s.docs[uri] = &document{uri: uri, path: path, text: []byte("<?php class Gone {}"), revision: 1}
	addSource(s.index, s.cfg, path, []byte("<?php class Gone {}"))
	s.close(uri)
	waitFileChanges(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.index.Symbols(path) != nil {
		t.Fatal("a closed document whose file is gone stayed in the index")
	}
}

// A file change decides from the open documents as they are when it
// applies: a file created, then opened and edited after its batch started,
// has the buffer indexed, whatever rules run.
func TestFileChangeAppliesToTheBufferAsItIs(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.php")
	if err := os.WriteFile(path, []byte("<?php class Generated {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, possiblynullaccess.New())
	s.index = index.New(nil)
	uri := "file://" + path
	old := readChanged
	t.Cleanup(func() { readChanged = old })
	readChanged = func(p string) ([]byte, error) {
		const text = "<?php class Edited {}"
		s.mu.Lock()
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), lines: syntax.NewLineIndex([]byte(text)), analyzed: -1}
		s.mu.Unlock()
		return old(p)
	}
	s.watchedFilesChanged([]fileChange{{URI: uri, Type: 1}})
	if fs := s.index.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Edited" {
		t.Fatalf("the index does not hold the buffer opened meanwhile: %v", fs)
	}
	// Deleted on disk while a document opened again on it.
	s.mu.Lock()
	delete(s.docs, uri)
	s.mu.Unlock()
	addSource(s.index, s.cfg, path, []byte("<?php class Generated {}"))
	readChanged = func(string) ([]byte, error) { t.Fatal("a delete read the disk"); return nil, nil }
	s.mu.Lock()
	ix := s.index
	s.mu.Unlock()
	s.installMu.Lock()
	go func() {
		s.mu.Lock()
		const text = "<?php class Reopened {}"
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), lines: syntax.NewLineIndex([]byte(text)), analyzed: -1}
		s.mu.Unlock()
		s.installMu.Unlock()
	}()
	s.installChange(ix, s.cfg, fileChange{URI: uri, Type: 3}, path)
	if fs := ix.Symbols(path); fs == nil || len(fs.Classes) != 1 || fs.Classes[0].FQN != "Reopened" {
		t.Fatalf("a delete removed the buffer of a document open on the file: %v", fs)
	}
}

// A file open under two spellings of its URI: with no view touched, every
// install takes the smallest URI's buffer; once one is, that one's.
func TestOpenBufferUnderTwoURIs(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, possiblynullaccess.New())
	s.docs["file:///p/a.php"] = &document{uri: "file:///p/a.php", path: "/p/a.php", text: []byte("A")}
	s.docs["file://localhost/p/a.php"] = &document{uri: "file://localhost/p/a.php", path: "/p/a.php", text: []byte("B")}
	s.docs["file:///p/b.php"] = &document{path: "/p/b.php", text: []byte("other")}
	s.mu.Lock()
	defer s.mu.Unlock()
	for range 20 {
		if text, open := s.openBuffer("/p/a.php"); !open || string(text) != "A" {
			t.Fatalf("not the buffer with the smallest URI: %q", text)
		}
	}
	s.touch(s.docs["file://localhost/p/a.php"])
	for range 20 {
		if text, open := s.openBuffer("/p/a.php"); !open || string(text) != "B" {
			t.Fatalf("not the buffer edited last: %q", text)
		}
	}
	if _, open := s.openBuffer("/p/c.php"); open {
		t.Fatal("a file no document holds is open")
	}
}

// Building the complexity view again after such a close takes seconds on a
// large project: the close returns first, the file event worker does it.
func TestClosingWithoutAnIndexReturnsFirst(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "view.inc")
	const saved = "<?php function f($s) { return $s; }"
	if err := os.WriteFile(path, []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	uri, other := "file://"+path, "file://"+filepath.Join(root, "other.php")
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(saved + " // edited"), revision: 1}
	s.docs[other] = &document{uri: other, path: filepath.Join(root, "other.php"), text: []byte("<?php"), analyzed: -1}
	s.refreshComplexity()
	release := make(chan struct{})
	released := false
	old := acquireSlot
	t.Cleanup(func() {
		if !released {
			close(release) // a failure leaves no worker waiting
		}
		acquireSlot = old
	})
	acquireSlot = func(s *Server) {
		<-release // the analysis after the close waits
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
	if s.docs[other].analyzed == -1 {
		t.Fatal("the documents were not analyzed again")
	}
}

// One path open under two URIs: the complexity view is published, built
// from the buffer the index takes.
func TestComplexityViewOfAPathOpenTwice(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "a.php")
	s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
	first, second := "file://"+path, "file://localhost"+path
	s.mu.Lock()
	s.docs[first] = &document{uri: first, path: path, text: []byte("<?php // first")}
	s.docs[second] = &document{uri: second, path: path, text: []byte("<?php // second")}
	s.touch(s.docs[second])
	s.mu.Unlock()
	if !s.refreshComplexity() {
		t.Fatal("the view of a path open twice is not published")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if got := string(s.complexityBuilt.sources[path]); got != "<?php // second" {
		t.Errorf("the view read %q, not the buffer the index takes", got)
	}
}
