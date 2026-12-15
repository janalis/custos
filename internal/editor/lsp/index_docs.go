package lsp

import (
	"bytes"
	"context"
	"maps"
	"slices"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/flow"
	"github.com/janalis/custos/internal/semantic/index"
)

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
