package lsp

import (
	"io"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"
	"github.com/janalis/custos/internal/project/baseline"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// quiet waits for a debounce timer fired whose function still runs: none
// reaches a seam once quiet returned (a later test may have swapped it).
func TestQuietWaitsForAFiredTimer(t *testing.T) {
	d := debounce
	debounce = time.Millisecond
	t.Cleanup(func() { debounce = d })
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + filepath.Join(root, "a.php")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php"}})
	waitFileChanges(t, s)
	slot := acquireSlot
	t.Cleanup(func() { acquireSlot = slot })
	entered, release := make(chan struct{}), make(chan struct{})
	var block atomic.Bool
	block.Store(true)
	var quieted atomic.Bool
	var afterQuiet atomic.Int32
	acquireSlot = func(s *Server) {
		if quieted.Load() {
			afterQuiet.Add(1)
		}
		if block.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
		slot(s)
	}
	var p didChangeParams
	p.TextDocument = versionedTextDocumentIdentifierInt{URI: uri, Version: 2}
	p.ContentChanges = append(p.ContentChanges, struct {
		Range *lspRange `json:"range"`
		Text  string    `json:"text"`
	}{Text: "<?php class A {}"})
	s.change(p)
	select {
	case <-entered:
	case <-testbudget.After(5 * time.Second):
		t.Fatal("the debounce callback never ran")
	}
	done := make(chan struct{})
	go func() { quiet(t, s); close(done) }()
	returned := false
	select {
	case <-done:
		returned = true
	case <-time.After(time.Second): // what must not happen: a plain window, never stretched by load
	}
	quieted.Store(true)
	close(release)
	<-done
	waitFileChanges(t, s)
	if returned {
		t.Fatalf("quiet returned while a fired debounce callback was still running; it reached acquireSlot %d more time(s) afterwards", afterQuiet.Load())
	}
}

// fullChange replaces the whole text of uri.
func fullChange(uri string, version int, text string) didChangeParams {
	var p didChangeParams
	p.TextDocument = versionedTextDocumentIdentifierInt{URI: uri, Version: version}
	p.ContentChanges = append(p.ContentChanges, struct {
		Range *lspRange `json:"range"`
		Text  string    `json:"text"`
	}{Text: text})
	return p
}

// With semantic rules only, an edit changing declarations analyzes the
// edited document once: the others again.
func TestEditWithoutFlowAnalyzesTheDocumentOnce(t *testing.T) {
	d := debounce
	debounce = time.Hour
	t.Cleanup(func() { debounce = d })
	root := t.TempDir()
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	uri := "file://" + filepath.Join(root, "a.php")
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php"}})
	waitFileChanges(t, s)
	slot := acquireSlot
	t.Cleanup(func() { acquireSlot = slot })
	var analyses atomic.Int32
	acquireSlot = func(s *Server) { analyses.Add(1); slot(s) }
	s.change(fullChange(uri, 2, "<?php class A {}"))
	s.analyzeChanged(uri)
	waitFileChanges(t, s)
	if n := analyses.Load(); n != 1 {
		t.Fatalf("the edited (only) document was analyzed %d times", n)
	}
}

// The edited document a refresh leaves as it is is the one of the latest
// install only, with its analysis standing, when nothing else asked for the
// refresh: in every other case it is analyzed again.
func TestRefreshAfterEditsKeepsOnlyAStandingAnalysis(t *testing.T) {
	for _, tc := range []struct {
		name string
		// between runs after a and b are edited, before the worker runs.
		between    func(s *Server, a, b string)
		wantA      bool // a analyzed again
		wantB      bool
		lateSecond bool // a's request (the earlier install) arrives after b's
	}{
		{name: "edits only", wantA: true},
		{name: "another refresh", between: func(s *Server, _, _ string) { s.queueRefresh(false) }, wantA: true, wantB: true},
		{name: "a file event", between: func(s *Server, _, _ string) {
			s.diskQueueMu.Lock()
			s.diskQueue = append(s.diskQueue, []fileChange{{URI: "file:///nowhere/x.txt", Type: 2}})
			s.diskQueueMu.Unlock()
		}, wantA: true, wantB: true},
		{name: "edited since", between: func(s *Server, _, b string) {
			s.mu.Lock()
			s.docs[b].version++
			s.mu.Unlock()
		}, wantA: true, wantB: true},
		{name: "engine replaced", between: func(s *Server, _, _ string) {
			s.mu.Lock()
			s.engine = s.engine.WithIndex(s.index)
			s.mu.Unlock()
		}, wantA: true, wantB: true},
		{name: "baseline replaced", between: func(s *Server, _, _ string) {
			s.mu.Lock()
			s.baseline = &baseline.Baseline{}
			s.mu.Unlock()
		}, wantA: true, wantB: true},
		{name: "request of an earlier install late", lateSecond: true, wantA: true, wantB: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := debounce
			debounce = time.Hour
			t.Cleanup(func() { debounce = d })
			root := t.TempDir()
			s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			waitFileChanges(t, s)
			a, b := "file://"+filepath.Join(root, "a.php"), "file://"+filepath.Join(root, "b.php")
			for _, uri := range []string{a, b} {
				s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php"}})
			}
			waitFileChanges(t, s)
			// The worker is held: the refreshes queued meanwhile merge.
			s.diskQueueMu.Lock()
			s.diskWorking = true
			s.diskQueueMu.Unlock()
			s.change(fullChange(a, 2, "<?php class A {}"))
			s.change(fullChange(b, 2, "<?php class B {}"))
			if tc.lateSecond {
				// a's analysis, begun before b's install, ends after the
				// refresh b asked for: it may not have read b's install.
				seqA, _ := s.indexPlainSeq(a)
				seqB, _ := s.indexPlainSeq(b)
				s.queueRefreshAfter(seqB, b, s.analyzeNow(b))
				s.applyFileChanges() // b's request alone
				s.diskQueueMu.Lock()
				s.diskWorking = true
				s.diskQueueMu.Unlock()
				s.queueRefreshAfter(seqA, a, s.analyzeNow(a))
			} else {
				s.analyzeChanged(a)
				s.analyzeChanged(b)
			}
			if tc.between != nil {
				tc.between(s, a, b)
			}
			s.mu.Lock()
			beforeA, beforeB := s.docs[a].snapshot, s.docs[b].snapshot
			s.mu.Unlock()
			s.applyFileChanges()
			s.mu.Lock()
			gotA, gotB := s.docs[a].snapshot != beforeA, s.docs[b].snapshot != beforeB
			s.mu.Unlock()
			if gotA != tc.wantA || gotB != tc.wantB {
				t.Errorf("analyzed again: a %v b %v, want a %v b %v", gotA, gotB, tc.wantA, tc.wantB)
			}
		})
	}
}

// indexPlainSeq installs uri's buffer as an edit does, and returns the
// install's number.
func (s *Server) indexPlainSeq(uri string) (uint64, bool) {
	changed, seq := s.indexPlain(uri)
	return seq, changed
}
