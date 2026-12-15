package lsp

import (
	"bytes"
	"context"
	"path/filepath"
	"slices"
	"time"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
)

// beginIndexing reports whether an enabled rule needs cross-file symbols
// and, if so, marks the index as being built: file changes arriving from
// now on are queued for buildIndex instead of being dropped. A
// configuration restarting the build marks it so first (see reconfigure):
// until this begins the build, indexing holds changes with no build (nor
// indexCtx) of its own.
func (s *Server) beginIndexing() bool {
	// What the build will read of the world, or a later version: read with
	// no lock held.
	s.mu.Lock()
	cfg, needed := s.cfg, s.engine != nil && s.engine.NeedsIndex()
	s.mu.Unlock()
	stamp, key := "", ""
	if needed && cfg != nil {
		stamp, key = project.InstalledStamp(cfg.Root), project.ComposerWorldKey(cfg.Root)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil || !s.engine.NeedsIndex() {
		return false
	}
	s.indexing, s.indexFailed = true, false
	s.indexGeneration++
	s.indexStarts++
	s.buildStamp, s.buildKey = stamp, key
	if s.indexCancel != nil {
		s.indexCancel() // superseded: stop indexing for it
	}
	s.indexCtx, s.indexCancel = context.WithCancel(s.lifetime())
	return true
}

// abandonIndex ends a failed index build, unless a later one replaced it
// or it ended already: analyses go on without the project index it was to
// build. As a finished build does, it takes the changes queued meanwhile (a
// document closed, a file changed on disk) and replays them before any file
// event arriving after them (see diskMu), then analyzes the open documents
// again, on a goroutine guarded on its own: it may run in a recover handler.
func (s *Server) abandonIndex(cfg *config.Config, generation uint64) {
	s.diskMu.Lock()
	s.mu.Lock()
	// A flow or cost publication meanwhile swaps the engine, not the build.
	abandoned := s.indexing && s.indexGeneration == generation && s.cfg == cfg
	var unread, pending []fileChange
	if abandoned {
		unread, pending = s.unread, s.pending // in the order they came (see applyOrHold)
		s.indexing, s.indexFailed, s.unread, s.pending = false, true, nil, nil
		if s.indexCancel != nil {
			s.indexCancel() // nothing reads the build's context any longer
			s.indexCancel = nil
		}
	}
	stopping := s.lifetime().Err() != nil
	// A flow rule left with no summaries (enabled as the build began, which
	// was to build them), or with a rebuild a configuration replaced
	// (owed): built over the index kept, unless the files could
	// not be discovered (the build failing so), which the retry builds.
	// A full build running that publishes (of the current epoch, its
	// inputs still in use: not one of a configuration replaced since)
	// builds them.
	running := s.flowRefreshing == s.flowEpoch && s.flowRefreshRead == flowInputs{s.cfg, s.index, s.flowBuild, s.flowTyped}
	unbuilt := s.index != nil && (s.flow == nil || s.flowOwed) && s.engine != nil && s.engine.NeedsFlow() && !running
	s.mu.Unlock()
	if !abandoned || stopping {
		s.diskMu.Unlock()
		return
	}
	recoverIndex(func() {
		defer s.guard("index recovery", nil)
		reflow := func() bool {
			defer s.diskMu.Unlock()
			// The world compared already: none read. The changes beginning
			// the build failing retry it no more; those since may.
			reflow := s.replay(unread, false, false)
			return s.replay(pending, false, true) || reflow
		}()
		s.refreshAfter(true, reflow || unbuilt, false, nil)
		s.afterIndex() // once the documents are analyzed
	})
}

// replay applies the file changes held back during an index build, and
// reports whether the flow summaries need a build: a panic applying them
// is logged, and the build and analysis that follow run all the same.
// Their inputs (configuration, baseline, world, format settings, roots)
// were looked at as they arrived: what changed restarted the build. The
// composer.json key and the installed.json stamp were compared with those
// there as the build began, not with those its world read: with
// published, they are compared again with these, and a change undone
// meanwhile builds again.
func (s *Server) replay(queued []fileChange, published, retry bool) (reflow bool) {
	if len(queued) == 0 {
		return false
	}
	defer s.guard("replaying file changes", func() { reflow = true })
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	began := published && cfg != nil && s.needsIndex() && s.worldMoved(cfg.Root, queued, true) && s.beginIndexing()
	if began {
		go s.buildIndex() // waits for diskMu, held: the changes are held first
	}
	_, reflow = s.applyOrHold(queued, began, retry)
	return reflow
}

// applyOrHold applies file changes to the index (see applyToIndex), or,
// when they began the index build running, holds them for it: it reads
// them from disk, and replays them only if it fails. The caller holds
// diskMu: the build ends after.
func (s *Server) applyOrHold(changes []fileChange, began, retry bool) (refresh, reflow bool) {
	if began {
		s.mu.Lock()
		held := s.indexing // not ended since by a configuration needing no index
		if held {
			// Those queued before them too: the build read them, and on its
			// failure they replay first, in the order they came.
			s.unread = slices.Concat(s.unread, s.pending, changes)
			s.pending = nil
		}
		s.mu.Unlock()
		if held {
			return false, false
		}
	}
	return s.applyToIndex(changes, retry)
}

// queueFileChanges applies a batch of watched-file events after those
// queued before it, on the worker it starts when none runs.
func (s *Server) queueFileChanges(changes []fileChange) {
	s.diskQueueMu.Lock()
	defer s.diskQueueMu.Unlock()
	s.diskQueue = append(s.diskQueue, changes)
	if !s.diskWorking {
		s.diskWorking = true
		go s.applyFileChanges()
	}
}

// applyFileChanges applies the queued batches of file events in order,
// until none is left: all those queued at once in one pass, so a burst of
// batches costs one flow build and one analysis of the open documents.
func (s *Server) applyFileChanges() {
	for {
		s.diskQueueMu.Lock()
		if len(s.diskQueue) == 0 && !s.diskRefresh {
			s.diskWorking = false
			s.diskQueueMu.Unlock()
			return
		}
		batch, refresh, reflow := slices.Concat(s.diskQueue...), s.diskRefresh, s.diskReflow
		fresh := s.diskFresh
		if s.diskStale || len(batch) > 0 {
			fresh = nil // something else changed: every document is analyzed
		}
		reconfigure, force := s.diskReconfigure, s.diskForce
		early := s.diskEarly // a configuration owes the summaries (see refreshAfter)
		s.diskQueue, s.diskRefresh, s.diskReflow, s.diskEarly, s.diskReconfigure, s.diskForce = nil, false, false, false, false, false
		// diskFreshSeq stays: a request of an earlier install arriving late
		// may have read the index before a later one.
		s.diskFresh, s.diskStale = nil, false
		s.diskQueueMu.Unlock()
		func() {
			s.diskMu.Lock()
			defer s.diskMu.Unlock()
			// Changes applied before a panic are followed by a rebuild.
			defer s.guard("file changes", func() { refresh, reflow = true, true })
			owed := reconfigure && s.reconfigureStale(force)
			s.mu.Lock()
			starts := s.indexStarts
			s.mu.Unlock()
			changed, rebuild, configured := s.applyChanges(batch)
			s.mu.Lock()
			began := s.indexStarts != starts
			s.mu.Unlock()
			// The summaries a flow rule enabled needs (from these files or
			// the settings); a build begun since builds them.
			early = (early || configured || owed) && !began
			refresh, reflow = refresh || changed, reflow || rebuild || early
		}()
		// Once for the batch and the refreshes queued with it, as a replay
		// does: an index build ending meanwhile publishes without waiting.
		func() {
			defer s.guard("analyzing again", nil)
			s.refreshAfter(refresh, reflow, early, fresh)
		}()
	}
}

// queueRefresh has the file event worker analyze every document again
// (building the views they read first, and the flow summaries when
// reflow), off the goroutine dispatching requests: on a large project that
// takes seconds.
func (s *Server) queueRefresh(reflow bool) {
	s.diskQueueMu.Lock()
	defer s.diskQueueMu.Unlock()
	s.diskStale = true
	s.queueRefreshLocked(reflow)
}

// queueConfiguredRefresh is queueRefresh for a configuration owing the
// flow summaries: the documents are analyzed before the build too.
func (s *Server) queueConfiguredRefresh() {
	s.diskQueueMu.Lock()
	defer s.diskQueueMu.Unlock()
	s.diskStale, s.diskEarly = true, true // the build too (see applyFileChanges)
	s.queueRefreshLocked(false)
}

// queueReconfigure has the file event worker configure again, then
// analyze every document.
func (s *Server) queueReconfigure(force bool) {
	s.diskQueueMu.Lock()
	defer s.diskQueueMu.Unlock()
	s.diskReconfigure, s.diskStale = true, true
	s.diskForce = s.diskForce || force
	s.queueRefreshLocked(false)
}

// queueRefreshAfter queues the refresh an edit of uri installed (plain
// install seq) asks for, its own analysis published as snapshot (0 for
// none): when only edits ask for the refresh, the document of the latest
// install is left as it is if that analysis still stands (it read the
// index with every plain install up to its own; one coming later asks for
// a refresh of its own).
func (s *Server) queueRefreshAfter(seq uint64, uri string, snapshot uint64) {
	s.diskQueueMu.Lock()
	defer s.diskQueueMu.Unlock()
	if seq > s.diskFreshSeq {
		// Not published (0), it never matches the document's (see
		// reanalyzeBut).
		s.mu.Lock()
		s.diskFreshSeq, s.diskFresh = seq, &freshAnalysis{uri: uri, doc: s.docs[uri], snapshot: snapshot, baseline: s.baseline}
		s.mu.Unlock()
	}
	s.queueRefreshLocked(false)
}

// queueRefreshLocked queues a refresh; s.diskQueueMu is held.
func (s *Server) queueRefreshLocked(reflow bool) {
	s.diskRefresh = true
	s.diskReflow = s.diskReflow || reflow
	if !s.diskWorking {
		s.diskWorking = true
		go s.applyFileChanges()
	}
}

// buildIndex indexes the workspace (and vendor) after beginIndexing, then
// re-analyzes open documents.
func (s *Server) buildIndex() {
	s.mu.Lock()
	// beginIndexing set indexCtx: it ends when a later build replaces this
	// one, or when the server stops.
	cfg, generation, ctx := s.cfg, s.indexGeneration, s.indexCtx
	s.mu.Unlock()
	// It runs on its own goroutine, outside the request guards.
	defer s.guard("index", func() { s.abandonIndex(cfg, generation) })
	start := time.Now()
	var paths []string
	for _, p := range cfg.Paths {
		paths = append(paths, filepath.Join(cfg.Root, p))
	}
	files, err := discoverIndexFiles(paths, cfg.Exclude)
	if err != nil {
		s.logf("index: %v", err)
		s.abandonIndex(cfg, generation)
		return
	}
	indexed, skipped := project.IndexSourcesSkipping(cfg.Root, files, paths, cfg.Exclude)
	ix, unread := buildIndexSymbols(ctx, cfg.Root, indexed, cfg.Parse(), cfg.Infer())
	skipped.Files = append(skipped.Files, unread...)
	// As the world reads them, next.
	worldStamp, worldKey := project.InstalledStamp(cfg.Root), project.ComposerWorldKey(cfg.Root)
	ix.SetWorld(composerWorld(cfg.Root, paths, indexed, skipped, ix))
	// The disk holds no unsaved edit: index the open buffers again, parsed
	// outside the lock.
	s.mu.Lock()
	// One view a path: the one installed (see indexBuffers).
	buffers := make(map[*document][]byte, len(s.docs))
	for _, uri := range s.bufferURIs() {
		d := s.docs[uri]
		buffers[d] = d.text
	}
	s.mu.Unlock()
	parsed := make(map[*document]*index.FileSymbols, len(buffers))
	for d, text := range buffers {
		parsed[d] = extractSource(cfg, d.path, text)
	}
	// The changes queued meanwhile replay before any file event arriving
	// after them (see diskMu).
	// What the open buffers changed of the files built: those resting on it
	// are settled again once the lock is released (see indexBuffers).
	var changes [][2]*index.FileSymbols
	// The flow epoch of the index published: the wait for its summary
	// build is this build's to end (see indexFlowEnded), not that of a
	// build a change replayed below begins.
	var epoch uint64
	published := func() bool {
		s.diskMu.Lock()
		defer s.diskMu.Unlock()
		queued, ok := func() ([]fileChange, bool) {
			s.mu.Lock()
			defer s.mu.Unlock() // a panic here leaves no lock held
			// A flow or cost publication on the old index meanwhile swapped
			// the engine: the index replaces it all the same.
			if ctx.Err() != nil || s.cfg != cfg || s.indexGeneration != generation {
				return nil, false // replaced (its index may be incomplete) or the server stops
			}
			changes = indexBuffers(ix, cfg, s.docs, s.bufferURIs(), buffers, parsed)
			s.engine = s.engine.WithIndex(ix)
			s.index, s.worldKey, s.worldStamp = ix, worldKey, worldStamp
			s.symbols = nil // it holds the index replaced
			s.flowEpoch++   // the build in use read the index replaced
			s.indexFlowPending, epoch = s.flowEpoch, s.flowEpoch
			s.flowTypedStates = nil
			s.indexing = false
			queued := s.pending
			s.pending, s.unread = nil, nil // unread: read from disk
			return queued, true
		}()
		if !ok {
			return false
		}
		// Replayed once the index is published; the build and analysis
		// below follow them, even after a panic replaying them.
		s.replay(queued, true, true)
		return true
	}()
	if !published {
		return
	}
	defer s.afterIndex()
	defer s.indexFlowEnded(epoch) // should what follows panic
	// Before the build below reads them.
	s.installing(func() { s.resettle(ix, cfg, changes...) })
	// One flow build, over the final index and the open buffers: none
	// when no rule reads them.
	s.refreshFlow()
	s.indexFlowEnded(epoch)
	n, _, _, _ := ix.Stats()
	s.logf("indexed %d files in %v", n, time.Since(start).Round(time.Millisecond))
	s.reanalyzeAll()
}

// indexFlowEnded ends the wait for the summary build the index build that
// published the index of epoch begins: one it never began (no rule read
// the summaries then, or it panicked first) leaves the summaries a
// configuration owes meanwhile to be built. A later index build's wait is
// left to it.
func (s *Server) indexFlowEnded(epoch uint64) {
	s.mu.Lock()
	if epoch == 0 || s.indexFlowPending != epoch {
		s.mu.Unlock()
		return
	}
	owed := s.flowOwed
	s.indexFlowPending = 0
	s.mu.Unlock()
	if owed {
		s.queueConfiguredRefresh()
	}
}

// indexBuffers adds the declarations of the open documents docs to ix:
// those parsed from buffers when a document still holds that text, else
// parsed again (an edit or an open landed meanwhile).
func indexBuffers(ix *index.Index, cfg *config.Config, docs map[string]*document, uris map[string]string, buffers map[*document][]byte, parsed map[*document]*index.FileSymbols) (changes [][2]*index.FileSymbols) {
	for _, uri := range uris {
		d := docs[uri]
		fs, ok := parsed[d]
		if !ok || !bytes.Equal(buffers[d], d.text) {
			fs = extractSource(cfg, d.path, d.text)
		}
		before := ix.Symbols(d.path)
		ix.DropStaleInferredReplacing(fs)
		ix.Add(fs)
		changes = append(changes, [2]*index.FileSymbols{before, fs})
	}
	return changes
}

// bufferURIs returns, by path open, the URI of the document openBuffer
// takes; s.mu held.
func (s *Server) bufferURIs() map[string]string {
	uris := make(map[string]string, len(s.docs))
	for uri, d := range s.docs {
		if u, ok := uris[d.path]; !ok || preferred(d, s.docs[u]) {
			uris[d.path] = uri
		}
	}
	return uris
}

// preferred reports whether the buffer of d, open on the path of o, is
// taken over that of o: of the views open, the one touched last (edited,
// or opened first on the path), else the one open longest (else, for
// documents set by hand, the smallest URI).
func preferred(d, o *document) bool {
	if d.touched != o.touched {
		return d.touched > o.touched
	}
	if d.opened != o.opened {
		return d.opened < o.opened
	}
	return d.uri < o.uri
}

// touch marks d the view of its path edited, or opened first, last;
// s.mu held.
func (s *Server) touch(d *document) {
	s.touches++
	d.touched = s.touches
}

// resettle extracts and adds again, read with source, the files whose
// settled symbols rest on what changes (before, after) changed (see
// index.Dependents), then those resting on what reading them anew changed:
// a file may differ from what the index held (saved, or a buffer, before
// its own change is applied); it reports whether it added any. Read again
// from the same text, a file differs only in what it derives from others
// (inferred returns, linked types), which no file rests on: each changes
// what others rest on once at most, and the work ends.
func resettle(ix *index.Index, cfg *config.Config, changes [][2]*index.FileSymbols, source func(path string) ([]byte, bool), logf func(format string, args ...any)) bool {
	added := false
	for len(changes) > 0 {
		// The files resting on any change of this round, each read once.
		var paths []string
		for _, ch := range changes {
			paths = append(paths, ix.Dependents(ch[0], ch[1])...)
		}
		slices.Sort(paths)
		changes = nil
		for _, path := range slices.Compact(paths) {
			ch, changed, failed := readAgain(ix, cfg, path, source)
			if failed != nil {
				// Left as the index holds it, maybe resting on what changed:
				// what was built on it is built again all the same.
				logf("reading %s again failed: %v", path, failed)
				added = true
			}
			if changed {
				changes = append(changes, ch)
				added = true
			}
		}
	}
	return added
}

// readAgain extracts and adds again, read with source, the file at path,
// and returns the change when it differs from what the index held. A file
// gone, or whose reading panics (failed), is left as the index holds it:
// the other files resting on a change are read all the same.
func readAgain(ix *index.Index, cfg *config.Config, path string, source func(path string) ([]byte, bool)) (ch [2]*index.FileSymbols, changed bool, failed any) {
	defer func() {
		if r := recover(); r != nil {
			changed, failed = false, r
		}
	}()
	src, ok := source(path)
	if !ok {
		return ch, false, nil // gone: a disk event removes it
	}
	was := ix.Symbols(path)
	now := addKept(ix, cfg, path, src)
	// Read the same: nothing built on it changes.
	return [2]*index.FileSymbols{was, now}, index.Fingerprint(was) != index.Fingerprint(now), nil
}

// installing runs f with installMu held, released even when f panics.
func (s *Server) installing(f func()) {
	s.installMu.Lock()
	defer s.installMu.Unlock()
	f()
}

// resettle is resettle reading open buffers first, then the disk; it is
// called with installMu held, so a pause installing a dependent's buffer
// meanwhile is not taken back, and holds it while the dependents are read
// and parsed (a change others rest on is rare). Files added again may have
// been read by summaries built: the caller moves the epoch, and builds
// them again or has the next pause do it.
func (s *Server) resettle(ix *index.Index, cfg *config.Config, changes ...[2]*index.FileSymbols) bool {
	source := func(path string) ([]byte, bool) {
		s.mu.Lock()
		buffer, open := s.openBuffer(path)
		s.mu.Unlock()
		if open {
			return buffer, true
		}
		src, err := readChanged(path)
		return src, err == nil
	}
	return resettle(ix, cfg, changes, source, s.logf)
}

// indexWorkspace indexes files, taking the declarations of unchanged ones
// from the cache the command line shares (see project.SymbolCache), and
// returns the files whose declarations it could not read.
func indexWorkspace(ctx context.Context, root string, files []string, opt syntax.Options, options infer.Options) (*index.Index, []string) {
	var cache *project.SymbolCache
	if dir := project.CacheDir(); dir != "" {
		cache = project.OpenSymbolCache(dir, root, opt, options)
	}
	return project.BuildIndexUnread(ctx, files, opt, options, cache)
}

// Test seams also keep each build's filesystem/index operations explicit.
var (
	// readSaved reads the saved file of an open document.
	readSaved = project.ReadSource
	// readChanged reads a file a file event names.
	readChanged = project.ReadSource
	// walkCreated lists what the build reads below a folder created.
	walkCreated = (*project.Scope).FilesUnder
	// recoverIndex runs the recovery of an abandoned index build.
	recoverIndex = func(run func()) { go run() }
	// configured runs once a configuration is installed, before its index
	// build begins: where file events may come.
	configured         = func() {}
	discoverIndexFiles = project.Discover
	buildIndexSymbols  = indexWorkspace
	// composerWorld reads the index world of a build.
	composerWorld = project.ComposerWorld
)

// Build overrides belong to a single server and are captured under its mutex.
// A deferred update from another server cannot observe a test's replacements.
type (
	flowBuilder func(context.Context, []string, [][]byte, syntax.Options, *index.Index, flow.Options, map[string]int) *project.FlowBuild
	// flowUpdater updates a build after the changed buffers changed, their
	// declarations as change tells (nil when they did not).
	flowUpdater func(context.Context, *project.FlowBuild, map[string][]byte, *index.Index, *index.Change) (*project.FlowBuild, bool)
)
