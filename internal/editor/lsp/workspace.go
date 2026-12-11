package lsp

import (
	"bytes"
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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
// re-analyses open documents.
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
			s.flowEpoch++ // the build in use read the index replaced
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

// fileChange is one workspace/didChangeWatchedFiles event.
type fileChange struct {
	URI  string `json:"uri"`
	Type int    `json:"type"` // 1 created, 2 changed, 3 deleted
	// closed marks the change a document's close queues: the index takes
	// its file from disk, or, when the document opened again since, its
	// buffer.
	closed bool
	// path, when set, names the file in place of URI: a file the index held
	// under a folder deleted (see applyChanges).
	path string
}

// What a file change names, for the index (see changedKind).
const (
	otherPath   = iota
	indexedFile // a PHP file, or another file a project path names
	folder      // a folder that exists
)

// changedKind tells what the change ch at path names: a file the index
// build reads (were it in scope), a folder, or anything else.
func changedKind(ix *index.Index, scope *project.Scope, ch fileChange, path string) int {
	if strings.HasSuffix(strings.ToLower(path), ".php") {
		return indexedFile
	}
	info, err := os.Stat(path)
	switch {
	case err == nil && info.IsDir():
		return folder
	case scope.Holds(path) && (err == nil || ch.Type == 3 && ix != nil && ix.Symbols(path) != nil):
		return indexedFile // listed, as a file
	}
	return otherPath
}

// filesUnder returns the files the index build reads under the folders
// created, walking each one not created with its parent, as far as the
// build would.
func filesUnder(scope *project.Scope, created map[string]bool) []string {
	var files []string
	for _, dir := range slices.Sorted(maps.Keys(created)) {
		if !createdAbove(created, dir) && scope.Reaches(dir) {
			files = append(files, walkCreated(scope, dir)...)
		}
	}
	return files
}

// createsProjectPath reports whether changes create a project path, or a
// folder holding one, in any case (a filesystem may ignore it).
func createsProjectPath(cfg *config.Config, changes []fileChange) bool {
	for _, ch := range changes {
		path := filepath.Clean(uriToPath(ch.URI))
		// Created, or a folder deleted and created merged into one change
		// (a file saved retries nothing).
		if (ch.Type == 1 || ch.Type == 2) && namesAPath(path) && slices.ContainsFunc(cfg.Paths, func(p string) bool {
			return project.AtOrBelow(filepath.Join(cfg.Root, p), path)
		}) && (ch.Type == 1 || isDir(path)) {
			// Every project path there now: the build may succeed.
			return !slices.ContainsFunc(cfg.Paths, func(p string) bool {
				_, err := os.Stat(filepath.Join(cfg.Root, p))
				return err != nil
			})
		}
	}
	return false
}

// createdAbove reports whether a folder holding path is among created.
func createdAbove(created map[string]bool, path string) bool {
	for dir := filepath.Dir(filepath.Clean(path)); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if created[dir] {
			return true
		}
	}
	return false
}

// file returns the path of the file the change names.
func (ch fileChange) file() string {
	if ch.path != "" {
		return ch.path
	}
	return uriToPath(ch.URI)
}

// watchedFilesChanged updates the project index for files changed on disk
// and re-analyses open documents (their semantic findings may depend on them).
// Changes arriving while the initial index is built are queued and replayed.
func (s *Server) watchedFilesChanged(changes []fileChange) {
	refresh, reflow, configured := s.applyChanges(changes)
	s.refreshAfter(refresh, reflow || configured, configured, nil)
}

// refreshAfter rebuilds the flow summaries (reflow) and analyzes the open
// documents again (refresh) after file changes applied. With early (a
// configuration enabling a flow rule owes them), the documents are
// analyzed before the build as well, as when the configuration begins an
// index build: a rule it disables shows at once, not seconds later.
func (s *Server) refreshAfter(refresh, reflow, early bool, fresh *freshAnalysis) {
	if early && refresh && reflow && s.flowBuilds() {
		s.reanalyzeBut(fresh)
	}
	if reflow {
		s.refreshFlow()
	}
	if refresh {
		s.reanalyzeBut(fresh)
	}
}

// applyChanges applies file changes to the index and the views' inputs,
// and reports whether the open documents need analyzing again and the flow
// summaries a build (see watchedFilesChanged), and whether a configuration
// enabling a flow rule owes them (see refreshAfter).
func (s *Server) applyChanges(changes []fileChange) (refresh, reflow, configured bool) {
	refresh, rebuild, began := s.applyInputs(changes)
	s.mu.Lock()
	starts := s.indexStarts
	s.mu.Unlock()
	changed, reflow := s.applyOrHold(changes, began, true)
	s.mu.Lock()
	retried := s.indexStarts != starts
	s.mu.Unlock()
	// A failed build tried again builds the summaries a flow rule enabled
	// needs once it ends (over the index kept if it fails again: see
	// abandonIndex), not first over the index it replaces.
	return refresh || changed, reflow, rebuild && !retried
}

// applyInputs applies file changes to the views' inputs: the format
// settings, the configuration, the project roots, the baseline and the
// index world. It reports whether the open documents need analyzing again,
// whether the flow summaries need a build first (see reconfigure), and
// whether an index build began, which reads the changes from disk.
func (s *Server) applyInputs(changes []fileChange) (refresh, reflow, began bool) {
	s.mu.Lock()
	reads := s.cfg != nil && s.cfg.ReadsEditorConfig()
	s.mu.Unlock()
	// With no .editorconfig read, no look runs (see formatEpoch).
	look := reads && slices.ContainsFunc(changes, changesALook) // stats: no lock held
	s.mu.Lock()
	if look {
		s.formatEpoch++
	}
	cfg, root := s.cfg, s.root
	open := make([]string, 0, len(s.docs))
	for _, d := range s.docs {
		open = append(open, filepath.Clean(d.path))
	}
	// Only a folder deleted reads them (see formatConfigChanged).
	var held []string
	if cfg != nil && cfg.ReadsEditorConfig() && slices.ContainsFunc(changes, func(ch fileChange) bool { return ch.Type == 3 }) {
		for dir, ec := range s.formatRead {
			if ec {
				held = append(held, dir)
			}
		}
	}
	s.mu.Unlock()
	// Formatting, and the rules formatting code, read the format settings:
	// .editorconfig files and the files of the other tools custos imports.
	formatChanged, unread, unheld := false, []string(nil), []string(nil)
	if cfg != nil {
		formatChanged, unread, unheld = formatConfigChanged(cfg, open, held, changes)
	}
	if !formatChanged && len(unread)+len(unheld) > 0 {
		formatChanged = s.markUnread(unread, unheld)
	}
	// None loaded: what failed (a custom rule file, custos.json above the
	// workspace) is unknown, so any change tries it again.
	inputs := cfg == nil && len(changes) > 0 || touches(ownInputs(cfg, root), changes)
	if !inputs && !formatChanged && touches(versionInputs(cfg, root), changes) {
		// Composer's metadata changes far more often than the versions
		// it sets: configured again only when they moved (or, below, for
		// the format settings anyway).
		inputs = s.versionsMoved(cfg, changes)
	}
	if formatChanged && !inputs {
		// The format settings alone: an index build running would start
		// again for nothing; they are taken once it ends (see afterIndex).
		s.mu.Lock()
		if s.indexing {
			s.reconfigureLater, s.formatLater, formatChanged = true, true, false
		}
		s.mu.Unlock()
	}
	started := false // an index build, by configure
	if inputs || formatChanged {
		s.mu.Lock()
		if s.engine == nil && touches(ownInputs(nil, root), changes) {
			// custos.json saved again: its error, the same or not, is
			// shown again (any other change retries it silently).
			s.shownFailure = ""
		}
		starts := s.indexStarts
		s.mu.Unlock()
		var err error
		if reflow, err = s.reconfigure(); err != nil {
			s.configurationFailed(err)
		}
		// Analyzed again once, with the rest of the batch applied.
		defer func() { refresh = true }()
		s.mu.Lock()
		cfg = s.cfg
		started = s.indexStarts != starts // ended already or not: it read these
		s.mu.Unlock()
	}
	if s.projectRootsMoved(changes) {
		// Whatever the rest of the batch does: during an index build, the
		// open documents are analyzed now and once it ends (a root moving
		// as an index builds is rare).
		defer func() { refresh = true }()
	}
	if bl := baselinePath(cfg); bl != "" && touches([]string{bl}, changes) {
		s.reloadBaseline()
	}
	// The index world follows Composer's metadata: build the index again,
	// which reads every other change from disk too (the world included, in
	// a build the configuration started).
	if started {
		return false, false, true // the build builds the summaries
	}
	if cfg != nil && s.needsIndex() && s.worldChanged(cfg.Root, changes) && s.beginIndexing() {
		go s.buildIndex()
		return false, false, true // the build builds the summaries
	}
	return false, reflow, false
}

// applyToIndex applies file changes to the index and the complexity view
// (queued while an index builds), and reports whether the open documents
// need analyzing again and the flow summaries a build.
func (s *Server) applyToIndex(changes []fileChange, retry bool) (refresh, reflow bool) {
	s.mu.Lock()
	if s.indexing {
		s.pending = append(s.pending, changes...)
		s.mu.Unlock()
		return false, false
	}
	ix, cfg, root, failed := s.index, s.cfg, s.root, s.indexFailed
	// An open document's buffer, not the disk, holds its declarations.
	opened := make(map[string]bool, len(s.docs))
	for _, d := range s.docs {
		opened[d.path] = true
	}
	s.mu.Unlock()
	// A build that failed (a project path missing) is tried again once a
	// project path comes; the changes are held for it as for any build
	// (see applyOrHold), and its failure replays them without retry.
	if retry && failed && createsProjectPath(cfg, changes) && s.beginIndexing() {
		s.mu.Lock()
		s.unread = slices.Concat(s.unread, s.pending, changes)
		s.pending = nil
		s.mu.Unlock()
		go s.buildIndex() // reads every other change from disk too
		return false, false
	}
	// Without an index (its build failed or has not started), PHP files on
	// disk still feed the complexity view.
	if ix == nil && !s.complexityEnabled() || len(changes) == 0 {
		return false, false
	}
	// Saving an open document changes nothing the views read: its buffer
	// overrides the disk. Other files the index build reads are indexed
	// again, and what it leaves out (an excluded folder, a vendor test)
	// stays out: a change to it only drops what the index holds of it. A
	// folder removed or created is one event: the files under it go or come
	// too. Any other watched file may change which files the views read, so
	// it is counted too; the rest (a log file deleted) is not.
	var touched []fileChange
	other := false
	scope := indexScope(cfg)
	bases := watchedBases(cfg, root)
	// The folders deleted: the files the index holds under them, all in one
	// pass. The folders created: one created with its parent is walked with
	// it.
	kinds := make([]int, len(changes))
	var gone []string
	created := map[string]bool{}
	for i, ch := range changes {
		path := uriToPath(ch.URI)
		kinds[i] = changedKind(ix, scope, ch, path)
		if ch.Type == 3 && kinds[i] != indexedFile {
			gone = append(gone, path)
		}
		// A folder there now, deleted first in the batch or not, holds what
		// the walk finds in it.
		if kinds[i] == folder && ch.Type != 2 {
			created[filepath.Clean(path)] = true
		}
	}
	var under map[string][]string
	if ix != nil && len(gone) > 0 {
		under = ix.PathsUnder(gone)
	}
	for i, ch := range changes {
		path := uriToPath(ch.URI)
		switch kind := kinds[i]; {
		case kind == indexedFile && !scope.Holds(path):
			if ch.closed || !opened[path] && ix != nil && ix.Symbols(path) != nil {
				touched = append(touched, fileChange{URI: ch.URI, Type: 3, closed: ch.closed})
			}
		case kind == indexedFile:
			if !opened[path] || ch.closed {
				touched = append(touched, ch)
			}
		case ch.Type == 3 && len(under[filepath.Clean(path)]) > 0:
			other = true
			for _, file := range under[filepath.Clean(path)] {
				touched = append(touched, fileChange{Type: 3, path: file})
			}
		case ch.Type == 1 && kind == folder:
			// Below: the files the build reads under the folders created.
		case ch.Type == 2 || ix == nil || watchedName(bases, path):
			other = true
		}
	}
	// A file reported on its own as well (by two watchers, or with its
	// folder) is read once; a deletion before it does not count.
	listed := map[string]bool{}
	touched = slices.DeleteFunc(touched, func(ch fileChange) bool {
		key := ch.file()
		if ch.Type == 3 {
			delete(listed, key)
			return false
		}
		seen := listed[key]
		listed[key] = true
		return seen
	})
	for _, file := range filesUnder(scope, created) {
		other = true
		if !listed[file] {
			touched = append(touched, fileChange{Type: 1, path: file})
		}
	}
	var installed [][2]*index.FileSymbols
	for _, ch := range touched {
		if ix == nil {
			continue
		}
		installed = append(installed, s.installChange(ix, cfg, ch, ch.file()))
	}
	// Once the batch is installed, the files resting on it are read with
	// their own changes applied; the batch builds the summaries again and
	// analyzes every document.
	if len(installed) > 0 {
		s.installing(func() { s.resettle(ix, cfg, installed...) })
	}
	if len(touched) > 0 {
		// The index changed in place, which no update is told: a build or
		// update that started before, which read none or part of it, is no
		// longer updated or published, until refreshFlow's build is.
		s.mu.Lock()
		s.flowEpoch++
		s.mu.Unlock()
	}
	if len(touched) == 0 && !other {
		return false, false
	}
	// Counted once the index holds the change: a view built against it is
	// then never recorded as older.
	s.mu.Lock()
	s.diskGeneration++
	if s.diskTouched == nil {
		s.diskTouched = map[string]uint64{}
	}
	for _, ch := range touched {
		s.diskTouched[ch.file()] = s.diskGeneration
	}
	s.mu.Unlock()
	return len(touched) > 0, len(touched) > 0 && ix != nil
}

// reconfigureStale configures again for a document opened below a folder
// formatStale holds, unless a configuration since dropped every record, or,
// forced, for a format change an index build put off (it recorded
// nothing). During a build it waits for it (see afterIndex). A failure is
// logged, and the records dropped: the next configuration built reads
// every .editorconfig again. It reports whether the open documents need
// the flow summaries built before they are analyzed again (see
// reconfigure): this worker pass analyzes them.
func (s *Server) reconfigureStale(force bool) (reflow bool) {
	s.mu.Lock()
	// Configured since a stale open asked for it: every record dropped.
	done := !force && len(s.formatStale) == 0
	later := !done && s.indexing
	s.reconfigureLater = s.reconfigureLater || later
	s.formatLater = s.formatLater || later && force // still forced after it
	s.mu.Unlock()
	if done || later {
		return false // later: after the build (see afterIndex)
	}
	reflow, err := s.reconfigure()
	if err != nil {
		s.logf("configuration: %v", err)
		s.mu.Lock()
		s.formatStale = nil
		s.mu.Unlock()
	}
	return reflow
}

// projectRootsMoved forgets the project roots found when changes may move
// one, and reports whether the project path of a document open now moved,
// or one was opened since (analyzed with the roots before maybe).
func (s *Server) projectRootsMoved(changes []fileChange) bool {
	below := rootChanges(changes)
	if len(below) == 0 {
		return false
	}
	s.mu.Lock()
	roots := s.roots
	paths := make([]string, 0, len(s.docs))
	for _, d := range s.docs {
		paths = append(paths, d.path)
	}
	s.mu.Unlock()
	if roots == nil {
		return false // never configured
	}
	before := make(map[string]string, len(paths))
	for _, path := range paths {
		before[path] = roots.Path(path)
	}
	// An open document whose folder is gone lay below a folder deleted,
	// however the event spelled it (a link to the workspace resolved).
	for _, path := range paths {
		if !rooted(path) {
			continue // not a file on disk (a diff view)
		}
		if _, err := os.Stat(filepath.Dir(path)); err != nil {
			below = append(below, filepath.Dir(path))
		}
	}
	roots.Forget(below...)
	s.mu.Lock()
	now := make([]string, 0, len(s.docs))
	for _, d := range s.docs {
		now = append(now, d.path)
	}
	s.mu.Unlock()
	for _, path := range now {
		if old, listed := before[path]; !listed || roots.Path(path) != old {
			return true
		}
	}
	return false
}

// rootChanges returns the paths below which changes may move project
// roots, looking at each change once (a root lies above its folder, and a
// marker in a folder moves the roots at or below it only): the folder of a
// custos.json or composer.json created, changed (a watcher may report one
// created in place so) or deleted, in any case (a filesystem may ignore
// it); a path deleted; a folder created, in any case. One spelled outside
// the workspace forgets every root (see ProjectRoots.Forget).
func rootChanges(changes []fileChange) (below []string) {
	for _, ch := range changes {
		path := uriToPath(ch.URI)
		if base := filepath.Base(path); strings.EqualFold(base, config.FileName) || strings.EqualFold(base, "composer.json") {
			below = append(below, filepath.Dir(path))
			continue
		}
		switch ch.Type {
		case 1:
			if strings.HasSuffix(strings.ToLower(path), ".php") {
				continue // a PHP file, not a folder (see changedKind)
			}
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				below = append(below, path)
			}
		case 3:
			below = append(below, path)
		}
	}
	return below
}

// changesALook reports whether ch may change what a look in a folder
// found (see formatEpoch): an .editorconfig changed, or a folder created
// (one replaced, with an .editorconfig maybe). A folder deleted alone
// cannot: gone before the look, the look holds it; after, nothing read it.
func changesALook(ch fileChange) bool {
	path := uriToPath(ch.URI)
	if editorConfigName(filepath.Base(path)) {
		return true
	}
	if ch.Type != 1 {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// markUnread records the folders of .editorconfig files changed where no
// file analyzed read them (see formatStale), and reports whether a document
// lies below one now: opened since the documents were listed, it saw no
// record (open checks under the same lock), and the change is read now.
// The folders gone, deleted above open documents and holding no
// .editorconfig they read, are recorded whatever lies below: a file closed
// since may have read one below them, which a folder created again in
// their place may hold.
func (s *Server) markUnread(unread, gone []string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Never read since the configuration was built (open reads the folders
	// above a document first): no setting rests on it.
	// Recorded as the documents spell them, every spelling (see
	// formatStaleAbove), found in any case through one index of the
	// folders read.
	var spellings map[uint64][]string
	readAs := func(dir string) []string {
		if len(s.formatRead) == 0 {
			return nil
		}
		if spellings == nil {
			spellings = make(map[uint64][]string, len(s.formatRead))
			for key := range s.formatRead {
				h := foldHashOf(key)
				spellings[h] = append(spellings[h], key)
			}
		}
		return spellings[foldHashOf(dir)] // to check: a hash may collide
	}
	var read []string
	for _, dir := range unread {
		for _, key := range readAs(dir) {
			if sameFolder(key, dir) {
				read = append(read, key)
			}
		}
	}
	for _, dir := range gone {
		for _, key := range readAs(dir) {
			if sameFolder(key, dir) {
				if s.formatStale == nil {
					s.formatStale = map[string]bool{}
				}
				s.formatStale[key] = true
			}
		}
	}
	for _, d := range s.docs {
		path := filepath.Clean(d.path)
		if slices.ContainsFunc(read, func(dir string) bool { return below(path, dir) }) {
			return true
		}
	}
	for _, dir := range read {
		if s.formatStale == nil {
			s.formatStale = map[string]bool{}
		}
		s.formatStale[dir] = true
	}
	return false
}

// foldHashOf is foldHash (a test seam: collisions).
var foldHashOf = foldHash

// foldedRune returns the first letter of path, not ASCII, as the smallest
// of its cases (a byte not UTF-8 apart from every letter), and its length.
func foldedRune(path string) (uint32, int) {
	r, n := utf8.DecodeRuneInString(path)
	if r == utf8.RuneError && n == 1 {
		return uint32(path[0]) | 1<<31, 1
	}
	least := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		least = min(least, f)
	}
	return uint32(least), n
}

// foldHash returns a hash of path with every letter as the smallest of
// its cases (Unicode simple folding; an ASCII letter's is its upper case):
// two clean paths naming one folder in any case (see sameFolder) hash
// alike. Bytes not UTF-8 hash apart from every letter. No allocation.
func foldHash(path string) uint64 {
	const prime = 1099511628211
	h := uint64(14695981039346656037) // FNV-1a
	for i := 0; i < len(path); {
		if c := path[i]; c < utf8.RuneSelf { // ASCII, inline
			if 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			}
			h = (h ^ uint64(c)) * prime
			i++
			continue
		}
		v, n := foldedRune(path[i:])
		h = (h ^ uint64(v)) * prime
		i += n
	}
	return h
}

// afterIndex configures again, once an index build ended, when a stale
// open asked for it meanwhile (see reconfigureStale).
func (s *Server) afterIndex() {
	s.mu.Lock()
	later, force := s.reconfigureLater, s.formatLater
	s.reconfigureLater, s.formatLater = false, false
	s.mu.Unlock()
	if later {
		s.queueReconfigure(force) // forced for a format change put off, else only while a stale open's records stand
	}
}

// below reports whether path lies below the folder dir (the filesystem or
// a drive root included), in any case (a filesystem may ignore it; see
// project.AtOrBelow).
func below(path, dir string) bool {
	return project.AtOrBelow(path, dir) && !project.AtOrBelow(dir, path)
}

// reaches reports whether the change ch, at the clean path, may change the
// input file: it names the input, in any case, or a folder holding it
// deleted or changed (a watcher may merge a folder deleted and created
// into one change, the input in it or not), or created with the input
// there now (moved into place). A missed reload leaves stale settings; a
// folder reported created or changed for nothing costs one reload more.
func reaches(ch fileChange, path, input string) bool {
	switch {
	case !project.AtOrBelow(input, path): // most changes: cheapest first
		return false
	case project.AtOrBelow(path, input): // the input itself
		return true
	case !namesAPath(path):
		return false
	}
	return ch.Type != 1 || exists(input)
}

// isDir reports whether a folder is at path.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// exists reports whether a file is at path.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// namesAPath reports whether the clean path an event gives names a file or
// a folder below a root: "." (a URI naming nothing) and a volume root,
// which holds every path, do not.
func namesAPath(path string) bool {
	return filepath.Dir(path) != path && path != filepath.VolumeName(path) // a bare drive (C:) too
}

// sameFolder reports whether a and b name one folder (or file), in any
// case.
func sameFolder(a, b string) bool {
	return project.AtOrBelow(a, b) && project.AtOrBelow(b, a)
}

// editorConfigName reports whether a file named base is an .editorconfig,
// in any case (created or deleted, every name is reported; changed, a
// client matching the watched name exactly reports only .editorconfig).
func editorConfigName(base string) bool {
	return strings.EqualFold(base, ".editorconfig")
}

// formatConfigChanged reports whether changes touch a file the format
// settings read: another formatter's configuration at the configuration
// root, or, when .editorconfig files are read, one where a file analyzed
// may read it, an open document (wherever it lies) or a file the analysis
// walk reaches, or a folder deleted above an open document when it, or a
// folder below it, held an .editorconfig when read (one above a document
// closed since counts too: a rare extra configuring). Else it returns the
// folders of the .editorconfig files changed, and the paths created or
// deleted (folders maybe), where nothing open reads them, then the folders
// deleted above open documents holding none (see markUnread).
func formatConfigChanged(cfg *config.Config, open, held []string, changes []fileChange) (bool, []string, []string) {
	var scope *project.Scope // built when a change may need it
	applies := func(dir string) bool {
		if scope == nil {
			scope = indexScope(cfg)
		}
		return scope.Formats(dir) || slices.ContainsFunc(open, func(doc string) bool {
			return below(doc, dir)
		})
	}
	editor := cfg.ReadsEditorConfig()
	created := map[string]bool{}
	var unread, gone []string
	for _, ch := range changes {
		path := filepath.Clean(uriToPath(ch.URI))
		switch base := filepath.Base(path); {
		case editorConfigName(base):
			if !editor {
				continue
			}
			if applies(filepath.Dir(path)) {
				return true, nil, nil
			}
			unread = append(unread, filepath.Dir(path))
		case otherFormatterName(base):
			if sameFolder(filepath.Dir(path), cfg.Root) {
				return true, nil, nil
			}
		case !editor:
		case ch.Type == 3 && slices.ContainsFunc(open, func(doc string) bool { return below(doc, path) }):
			// Gone with its folder, an .editorconfig above the document
			// held when it was opened changes its settings; with none, they
			// stay (and a document opened below later configures again).
			if slices.ContainsFunc(held, func(dir string) bool { return project.AtOrBelow(dir, path) }) {
				return true, nil, nil
			}
			gone = append(gone, path)
		case ch.Type == 1 && applies(path):
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				created[path] = true
			}
		case ch.Type == 1 || ch.Type == 3:
			// A folder created or deleted as one event (a deleted path
			// cannot tell), with nothing open below: settings resolved
			// there before may be stale. markUnread keeps the folders read.
			unread = append(unread, path)
		}
	}
	// A folder created as one event, with such a file in it; one created
	// with its parent is walked with it.
	for dir := range created {
		if !createdAbove(created, dir) && holdsFormatConfig(dir, applies) {
			return true, nil, nil
		}
	}
	return false, unread, gone
}

// otherFormatterName reports whether a file named base configures another
// formatter, whose settings custos imports from the configuration root.
func otherFormatterName(base string) bool {
	switch strings.ToLower(base) {
	case "pint.json", ".php-cs-fixer.php", ".php-cs-fixer.dist.php", "mago.toml", "mago.dist.toml":
		return true
	}
	return false
}

// holdsFormatConfig reports whether an .editorconfig lies below dir where
// applies holds, entering only the folders it holds for.
func holdsFormatConfig(dir string, applies func(string) bool) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err == nil && !d.IsDir() && editorConfigName(d.Name()):
			found = true
			return filepath.SkipAll
		case err == nil && d.IsDir() && path != dir && !applies(path):
			return filepath.SkipDir
		}
		return err // an unreadable folder ends the walk
	})
	return found
}

// touches reports whether changes may change one of paths (see reaches).
func touches(paths []string, changes []fileChange) bool {
	for _, ch := range changes {
		changed := filepath.Clean(uriToPath(ch.URI))
		if slices.ContainsFunc(paths, func(p string) bool { return reaches(ch, changed, p) }) {
			return true
		}
	}
	return false
}

// worldChanged reports whether changes touch what the index world reads:
// the vendor directory's installed.json, or the part of composer.json
// project.ComposerWorldKey summarizes (another field, such as the
// description, changes nothing).
func (s *Server) worldChanged(root string, changes []fileChange) bool {
	return s.worldMoved(root, changes, false)
}

// worldMoved is worldChanged; replayed, the changes were looked at as they
// arrived, and only a difference with the world the index holds counts
// (see replay): its composer.json key, its installed.json stamp.
func (s *Server) worldMoved(root string, changes []fileChange, replayed bool) bool {
	composer, installedJSON := project.WorldInputs(root)
	keyRead, stampRead := false, false // each compared once a call
	for _, ch := range changes {
		path := filepath.Clean(uriToPath(ch.URI))
		// A folder above it deleted, else the file the world read changed
		// (a folder changed or created for nothing, as some watchers
		// report, rebuilds nothing).
		if reaches(ch, path, installedJSON) {
			if !replayed && (ch.Type == 3 || sameFolder(path, installedJSON)) {
				return true // whatever the order in the batch
			}
			if !stampRead {
				stampRead = true
				if s.stampMoved(root) {
					return true
				}
			}
		}
		if !keyRead && reaches(ch, path, composer) {
			keyRead = true
			s.mu.Lock()
			key := s.worldKey
			if s.indexing || s.index == nil {
				// The build running reads it, or a later one; none published,
				// the last one begun read it.
				key = s.buildKey
			}
			s.mu.Unlock()
			if project.ComposerWorldKey(root) != key {
				return true
			}
		}
	}
	return false
}

// needsIndex reports whether the engine reads a project index: without,
// no world is built, nor its inputs compared (or hashed).
func (s *Server) needsIndex() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine != nil && s.engine.NeedsIndex()
}

// stampMoved reports whether installed.json under root differs from the
// one the index world read, or, while an index builds, from the one there
// as it began: it reads that one or a later one.
func (s *Server) stampMoved(root string) bool {
	stamp := project.InstalledStamp(root)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.indexing || s.index == nil { // as for the world key (see worldMoved)
		return stamp != s.buildStamp
	}
	return stamp != s.worldStamp
}

// indexDoc refreshes the index entry of an open document from its buffer,
// recording the declarations it replaces: dependency answers looked up
// until the pause rest on them, which the flow update after it does not
// tell (see typedChanges).
func (s *Server) indexDoc(uri string) {
	s.mu.Lock()
	ix, cfg := s.index, s.cfg
	path := ""
	if d, ok := s.docs[uri]; ok {
		path = d.path
	}
	s.mu.Unlock()
	if ix != nil {
		if _, _, _, resettled := s.installBuffer(ix, cfg, path); resettled {
			// Files settled again, which no update is told: the build in use
			// is no longer updated, and the pause after the edit builds the
			// summaries again (once, not at each analysis).
			s.mu.Lock()
			s.flowEpoch++
			s.mu.Unlock()
		}
	}
}

// indexPlain installs uri's buffer in the index, if built, with none of
// the bookkeeping flow summaries need (see installBuffer), and reports
// whether its declarations changed.
func (s *Server) indexPlain(uri string) (bool, uint64) {
	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.plainInstalls++
	seq := s.plainInstalls
	s.mu.Lock()
	ix, cfg := s.index, s.cfg
	d, ok := s.docs[uri]
	var path string
	var text []byte
	if ok {
		// The buffer the path is indexed from (an edit replaces it, under
		// s.mu): see preferred, under this URI or another.
		path = d.path
		text, _ = s.openBuffer(path)
	}
	s.mu.Unlock()
	if ix == nil || !ok {
		return false, seq
	}
	before := ix.Symbols(path)
	was := before
	if was == nil {
		was = &index.FileSymbols{Path: path} // a file the index did not hold
	}
	fs := addSource(ix, cfg, path, text)
	// No summaries: analyzing every document again is enough.
	resettled := s.resettle(ix, cfg, [2]*index.FileSymbols{before, fs})
	return resettled || index.Fingerprint(fs) != index.Fingerprint(was), seq
}

// installChange applies one file change to the index. Under installMu,
// which buffer installs take, a document open on the path when it applies
// has its buffer indexed as it is then, as for any open document (a reopen
// or an edit installed meanwhile is never overwritten); with none open, the
// saved file, read first with no lock held, is indexed, or removed when
// deleted or unreadable.
func (s *Server) installChange(ix *index.Index, cfg *config.Config, ch fileChange, path string) [2]*index.FileSymbols {
	var src []byte
	var err error
	if ch.Type != 3 {
		src, err = readChanged(path)
	}
	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.mu.Lock()
	buffer, open := s.openBuffer(path)
	s.mu.Unlock()
	before := ix.Symbols(path)
	var after *index.FileSymbols
	switch {
	case open:
		after = addSource(ix, cfg, path, buffer)
	case ch.Type == 3 || err != nil:
		ix.Remove(path)
	default:
		after = addKept(ix, cfg, path, src) // the index outlives src
	}
	return [2]*index.FileSymbols{before, after}
}

// openBuffer returns the buffer of a document open on path, the one
// preferred (edited last, or opened first, while that view stays open, else
// the smallest URI's), so that every install takes the same one whatever
// the map order; s.mu held.
func (s *Server) openBuffer(path string) (text []byte, open bool) {
	best := ""
	for u, d := range s.docs {
		if d.path == path && (!open || preferred(d, s.docs[best])) {
			best, text, open = u, d.text, true
		}
	}
	return text, open
}

// installBuffer indexes the declarations of the buffer of the open
// document uri as it is now in place of those the index holds, and returns
// them with the text read, recording those it replaces (see typedChanges):
// a flow update or build may have read them. ok is false, and nothing is
// installed, when the document is closed: the index holds its file.
func (s *Server) installBuffer(ix *index.Index, cfg *config.Config, path string) (fs *index.FileSymbols, text []byte, ok, resettled bool) {
	// Two installs at once would both record the same declarations
	// replaced, and lose those the first installed; a close (see close)
	// waits for the install in progress.
	s.installMu.Lock()
	defer s.installMu.Unlock()
	return s.installLocked(ix, cfg, path)
}

// installLocked is installBuffer, installMu held; resettled reports
// whether files resting on the buffer's declarations were settled again
// (see resettle): summaries built on them are built again unless the
// caller builds them all anyway.
func (s *Server) installLocked(ix *index.Index, cfg *config.Config, path string) (fs *index.FileSymbols, text []byte, ok, resettled bool) {
	s.mu.Lock()
	// The buffer the path is indexed from (see preferred), under
	// whichever URI.
	text, ok = s.openBuffer(path)
	s.mu.Unlock()
	if !ok {
		return nil, nil, false, false
	}
	before := ix.Symbols(path)
	was := before
	if was == nil {
		was = &index.FileSymbols{Path: path} // a file the index did not hold
	}
	fs = addSource(ix, cfg, path, text)
	resettled = s.resettle(ix, cfg, [2]*index.FileSymbols{before, fs})
	s.mu.Lock()
	defer s.mu.Unlock()
	running := s.reflowing || s.flowRefreshing != 0
	since, ok := s.flowSince[path]
	seen := running || !ok || since.running || since.runs != s.flowRuns
	print := index.Fingerprint(was)
	s.flowStates++
	switch states := s.flowTypedStates[path]; {
	case len(states) > 0 && states[len(states)-1].print == print:
		// The same declarations as the state before: one state.
		last := &states[len(states)-1]
		last.seen, last.seq = last.seen || seen, s.flowStates
	default:
		if s.flowTypedStates == nil {
			s.flowTypedStates = map[string][]typedState{}
		}
		s.flowTypedStates[path] = append(states, typedState{was, seen, s.flowStates, print})
	}
	if s.flowSince == nil {
		s.flowSince = map[string]typedSince{}
	}
	s.flowSince[path] = typedSince{s.flowRuns, running}
	return fs, text, true, resettled
}

// typedChanges makes the dependency answers of the build in use forget, at
// a pause, what the declarations of path replaced since the last pause
// answered, now that it holds fs: answers looked up in between rest on
// them. A build of its own provider in progress meanwhile is not published
// (see flowTyped). It returns the change from those a flow update or build
// read to fs, nil for none: the summaries it made rest on them.
func (s *Server) typedChanges(ix *index.Index, path string, fs *index.FileSymbols) *index.Change {
	return s.typedChange(ix, fs, s.takeTyped(path, fs))
}

// typedTake is the declarations typed into a buffer since the last pause,
// taken at a pause (see takeTyped), with the provider of the build in use.
type typedTake struct {
	states []typedState
	final  [32]byte
	vendor *flow.Vendor
	needed bool
}

// takeTyped takes the declarations typed into path since the last pause,
// the buffer now declaring fs. A build of its own provider in progress is
// not published from now on: the states it may have read are taken.
func (s *Server) takeTyped(path string, fs *index.FileSymbols) typedTake {
	t := typedTake{final: index.Fingerprint(fs)}
	s.mu.Lock()
	defer s.mu.Unlock()
	t.states = s.flowTypedStates[path]
	delete(s.flowTypedStates, path)
	t.vendor = s.flow.Options().Vendor
	t.needed = s.engine != nil && s.engine.NeedsFlow()
	if t.needed && slices.ContainsFunc(t.states, func(st typedState) bool { return st.print != t.final }) {
		s.flowTyped++
	}
	return t
}

// typedChange is typedChanges for the states t took.
func (s *Server) typedChange(ix *index.Index, fs *index.FileSymbols, t typedTake) *index.Change {
	if !t.needed {
		return nil // no summary or answer rests on them
	}
	states, final, vendor := t.states, t.final, t.vendor
	// One state per distinct declarations differing from fs.
	var differing, read []*index.FileSymbols
	distinct, readPrints := map[[32]byte]bool{final: true}, map[[32]byte]bool{final: true}
	for _, st := range states {
		print := st.print
		if !distinct[print] {
			distinct[print] = true
			differing = append(differing, st.fs)
		}
		if st.seen && !readPrints[print] {
			readPrints[print] = true
			read = append(read, st.fs)
		}
	}
	if len(differing) == 0 {
		return nil
	}
	change := ix.Changes(differing, fs)
	if vendor != nil {
		vendor.Drop(change)
	}
	switch len(read) {
	case 0:
		return nil
	case len(differing):
		return change // every state differing was read
	}
	return ix.Changes(read, fs)
}

// extractSource returns the declarations of path read from src.
func extractSource(cfg *config.Config, path string, src []byte) *index.FileSymbols {
	return project.ExtractSymbols(path, src, cfg.Parse(), cfg.Infer())
}

// extractKept is extractSource for a text the index outlives (a file read
// from disk, a buffer of another document): the names it holds are copied
// out of src, which they would pin otherwise.
func extractKept(cfg *config.Config, path string, src []byte) *index.FileSymbols {
	opt := cfg.Parse()
	opt.CopyText = true
	return project.ExtractSymbols(path, src, opt, cfg.Infer())
}

// addKept is addSource for a text the index outlives (see extractKept).
func addKept(ix *index.Index, cfg *config.Config, path string, src []byte) *index.FileSymbols {
	fs := extractKept(cfg, path, src)
	ix.DropStaleInferredReplacing(fs)
	ix.Add(fs)
	return fs
}

// addSource indexes the declarations of path read from src in place of
// those indexed for it, and returns them.
func addSource(ix *index.Index, cfg *config.Config, path string, src []byte) *index.FileSymbols {
	fs := extractSource(cfg, path, src)
	ix.DropStaleInferredReplacing(fs)
	ix.Add(fs)
	return fs
}

// reindexDoc refreshes the index entry of an open document from its buffer
// and the flow summaries; it reports whether other documents may need
// analyzing again (false when only the document's own findings can have
// changed).
func (s *Server) reindexDoc(uri string) (changed bool) {
	s.mu.Lock()
	d, ok := s.docs[uri]
	ix, cfg, build := s.index, s.cfg, s.flowBuild
	updater := s.flowUpdater
	ctx := s.flowCtx
	if ctx == nil {
		ctx = s.lifetime()
	}
	var text []byte
	var path string
	var prev *index.FileSymbols
	if ok {
		// The buffer the path is indexed from, which the install below
		// takes (see installLocked).
		path, prev = d.path, s.flowSymbols[d.path]
		text, _ = s.openBuffer(path)
	}
	epoch := s.flowEpoch
	// No build (a reconfigure dropped it), or one of an index changed
	// since: built in full below.
	if build == nil || s.flowBuildEpoch != epoch {
		build = nil
		if s.flowRefreshing == epoch && ok {
			// The full build in progress is of this epoch: restarting it
			// at each pause would publish none. The document is updated
			// once it ends.
			if s.flowAfter == nil {
				s.flowAfter = map[string]bool{}
			}
			s.flowAfter[uri] = true
			s.mu.Unlock()
			return false
		}
	}
	s.mu.Unlock()
	if !ok || ix == nil {
		return false
	}
	// The build read the file as saved, which is what the buffer of a
	// document just opened usually holds.
	var saved []byte
	reread := false
	if build != nil && prev == nil && build.FromDisk(path) {
		if disk, err := readSaved(path); err == nil {
			saved = disk
			if !bytes.Equal(disk, text) {
				// Settled as addSource settles the buffer's.
				prev, reread = extractSource(cfg, path, disk), true
				ix.Settle(prev)
			}
		}
	}
	// The buffer as it is now: an edit since this pause began is
	// indexed, not taken back.
	// The install and what it records are one step a close waits for.
	var fs *index.FileSymbols
	var resettled bool
	var take typedTake
	s.installing(func() {
		fs, text, ok, resettled = s.installLocked(ix, cfg, path)
		if !ok {
			return
		}
		take = s.takeTyped(path, fs)
		s.mu.Lock()
		// The update after this pause reads them: a later state replacing
		// them was not read but by a run after it.
		s.flowSince[path] = typedSince{runs: s.flowRuns}
		s.mu.Unlock()
	})
	if !ok {
		return false // closed meanwhile: its file is what the index holds
	}
	if resettled {
		// Files settled again, which the change does not tell: a build or
		// update in progress is not published, and the summaries are built
		// again below, not updated.
		s.mu.Lock()
		s.flowEpoch++
		s.mu.Unlock()
	}
	// The change of the states taken is computed with no install waiting.
	typed := s.typedChange(ix, fs, take)
	pending := len(take.vendor.Pending()) > 0
	// Declarations whose inferred returns rest on a function the project
	// declares are settled now, maybe not as the build read them: the
	// summaries are built again (see below).
	if !resettled && saved != nil && prev == nil && !ix.InferredOnDeclared(fs) {
		if typed != nil || pending {
			// The buffer is what the build read, but summaries were made
			// meanwhile against declarations typed, or rest on dependency
			// answers forgotten: it is updated.
			prev = fs
		} else {
			s.mu.Lock()
			if s.flowBuild == build {
				symbols := maps.Clone(s.flowSymbols)
				symbols[path] = fs
				s.flowSymbols = symbols
			}
			s.mu.Unlock()
			return false
		}
	}
	// Saved declarations read again whose inferred returns rest on a
	// function the project declares (the buffer's own count: the build may
	// have read the saved file's returns while the buffer declared it) may
	// not be as the build read them: the summaries are built again.
	if !resettled && build != nil && prev != nil && !(reread && (ix.InferredOnDeclared(prev) || ix.InferredOnDeclared(fs))) {
		// Summarize again only what the buffer's summaries reach and, when
		// its declarations changed, the files whose summaries asked the
		// index what the change answers differently.
		var change *index.Change
		if !index.SameDeclarations(prev, fs) {
			change = ix.Change(prev, fs)
		}
		// What declarations typed since the last pause reach too: summaries
		// made meanwhile, against them, are summarized again.
		if typed != nil {
			if change == nil {
				change = typed
			} else {
				change = change.Union(typed)
			}
		}
		if updater == nil {
			updater = func(ctx context.Context, b *project.FlowBuild, changed map[string][]byte, ix *index.Index, change *index.Change) (*project.FlowBuild, bool) {
				if change == nil {
					return b.Update(ctx, changed, ix)
				}
				return b.UpdateDeclarations(ctx, changed, ix, change)
			}
		}
		s.mu.Lock()
		if s.flowEdited == nil {
			s.flowEdited = map[string]*index.FileSymbols{}
		}
		s.flowEdited[path] = fs
		s.flowRuns++
		s.mu.Unlock()
		next, ok := updater(ctx, build, map[string][]byte{path: text}, ix, change)
		s.mu.Lock()
		if ctx.Err() != nil {
			// A full build started since: it reads this buffer too, and is
			// published rather than this update. Until it is, the next
			// update of the build in use does what this one owed (see
			// project.FlowBuild.Published); should it not be, the document
			// is updated once it ends, or now when it ended already (a
			// later context replaced this one: not when the server stops).
			ended := s.flowRefreshing == 0 && s.flowCtx != ctx && s.lifetime().Err() == nil
			if !ended {
				if s.flowAfter == nil {
					s.flowAfter = map[string]bool{}
				}
				s.flowAfter[uri] = true
			}
			s.mu.Unlock()
			if ended {
				s.reflowLater(uri)
			}
			return false
		}
		if ok {
			if s.flowBuild == build && s.flowEpoch == epoch {
				// Declarations other files see change what the index
				// answers the other documents' analyses, whatever the
				// summaries.
				// The update did, with its own edit, those earlier updates
				// left undone (see project.FlowBuild.Published).
				settled, declarations := next.Settles()
				changed := declarations || change != nil && len(change.Keys()) > 0 || !next.Snapshot.Equal(build.Snapshot)
				symbols := maps.Clone(s.flowSymbols)
				for _, p := range settled {
					// The declarations of the edit the update did, not
					// those of a buffer typed since.
					if edited, ok := s.flowEdited[p]; ok {
						symbols[p] = edited
						delete(s.flowEdited, p)
					}
				}
				symbols[path] = fs
				delete(s.flowEdited, path) // done, even for a file the build lacks
				s.flowBuild, s.flowSymbols, s.flow = next, symbols, next.Snapshot
				next.Published()
				if changed {
					s.engine = s.engine.WithFlow(next.Snapshot)
				}
				s.mu.Unlock()
				return changed
			}
		}
		s.mu.Unlock()
	}
	s.refreshFlow()
	return true
}

// flowBuilds reports whether refreshFlow builds the summaries: a rule
// reads them, and the index they are built over is there (not one kept
// by a build that failed, maybe for files it could not discover, which
// the summary build could not either). A build it replaced, running over
// such an index, analyzes the documents as it ends.
func (s *Server) flowBuilds() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine != nil && s.engine.NeedsFlow() && s.index != nil && !s.indexFailed
}

// refreshFlow rebuilds only project-local summaries and overlays open buffers.
// Publish the immutable snapshot through an engine copy under the server lock.
func (s *Server) refreshFlow() {
	s.mu.Lock()
	e, ix, cfg := s.engine, s.index, s.cfg
	previous, epoch, typed := s.flowBuild, s.flowEpoch, s.flowTyped
	builder := s.flowBuilder
	if e == nil || !e.NeedsFlow() || ix == nil {
		s.mu.Unlock()
		return
	}
	// This build reads every buffer as it is now: the build or update in
	// progress, which read older ones, is superseded.
	if s.flowCancel != nil {
		s.flowCancel()
	}
	ctx, cancel := context.WithCancel(s.lifetime())
	s.flowCtx, s.flowCancel = ctx, cancel
	s.flowRefreshing, s.flowOwed, s.indexFlowPending = epoch, false, 0
	s.flowRefreshRead = flowInputs{cfg, ix, previous, typed}
	s.flowRuns++
	defer s.refreshEnded(ctx)
	type buffer struct {
		path string
		src  []byte
	}
	buffers := []buffer{}
	for path, uri := range s.bufferURIs() {
		buffers = append(buffers, buffer{path, s.docs[uri].text})
	}
	s.mu.Unlock()
	sort.Slice(buffers, func(i, j int) bool { return buffers[i].path < buffers[j].path })
	built := make(map[string]*index.FileSymbols, len(buffers))
	open := buffers[:0]
	for _, b := range buffers {
		// A path no longer open is left out: the index holds its file. A
		// path still open under another URI takes that buffer. This build
		// reads the files settled again too.
		if fs, text, ok, _ := s.installBuffer(ix, cfg, b.path); ok {
			built[b.path], b.src = fs, text
			open = append(open, b)
		}
	}
	buffers = open
	// An install may have settled again a buffer installed before it: the
	// build records what the index holds for it, read from the text it
	// builds (not when an edit since was read instead).
	s.installing(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, b := range buffers {
			if text, open := s.openBuffer(b.path); open && bytes.Equal(text, b.src) {
				built[b.path] = ix.Symbols(b.path)
			}
		}
	})
	paths := []string{}
	for _, p := range cfg.Paths {
		paths = append(paths, filepath.Join(cfg.Root, p))
	}
	// The states typed before are read by this build.
	s.mu.Lock()
	states := s.flowStates
	s.mu.Unlock()
	files, err := project.Discover(paths, cfg.Exclude)
	if err != nil {
		// No build can tell the files: the summaries stay as they are. The
		// build in use is updated while it is of the current epoch.
		return
	}
	opt := cfg.Parse()
	contents := make(map[string][]byte, len(buffers))
	present := make(map[string]bool, len(files))
	for _, path := range files {
		present[path] = true
	}
	for _, b := range buffers {
		contents[b.path] = b.src
		if !present[b.path] {
			files = append(files, b.path)
			present[b.path] = true
		}
	}
	sort.Strings(files)
	sources := make([][]byte, len(files))
	for i, path := range files {
		sources[i] = contents[path]
	}
	// With flow.order, read and save the order as the command line does.
	var cache *project.SymbolCache
	var order map[string]int
	if cfg.FlowOrder {
		if dir := project.CacheDir(); dir != "" {
			cache = project.FlowOrderCache(dir, cfg.Root, opt, cfg.Infer())
		}
		order = cache.FlowOrder(files, cfg.Flow)
	}
	// Compose every unsaved dependency in the same bounded fixed point.
	if builder == nil {
		builder = project.BuildFlowRecorded
	}
	// Dependency contracts are summarized on demand against this index.
	build := builder(ctx, files, sources, opt, ix, project.WithVendorFlow(cfg.Root, ix, opt, cfg.Flow), order)
	s.mu.Lock()
	// Layer onto the current engine: a cost publication meanwhile shares the
	// index and config this build summarized against. A build started since
	// supersedes it (its context is then done, and what it summarized maybe
	// incomplete), as does any flow publication since it started (an
	// incremental update of newer text).
	// A configuration since that left the summaries' inputs as they were
	// records itself as the one read (see reconfigure).
	published := ctx.Err() == nil && s.flowEpoch == epoch && s.flowTyped == typed && s.engine != nil && s.index == ix && s.cfg == s.flowRefreshRead.cfg && s.flowBuild == previous
	if published {
		s.flow, s.flowBuild, s.flowSymbols, s.flowBuildEpoch = build.Snapshot, build, built, epoch
		s.flowEdited = nil // the build read every buffer
		for path, typed := range s.flowTypedStates {
			s.flowTypedStates[path] = slices.DeleteFunc(typed, func(st typedState) bool { return st.seq <= states })
		}
		s.engine = s.engine.WithFlow(build.Snapshot)
	}
	s.mu.Unlock()
	if ctx.Err() == nil && cfg.FlowOrder {
		_ = cache.SaveFlowOrder(build.Order(), cfg.Flow)
	}
}

// flowInputs is what a full summary build reads (see refreshFlow).
type flowInputs struct {
	cfg   *config.Config
	ix    *index.Index
	build *project.FlowBuild
	typed uint64
}

// refreshEnded queues, once the full build of ctx ends, the documents
// edited meanwhile (see flowAfter), unless a later build replaced it.
func (s *Server) refreshEnded(ctx context.Context) {
	s.mu.Lock()
	if s.flowCtx != ctx {
		s.mu.Unlock()
		return
	}
	s.flowRefreshing, s.flowRefreshRead = 0, flowInputs{} // what it read, released
	after := slices.Sorted(maps.Keys(s.flowAfter))
	s.flowAfter = nil
	s.mu.Unlock()
	for _, uri := range after {
		s.reflowLater(uri)
	}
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
