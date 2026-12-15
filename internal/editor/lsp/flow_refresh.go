package lsp

import (
	"bytes"
	"context"
	"maps"
	"path/filepath"
	"slices"
	"sort"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/index"
)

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
