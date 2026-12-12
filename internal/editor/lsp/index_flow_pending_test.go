package lsp

import (
	"context"
	"io"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/janalis/custos/internal/inspection/rules/unescapedhtmloutput"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

// pendingIndexFlow starts an index build that publishes its index and
// holds before the summary build it begins, a flow rule disabled; open
// lists the buffers open before it, and buffer the text of each. It
// returns the server, the number of summary builds begun, and release,
// which lets the build go on and waits for it (not for the work it
// queues).
func pendingIndexFlow(t *testing.T, files, open map[string]string) (*Server, *atomic.Int32, func()) {
	t.Helper()
	dir := t.TempDir()
	files["custos.json"] = `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`
	writeTree(t, dir, files)
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	builds := &atomic.Int32{}
	s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		builds.Add(1)
		return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
	})
	s.mu.Lock()
	for name, text := range open {
		path := filepath.Join(dir, name)
		uri := "file://" + path
		s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), lines: syntax.NewLineIndex([]byte(text)), analyzed: -1}
	}
	s.mu.Unlock()
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.installMu.Lock() // the build holds once its index is published
	var done sync.WaitGroup
	done.Go(s.buildIndex)
	waitFor(t, s, "index not published", func() bool { return s.index != nil && !s.indexing })
	return s, builds, func() {
		s.installMu.Unlock()
		done.Wait()
	}
}

// A configuration enabling a flow rule arrives once the index build has
// published its index, before that build begins the summaries: they are
// built once, by that build, which reads the new configuration.
func TestConfigurationBeforeTheIndexBuildSummarizesBuildsOnce(t *testing.T) {
	s, builds, release := pendingIndexFlow(t, map[string]string{"src/a.php": "<?php function f($x) { return $x; }"}, nil)
	_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"enabled": true}}}}`)})
	s.mu.Lock()
	owed := s.flowOwed
	s.mu.Unlock()
	if !owed {
		t.Fatal("the summaries the configuration owes not recorded: none built should the index build not begin them")
	}
	release()
	waitFor(t, s, "no summaries published", func() bool { return s.flow != nil && s.flowRefreshing == 0 })
	quiet(t, s) // the work queued meanwhile done
	s.mu.Lock()
	defer s.mu.Unlock()
	if builds.Load() != 1 || s.flow == nil || s.flowOwed || s.indexFlowPending != 0 {
		t.Fatalf("%d summary builds, published %v, owed %v, pending %v: want one", builds.Load(), s.flow != nil, s.flowOwed, s.indexFlowPending)
	}
}

// An index build that ends without beginning the summary build it was to
// (a panic outside the files settled again, each of which is recovered on
// its own) builds those a configuration owes meanwhile all the same.
func TestIndexBuildEndingUnsummarizedBuildsWhatIsOwed(t *testing.T) {
	s, builds, release := pendingIndexFlow(t, map[string]string{"src/a.php": "<?php function f($x) { return $x; }"}, nil)
	release()
	_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"enabled": true}}}}`)})
	waitFor(t, s, "no summaries published", func() bool { return s.flow != nil && s.flowRefreshing == 0 })
	builds.Store(0)
	s.mu.Lock()
	epoch := s.flowEpoch
	s.flow, s.flowBuild, s.flowOwed = nil, nil, true // as a panic leaves them
	s.indexFlowPending = epoch + 1                   // a later index build's wait: left to it
	s.mu.Unlock()
	s.indexFlowEnded(epoch)
	s.mu.Lock()
	later := s.indexFlowPending
	s.indexFlowPending = epoch
	s.mu.Unlock()
	s.diskQueueMu.Lock()
	queued := s.diskRefresh || s.diskWorking
	s.diskQueueMu.Unlock()
	if later != epoch+1 || queued {
		t.Fatalf("a later index build's wait ended (%d), a build queued %v", later, queued)
	}
	s.indexFlowEnded(epoch)
	waitFor(t, s, "the summaries owed not published", func() bool { return s.flow != nil && s.flowRefreshing == 0 })
	quiet(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if builds.Load() != 1 || s.flow == nil || s.indexFlowPending != 0 {
		t.Fatalf("%d summary builds, published %v, pending %v: want the one owed", builds.Load(), s.flow != nil, s.indexFlowPending)
	}
}

// A configuration changing what the summaries read while the index build
// summarizes: that build, of the configuration replaced, is replaced.
func TestConfigurationDuringTheIndexBuildSummaries(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
	})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	started := make(chan context.Context, 4)
	var first atomic.Bool
	s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		started <- ctx
		if first.CompareAndSwap(false, true) { // the first: held until canceled
			<-ctx.Done()
		}
		return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
	})
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	var done sync.WaitGroup
	done.Go(s.buildIndex)
	running := <-started
	_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"flow": {"order": true}}}`)})
	waitFor(t, s, "the summary build of the configuration replaced runs on", func() bool { return running.Err() != nil })
	done.Wait()
	// The replacement build may still be running: quiet cancels whatever is
	// pending, so let it publish first.
	waitFor(t, s, "the summary build after the configuration publishes", func() bool { return s.flow != nil })
	quiet(t, s)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(started) != 1 || s.flow == nil || !s.cfg.FlowOrder {
		t.Fatalf("%d builds after the one replaced, published %v", len(started), s.flow != nil)
	}
}

// No rule reading the summaries as the index build ends its own work, a
// configuration enabling one meanwhile (the open documents still being
// analyzed again) builds them at once.
func TestConfigurationEnablingFlowAfterTheIndexBuildSummarizedNothing(t *testing.T) {
	held, release := make(chan struct{}), make(chan struct{})
	var first atomic.Bool
	slot := acquireSlot
	t.Cleanup(func() { acquireSlot = slot })
	acquireSlot = func(s *Server) {
		if first.CompareAndSwap(false, true) { // the index build's analysis: held
			close(held)
			<-release
		}
		slot(s)
	}
	s, builds, done := pendingIndexFlow(t, map[string]string{"src/a.php": "<?php function f($x) { return $x; }"}, map[string]string{"src/a.php": "<?php function f($x) { return $x; }"})
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		done()
	}()
	<-held
	_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"enabled": true}}}}`)})
	waitFor(t, s, "the summaries waited for the index build's analysis", func() bool { return s.flow != nil && s.flowRefreshing == 0 })
	close(release)
	<-ended
	quiet(t, s) // what the index build queued as it ended done too
	if builds.Load() != 1 {
		t.Fatalf("%d summary builds, want 1", builds.Load())
	}
}
