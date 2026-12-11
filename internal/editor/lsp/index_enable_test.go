package lsp

import (
	"context"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/unescapedhtmloutput"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// A rule reading the project index enabled in custos.json, none needed
// before: the index is built.
func TestEnablingAnIndexRuleBuildsTheIndex(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": false}}}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	s.initialized = true
	if s.needsIndex() {
		t.Fatal("the rule disabled, an index needed: not the case tested")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": true}}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	waitFor(t, s, "rule enabled: no index built", func() bool { return !s.indexing && s.index != nil })
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexStarts != 1 {
		t.Fatalf("%d builds begun", s.indexStarts)
	}
}

// waitFor polls cond until it holds, failing with what past the deadline.
func waitFor(t *testing.T, s *Server, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		ok := cond()
		s.mu.Unlock()
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
		time.Sleep(time.Millisecond)
	}
}

// A rule reading flow summaries enabled while the index is built already:
// the summaries are built.
func TestEnablingAFlowRuleBuildsTheSummaries(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"a.php":       "<?php function f($x) { return $x; }",
	})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if s.engine.NeedsFlow() || s.flow != nil {
		t.Fatal("summaries without a flow rule: not the case tested")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	waitFor(t, s, "flow rule enabled: no summaries built", func() bool { return s.flow != nil })
}

// The first configuration failed (custos.json invalid as the editor
// started), then fixed: the index initialized could not begin is built.
func TestFixedConfigurationBuildsTheIndex(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}) // configured: tried
	s.mu.Lock()
	s.engine, s.cfg, s.initialized = nil, nil, true // as after a failed configuration
	s.mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	waitFor(t, s, "configuration fixed: no index built", func() bool { return !s.indexing && s.index != nil })
}

// Before initialized, a configuration begins no build, with no engine
// before or a rule reading the index enabled since: initialized does.
func TestConfigurationBeforeInitializedBuildsNothing(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": false}}}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	writeTree(t, dir, map[string]string{"custos.json": `{}`})
	if err := s.configure(); err != nil { // the rule enabled
		t.Fatal(err)
	}
	s.mu.Lock()
	s.engine, s.cfg = nil, nil
	s.mu.Unlock()
	if err := s.configure(); err != nil { // no engine before
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexStarts != 0 {
		t.Fatal("a build begun before initialized")
	}
}

// A flow rule enabled, in custos.json, in the editor settings or by a
// configuration put off, analyzes each open document at once (a rule the
// change disables shows without waiting for the summary build), then once
// more with the summaries built.
func TestEnablingAFlowRuleAnalyzesAtOnceAndAfter(t *testing.T) {
	for name, enable := range map[string]func(s *Server, dir string){
		"custos.json": func(s *Server, dir string) {
			writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
			s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
		},
		"put off": func(s *Server, dir string) { // as afterIndex queues it
			writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
			s.queueReconfigure(true)
		},
		"settings": func(s *Server, _ string) {
			_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"enabled": true}}}}`)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
				"a.php":       "<?php function f($x) { return $x; }",
			})
			// The seam swapped before whiteBox: restored after its quiet.
			var mu sync.Mutex
			armed, seen := false, []bool(nil) // each analysis: with the summaries
			slot := acquireSlot
			t.Cleanup(func() { acquireSlot = slot })
			acquireSlot = func(s *Server) {
				s.mu.Lock()
				built := s.flow != nil
				s.mu.Unlock()
				mu.Lock()
				if armed {
					seen = append(seen, built)
				}
				mu.Unlock()
				slot(s)
			}
			s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
			s.initialized = true
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			open := filepath.Join(dir, "a.php")
			uri := "file://" + open
			text := []byte("<?php function f($x) { return $x; }")
			s.mu.Lock()
			s.docs[uri] = &document{uri: uri, path: open, text: text, lines: syntax.NewLineIndex(text), analyzed: -1}
			s.mu.Unlock()
			mu.Lock()
			armed = true
			mu.Unlock()
			enable(s, dir)
			waitFor(t, s, "flow rule enabled: no summaries built", func() bool { return s.flow != nil })
			quiet(t, s)
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(seen, []bool{false, true}) {
				t.Fatalf("analyses with the summaries: %v, want one before, one after", seen)
			}
		})
	}
}

// The last rule reading the index disabled as a build runs: the build is
// canceled, not run to its end for nothing.
func TestDisablingTheIndexRuleCancelsTheBuild(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.mu.Lock()
	ctx := s.indexCtx
	s.mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": false}}}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() == nil {
		t.Fatal("the build runs on with no rule reading the index")
	}
}

// A flow rule enabled again: the summaries kept while it was off are not
// read (stale), until built again.
func TestEnablingAFlowRuleAgainDropsStaleSummaries(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"a.php": "<?php function f($x) { return $x; }"})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if s.flow == nil {
		t.Fatal("no summaries: not the case tested")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`})
	if _, err := s.reconfigure(); err != nil {
		t.Fatal(err)
	}
	writeTree(t, dir, map[string]string{"custos.json": `{}`})
	reflow, err := s.reconfigure()
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !reflow || s.flow != nil {
		t.Fatalf("reflow %v, summaries kept %v", reflow, s.flow != nil)
	}
}

// A flow rule enabled with a build begun for another cause (the paths
// changed) that panics: the summaries are built over the index kept. (A
// build failing to discover its files leaves none to build them from: the
// retry once a project path is created builds both.)
func TestFlowRuleEnabledWithAFailedBuildGetsSummaries(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
	})
	// The seam swapped before whiteBox: restored after its quiet.
	var mu sync.Mutex
	failing := false
	build := buildIndexSymbols
	t.Cleanup(func() { buildIndexSymbols = build })
	buildIndexSymbols = func(ctx context.Context, root string, files []string, opt syntax.Options, options infer.Options) (*index.Index, []string) {
		mu.Lock()
		fail := failing
		mu.Unlock()
		if fail {
			panic("index build crashed")
		}
		return build(ctx, root, files, opt, options)
	}
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	mu.Lock()
	failing = true
	mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src"], "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	waitFor(t, s, "no build failed: not the case tested", func() bool { return s.indexFailed && !s.indexing })
	waitFor(t, s, "flow rule enabled, build failed: no summaries built", func() bool { return s.flow != nil })
}

// initialized sent before initialize: initialize's configuration, the
// first, begins the build initialized could not (no engine then).
func TestFirstConfigurationAfterInitializedBuildsTheIndex(t *testing.T) {
	dir := t.TempDir()
	useRules(t, unknownFuncRule{})
	s := &Server{c: newConn(strings.NewReader(""), io.Discard), docs: map[string]*document{}, sem: make(chan struct{}, 2), root: dir, initialized: true}
	t.Cleanup(func() { quiet(t, s) })
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, "initialized before initialize: no index built", func() bool { return !s.indexing && s.index != nil })
}

// The last rule reading flow summaries disabled as a summary build runs:
// the build is canceled.
func TestDisablingTheFlowRuleCancelsTheSummaryBuild(t *testing.T) {
	dir := t.TempDir()
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.mu.Lock()
	s.flowCtx, s.flowCancel = ctx, cancel                                          // as a summary build running,
	s.flowRefreshing, s.flowAfter = 3, map[string]bool{"file:///edited.php": true} // a document edited meanwhile
	s.mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() == nil {
		t.Fatal("the summary build runs on with no rule reading it")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flowCtx != nil {
		t.Fatal("the canceled build's context handed on")
	}
	// Its own end leaves it (another context then): ended here.
	if s.flowRefreshing != 0 || s.flowAfter != nil || !s.flowPending["file:///edited.php"] {
		t.Fatalf("build still running %d, parked %v, queued again %v", s.flowRefreshing, s.flowAfter, s.flowPending)
	}
}

// A configuration put off enabling a flow rule, in the pass of a batch
// moving the world (an index build begins): the summaries are built once,
// by that build, not over the index it replaces first.
func TestPutOffFlowRuleWithAWorldMovedBuildsOnce(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json":                    `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"a.php":                          "<?php function f($x) { return $x; }",
		"vendor/composer/installed.json": `{"packages": []}`,
	})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	old := project.BuildFlowOrdered
	defer s.setFlowBuilder(nil)
	var mu sync.Mutex
	builds := 0
	s.setFlowBuilder(func(ctx context.Context, files []string, srcs [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		mu.Lock()
		builds++
		mu.Unlock()
		return old(ctx, files, srcs, opt, ix, options, order)
	})
	writeTree(t, dir, map[string]string{
		"custos.json":                    `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`,
		"vendor/composer/installed.json": `{"packages": [], "dev": true}`,
	})
	s.diskQueueMu.Lock() // one pass: the configuration and the batch
	s.diskReconfigure, s.diskStale, s.diskForce = true, true, true
	s.diskQueue = append(s.diskQueue, []fileChange{{URI: "file://" + filepath.Join(dir, "vendor/composer/installed.json"), Type: 2}})
	s.queueRefreshLocked(false)
	s.diskQueueMu.Unlock()
	waitFor(t, s, "no summaries built", func() bool { return !s.indexing && s.index != nil && s.flow != nil })
	quiet(t, s)
	mu.Lock()
	defer mu.Unlock()
	if builds != 1 {
		t.Fatalf("%d flow builds", builds)
	}
}

// A rule reading the index enabled again: the index kept while none read
// it (its world not followed) is not read until built again.
func TestReenabledIndexRuleReadsNoKeptIndex(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"a.php": "<?php function f() {}"})
	// The seam swapped before whiteBox: restored after its quiet.
	release := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	var mu sync.Mutex
	hold := false
	build := buildIndexSymbols
	t.Cleanup(func() { buildIndexSymbols = build })
	buildIndexSymbols = func(ctx context.Context, root string, files []string, opt syntax.Options, options infer.Options) (*index.Index, []string) {
		mu.Lock()
		h := hold
		mu.Unlock()
		if h {
			<-release
		}
		return build(ctx, root, files, opt, options)
	}
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": false}}}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	hold = true
	mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	kept := s.index != nil
	s.mu.Unlock()
	once.Do(func() { close(release) })
	if kept {
		t.Fatal("the index kept unread is read again before it is built")
	}
	waitFor(t, s, "rule enabled again: no index built", func() bool { return !s.indexing && s.index != nil })
}

// A flow rule enabled in the batch creating the project path a failed
// build missed, or in the settings taken in the same pass: the build tried
// again builds the summaries, once, not first over the index it replaces.
func TestFlowRuleEnabledWithAFailedBuildRetriedBuildsOnce(t *testing.T) {
	for _, route := range []string{"custos.json", "settings"} {
		t.Run(route, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"custos.json": `{"paths": ["src"], "rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
				"src/a.php":   "<?php function f($x) { return $x; }",
			})
			s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
			s.initialized = true
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			s.mu.Lock()
			old := s.index
			s.mu.Unlock()
			var mu sync.Mutex
			var read []*index.Index
			s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
				mu.Lock()
				read = append(read, ix)
				mu.Unlock()
				return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
			})
			// A project path missing: the build fails, the index kept.
			writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src", "lib"], "rules": {"UnescapedHtmlOutput": {"enabled": false}}}`})
			if err := s.configure(); err != nil {
				t.Fatal(err)
			}
			waitFor(t, s, "no build failed: not the case tested", func() bool { return s.indexFailed && !s.indexing && s.index == old })
			writeTree(t, dir, map[string]string{"lib/b.php": "<?php function g($x) { return $x; }"})
			batch := []fileChange{{URI: "file://" + filepath.Join(dir, "lib"), Type: 1}}
			if route == "custos.json" {
				writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src", "lib"], "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
				batch = append(batch, fileChange{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2})
				s.queueFileChanges(batch)
			} else {
				// As the settings handler does, the worker held: the
				// refresh and the batch taken in one pass.
				s.diskMu.Lock()
				s.mu.Lock()
				s.initOpts = []byte(`{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`)
				s.mu.Unlock()
				if reflow, err := s.reconfigure(); err != nil || !reflow {
					s.diskMu.Unlock()
					t.Fatalf("flow rule enabled: summaries owed %v (%v)", reflow, err)
				}
				s.queueConfiguredRefresh()
				s.queueFileChanges(batch)
				s.diskMu.Unlock()
			}
			waitFor(t, s, "build not tried again", func() bool { return !s.indexing && s.index != old && s.index != nil && s.flow != nil })
			quiet(t, s)
			mu.Lock()
			defer mu.Unlock()
			for _, ix := range read {
				if ix == old {
					t.Fatalf("summaries built over the index the build replaces (%d builds)", len(read))
				}
			}
			if len(read) != 1 {
				t.Fatalf("%d summary builds, want 1", len(read))
			}
		})
	}
}

// An index build failing as the summaries a flow rule enabled are built
// over the index it kept: that summary build runs on, not started again.
func TestFailedBuildKeepsTheSummaryBuildRunning(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
	})
	build, recovery := buildIndexSymbols, recoverIndex
	t.Cleanup(func() { buildIndexSymbols, recoverIndex = build, recovery })
	recoverIndex = func(run func()) { run() } // done when the build returns
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	started, release := make(chan context.Context, 4), make(chan struct{})
	var first atomic.Bool
	var calls sync.WaitGroup
	s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		select {
		case started <- ctx:
		default: // counted enough
		}
		if first.CompareAndSwap(false, true) { // the first: blocked until released
			<-release
		}
		return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
	})
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	reflow, err := s.reconfigure()
	if err != nil || !reflow {
		t.Fatalf("flow rule enabled: summaries owed %v (%v)", reflow, err)
	}
	calls.Add(1)
	go func() {
		defer calls.Done()
		s.refreshFlow()
	}()
	waitFor(t, s, "summary build not started", func() bool { return len(started) == 1 })
	running := <-started
	started <- running // kept counted
	buildIndexSymbols = func(context.Context, string, []string, syntax.Options, infer.Options) (*index.Index, []string) {
		panic("index build crashed")
	}
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	s.mu.Lock()
	failed := s.indexFailed
	s.mu.Unlock()
	if !failed {
		t.Fatal("no build failed: not the case tested")
	}
	if running.Err() != nil {
		t.Fatal("the summary build over the index kept started again")
	}
	if len(started) != 1 {
		t.Fatal("a second summary build began over the index kept")
	}
	close(release)
	calls.Wait()
	waitFor(t, s, "no summaries built", func() bool { return s.flow != nil })
}

// The same, the index build that crashes begun by another configuration:
// the summary build running read the configuration replaced, and
// publishes nothing; they are built again over the index kept.
func TestFailedBuildOfANewConfigurationBuildsTheSummaries(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
		"lib/b.php":   "<?php function g($x) { return $x; }",
	})
	build, recovery := buildIndexSymbols, recoverIndex
	t.Cleanup(func() { buildIndexSymbols, recoverIndex = build, recovery })
	recoverIndex = func(run func()) { run() } // done when the build returns
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	started, release := make(chan struct{}, 4), make(chan struct{})
	var first atomic.Bool
	s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		select {
		case started <- struct{}{}:
		default: // counted enough
		}
		if first.CompareAndSwap(false, true) { // the first: blocked until released
			<-release
		}
		return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
	})
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	if reflow, err := s.reconfigure(); err != nil || !reflow {
		t.Fatalf("flow rule enabled: summaries owed %v (%v)", reflow, err)
	}
	var calls sync.WaitGroup
	calls.Add(1)
	go func() {
		defer calls.Done()
		s.refreshFlow()
	}()
	waitFor(t, s, "summary build not started", func() bool { return len(started) == 1 })
	buildIndexSymbols = func(context.Context, string, []string, syntax.Options, infer.Options) (*index.Index, []string) {
		panic("index build crashed")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src", "lib"], "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, "no build failed: not the case tested", func() bool { return s.indexFailed && !s.indexing && s.index != nil })
	close(release)
	calls.Wait()
	waitFor(t, s, "the build of the configuration replaced kept for the summaries: none built", func() bool { return s.flow != nil })
}

// A flow rule enabled with no index to build the summaries over (its
// build failed, a project path missing): each open document is analyzed
// once, not before a summary build that never runs as well.
func TestEnablingAFlowRuleWithNoIndexAnalyzesOnce(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"paths": ["src", "lib"], "rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
	})
	var mu sync.Mutex
	armed, analyses := false, 0
	slot, recovery := acquireSlot, recoverIndex
	t.Cleanup(func() { acquireSlot, recoverIndex = slot, recovery })
	recoverIndex = func(run func()) { run() } // done when the build returns
	acquireSlot = func(s *Server) {
		mu.Lock()
		if armed {
			analyses++
		}
		mu.Unlock()
		slot(s)
	}
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	if s.index != nil || !s.indexFailed {
		t.Fatal("no build failed: not the case tested")
	}
	open := filepath.Join(dir, "src", "a.php")
	uri := "file://" + open
	text := []byte("<?php function f($x) { return $x; }")
	s.mu.Lock()
	s.docs[uri] = &document{uri: uri, path: open, text: text, lines: syntax.NewLineIndex(text), analyzed: -1}
	s.mu.Unlock()
	mu.Lock()
	armed = true
	mu.Unlock()
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src", "lib"], "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	quiet(t, s)
	mu.Lock()
	defer mu.Unlock()
	if analyses != 1 {
		t.Fatalf("%d analyses, want 1", analyses)
	}
}

// A flow rule enabled, then another setting changed before the summary
// build it began ends: that build, of the configuration replaced,
// publishes nothing, and the summaries are built again for the new one.
func TestSecondConfigurationDuringTheFirstSummaryBuild(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
	})
	var mu sync.Mutex
	var analyzed []*config.Config // the configuration of each analysis
	slot := acquireSlot
	t.Cleanup(func() { acquireSlot = slot })
	acquireSlot = func(s *Server) {
		s.mu.Lock()
		cfg := s.cfg
		s.mu.Unlock()
		mu.Lock()
		analyzed = append(analyzed, cfg)
		mu.Unlock()
		slot(s)
	}
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	open := filepath.Join(dir, "src", "a.php")
	uri := "file://" + open
	text := []byte("<?php function f($x) { return $x; }")
	s.mu.Lock()
	s.docs[uri] = &document{uri: uri, path: open, text: text, lines: syntax.NewLineIndex(text), analyzed: -1}
	s.mu.Unlock()
	started, release := make(chan struct{}, 4), make(chan struct{})
	var first atomic.Bool
	s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		select {
		case started <- struct{}{}:
		default: // counted enough
		}
		if first.CompareAndSwap(false, true) { // the first: held until released or canceled
			select {
			case <-release:
			case <-ctx.Done():
			}
		}
		return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
	})
	_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"enabled": true}}}}`)})
	waitFor(t, s, "summary build not started", func() bool { return len(started) == 1 })
	_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"enabled": true, "severity": "error"}}}}`)})
	s.mu.Lock()
	second := s.cfg
	s.mu.Unlock()
	waitFor(t, s, "the second configuration analyzed only after the build it replaced", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Contains(analyzed, second)
	})
	close(release)
	waitFor(t, s, "the summary build of the configuration replaced kept: none built for the new one", func() bool { return s.flow != nil })
}

// A flow rule with no summaries over the index a failed build kept (a
// project path missing: no summary build can discover the files either):
// another configuration owes none, only one enabling a flow rule does.
func TestFailedBuildOwesNoSummariesToEachConfiguration(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"custos.json": `{"paths": ["src"], "rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
		"src/a.php":   "<?php function f($x) { return $x; }",
	})
	recovered := make(chan struct{})
	recovery := recoverIndex
	t.Cleanup(func() { recoverIndex = recovery })
	recoverIndex = func(run func()) { // done, and waited for, before reconfiguring
		run()
		close(recovered)
	}
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src", "lib"], "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, "no build failed: not the case tested", func() bool {
		return s.indexFailed && !s.indexing && s.index != nil && s.flow == nil
	})
	receive(t, recovered, "the failed build not recovered")
	s.mu.Lock()
	s.initOpts = []byte(`{"rules": {"UnescapedHtmlOutput": {"severity": "error"}}}`)
	s.mu.Unlock()
	if reflow, err := s.reconfigure(); err != nil || reflow {
		t.Fatalf("summaries owed %v (%v): a build for each configuration", reflow, err)
	}
}

// The same over the index a crashed build kept, the summary build begun by
// its recovery: a configuration changing what the summaries read builds
// them again; one changing only a severity lets that build publish.
func TestConfigurationDuringTheSummaryBuildOfACrashedIndex(t *testing.T) {
	for _, tc := range []struct {
		name, settings string
		kept           bool
	}{
		{"flow order", `{"flow": {"order": true}, "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`, false},
		{"severity", `{"rules": {"UnescapedHtmlOutput": {"severity": "error"}}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{
				"custos.json": `{"rules": {"UnescapedHtmlOutput": {"enabled": false}}}`,
				"src/a.php":   "<?php function f($x) { return $x; }",
			})
			build, recovery := buildIndexSymbols, recoverIndex
			t.Cleanup(func() { buildIndexSymbols, recoverIndex = build, recovery })
			recoverIndex = func(run func()) { run() } // done when the build returns
			var mu sync.Mutex
			var analyzed []*config.Config // the configuration of each analysis
			slot := acquireSlot
			t.Cleanup(func() { acquireSlot = slot })
			acquireSlot = func(s *Server) {
				s.mu.Lock()
				cfg := s.cfg
				s.mu.Unlock()
				mu.Lock()
				analyzed = append(analyzed, cfg)
				mu.Unlock()
				slot(s)
			}
			s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
			s.initialized = true
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			open := filepath.Join(dir, "src", "a.php")
			uri := "file://" + open
			text := []byte("<?php function f($x) { return $x; }")
			s.mu.Lock()
			s.docs[uri] = &document{uri: uri, path: open, text: text, lines: syntax.NewLineIndex(text), analyzed: -1}
			s.mu.Unlock()
			started, release := make(chan context.Context, 4), make(chan struct{})
			s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
				select {
				case started <- ctx:
				default: // counted enough
				}
				select { // held until released or canceled
				case <-release:
				case <-ctx.Done():
				}
				return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
			})
			buildIndexSymbols = func(context.Context, string, []string, syntax.Options, infer.Options) (*index.Index, []string) {
				panic("index build crashed")
			}
			writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src"], "rules": {"UnescapedHtmlOutput": {"enabled": true}}}`})
			s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
			waitFor(t, s, "no summary build over the index kept", func() bool { return s.indexFailed && len(started) == 1 })
			first := <-started
			_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": ` + tc.settings + `}`)})
			s.mu.Lock()
			second := s.cfg
			s.mu.Unlock()
			if !tc.kept {
				waitFor(t, s, "the build of the configuration replaced runs on", func() bool { return first.Err() != nil })
			}
			waitFor(t, s, "the new configuration not analyzed", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return slices.Contains(analyzed, second)
			})
			close(release)
			waitFor(t, s, "no summaries published", func() bool { return s.flow != nil && s.flowRefreshing == 0 })
			ran := first.Err() == nil
			quiet(t, s) // the work queued meanwhile done
			if tc.kept && (!ran || len(started) != 0) {
				t.Fatalf("the build running replaced %v, %d more begun", !ran, len(started))
			}
		})
	}
}

// Summaries built, a full build of them running (a file changed on
// disk), another configuration (the settings, or initialize again): that
// build is replaced by one of the new configuration, not left to publish
// nothing, when the configuration changes what it reads; it publishes
// when not.
func TestConfigurationDuringASummaryRebuild(t *testing.T) {
	for _, route := range []string{"settings", "configure", "severity"} {
		t.Run(route, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{"src/a.php": "<?php function f($x) { return $x; }"})
			s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
			s.initialized = true
			if !s.beginIndexing() {
				t.Fatal("index not requested")
			}
			s.buildIndex()
			waitFor(t, s, "no summaries built", func() bool { return s.flow != nil })
			quietFlow := s.flow
			started, held := make(chan context.Context, 4), make(chan context.Context, 1)
			release := make(chan struct{})
			var first atomic.Bool
			s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
				select {
				case started <- ctx:
				default: // counted enough
				}
				if first.CompareAndSwap(false, true) { // the first: held until released or canceled
					held <- ctx
					select {
					case <-release:
					case <-ctx.Done():
					}
				}
				return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
			})
			var calls sync.WaitGroup
			calls.Add(1)
			go func() {
				defer calls.Done()
				s.refreshFlow()
			}()
			running := <-held
			switch route {
			case "settings":
				_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"flow": {"order": true}}}`)})
			case "configure": // as initialize again
				s.mu.Lock()
				s.initOpts = []byte(`{"flow": {"order": true}}`)
				s.mu.Unlock()
				if err := s.configure(); err != nil {
					t.Fatal(err)
				}
			case "severity":
				_, _ = s.handle(&message{Method: "workspace/didChangeConfiguration", Params: []byte(`{"settings": {"rules": {"UnescapedHtmlOutput": {"severity": "error"}}}}`)})
				if running.Err() != nil {
					t.Fatal("the build running replaced: it reads what it did")
				}
				close(release)
			}
			if route != "severity" {
				waitFor(t, s, "the build of the configuration replaced runs on", func() bool { return running.Err() != nil })
			}
			calls.Wait()
			waitFor(t, s, "no summaries published for the new configuration", func() bool { return s.flow != quietFlow && s.flowRefreshing == 0 })
			if route == "severity" && len(started) != 1 {
				t.Fatalf("%d builds begun, want the one running", len(started))
			}
		})
	}
}

// The same, the configuration beginning an index build that crashes: its
// recovery builds the summaries the build replaced was to.
func TestConfigurationDuringASummaryRebuildCrashingTheIndexBuild(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"src/a.php": "<?php function f($x) { return $x; }",
		"lib/b.php": "<?php function g($x) { return $x; }",
	})
	build, recovery := buildIndexSymbols, recoverIndex
	t.Cleanup(func() { buildIndexSymbols, recoverIndex = build, recovery })
	recovered := make(chan struct{}, 1)
	recoverIndex = func(run func()) { // done when the build returns
		run()
		recovered <- struct{}{}
	}
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{}, unescapedhtmloutput.New())
	s.initialized = true
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFor(t, s, "no summaries built", func() bool { return s.flow != nil })
	old := s.flow
	held := make(chan context.Context, 1)
	var first atomic.Bool
	s.setFlowBuilder(func(ctx context.Context, files []string, sources [][]byte, opt syntax.Options, ix *index.Index, options flow.Options, order map[string]int) *project.FlowBuild {
		if first.CompareAndSwap(false, true) { // the first: held until canceled
			held <- ctx
			<-ctx.Done()
		}
		return project.BuildFlowRecorded(ctx, files, sources, opt, ix, options, order)
	})
	var calls sync.WaitGroup
	calls.Add(1)
	go func() {
		defer calls.Done()
		s.refreshFlow()
	}()
	running := receive(t, held, "summary build not started")
	buildIndexSymbols = func(context.Context, string, []string, syntax.Options, infer.Options) (*index.Index, []string) {
		panic("index build crashed")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"paths": ["src", "lib"]}`})
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, s, "the build of the configuration replaced runs on", func() bool { return running.Err() != nil })
	calls.Wait()
	receive(t, recovered, "the failed build not recovered")
	waitFor(t, s, "the rebuild replaced lost: the summaries kept as they were", func() bool { return s.flow != old })
}

// receive waits for a value on ch, failing with what past the deadline.
func receive[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testbudget.Of(5 * time.Second)):
		t.Fatal(what)
		panic("unreachable")
	}
}
