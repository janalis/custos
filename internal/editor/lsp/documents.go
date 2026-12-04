package lsp

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"

	"github.com/janalis/custos/internal/semantic/index"

	"github.com/janalis/custos/internal/php/syntax"
)

func (s *Server) open(p didOpenParams) {
	if !isPHP(p.TextDocument) {
		return
	}
	d := &document{uri: p.TextDocument.URI, path: uriToPath(p.TextDocument.URI), version: p.TextDocument.Version, text: []byte(p.TextDocument.Text), analyzed: -1}
	d.lines = syntax.NewLineIndex(d.text)
	// Its folders are looked in before it is added, which analyzes it.
	looked, lookedEpoch := s.lookAbove(d.path)
	s.mu.Lock()
	// A path open already keeps the buffer indexed (edited maybe, unsaved):
	// an edit of this one switches.
	switch old, again := s.docs[d.uri]; {
	case again:
		// Opened again with no close (outside the protocol): the view keeps
		// its rank and edits, and another text is an edit of it. A debounce
		// pending is canceled; one firing analyzes the new buffer.
		d.touched, d.opened, d.revision = old.touched, old.opened, old.revision
		if !bytes.Equal(old.text, d.text) {
			d.revision++
			s.touch(d)
		}
		if old.timer != nil {
			old.timer.Stop()
		}
	default:
		// A view opened on a path no other view holds is touched first.
		if _, open := s.openBuffer(d.path); !open {
			s.touch(d)
		}
		s.opens++
		d.opened = s.opens
	}
	s.docs[d.uri] = d
	stale := s.formatStaleAbove(d.path)
	if stale && s.indexing {
		// Taken once the build ends (configuring would start it again):
		// analyzed meanwhile as it is.
		s.reconfigureLater, stale = true, false
	}
	if s.formatEpoch != lookedEpoch {
		looked = nil // configured since: held until looked in
	}
	fresh, epoch := s.readAbove(d.path, looked), s.formatEpoch
	s.mu.Unlock()
	s.lookHeld(fresh, epoch)
	// An .editorconfig above it changed while no file analyzed read it: the
	// settings resolved for the path before are stale. The worker configures
	// again (in order with the configuration's own changes), then analyzes
	// every document with the new engine: the buffer is only indexed here.
	if stale {
		s.indexOpened(d.uri) // first: the worker analyzes the others reading it
		s.queueReconfigure(false)
		return
	}
	s.analyzeChanged(d.uri)
}

// indexOpened indexes the buffer of uri as analyzeChanged does, leaving
// its analysis to a refresh queued.
func (s *Server) indexOpened(uri string) {
	if !s.flowEnabled() {
		s.indexPlain(uri)
		return
	}
	s.indexDoc(uri)
	s.reflowLater(uri)
}

// readAbove adds the folders above path to formatRead, as looked records
// them (see lookIn), and returns the others, held until looked in (see
// lookHeld), none with .editorconfig files not read (or for a path not
// absolute, an untitled buffer: no folder above it); s.mu is held.
func (s *Server) readAbove(path string, looked map[string]bool) []string {
	if !rooted(path) {
		return nil
	}
	if s.formatRead == nil {
		s.formatRead = map[string]bool{}
	}
	look := s.cfg != nil && s.cfg.ReadsEditorConfig()
	var fresh []string
	for dir := filepath.Dir(path); ; {
		if _, read := s.formatRead[dir]; read {
			return fresh
		}
		held, ok := looked[dir]
		switch {
		case ok:
			s.formatRead[dir] = held
		case look:
			s.formatRead[dir] = true
			fresh = append(fresh, dir)
		default:
			s.formatRead[dir] = false
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return fresh
		}
		dir = parent
	}
}

// lookAbove looks in the folders above path formatRead does not hold yet,
// with no lock held, before the document is added (nothing else analyzed
// reads them): what readAbove records for them, valid while formatEpoch
// is the one returned.
func (s *Server) lookAbove(path string) (map[string]bool, uint64) {
	s.mu.Lock()
	epoch := s.formatEpoch
	var dirs []string
	if s.cfg != nil && s.cfg.ReadsEditorConfig() {
		dirs = foldersAbove([]string{path}, func(dir string) bool { _, read := s.formatRead[dir]; return read })
	}
	s.mu.Unlock()
	return lookFolders(dirs), epoch
}

// rooted reports whether path names a file from a root: absolute, or a
// UNC path without its host (see uriToPath); not an untitled buffer's.
func rooted(path string) bool {
	return filepath.IsAbs(path) || strings.HasPrefix(path, string(filepath.Separator))
}

// foldersAbove returns the folders above the rooted paths, once each,
// up to one known (excluded).
func foldersAbove(paths []string, known func(string) bool) []string {
	seen := map[string]bool{}
	var out []string
	for _, path := range paths {
		if !rooted(path) {
			continue
		}
		for dir := filepath.Dir(path); !seen[dir] && !known(dir); {
			seen[dir] = true
			out = append(out, dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return out
}

// lookFolders is lookIn (a test seam).
var lookFolders = lookIn

// lookIn reports, for each of dirs, whether it holds an .editorconfig the
// settings may read: anything there, a link even dangling (its target may
// come before the settings read it; an extra configuring costs less than
// stale settings), or one unreadable (the settings fail below it). A folder
// gone already holds one (the settings may have read it before): its
// delete configures again. formatRead relies on the events of .editorconfig
// files to learn of one created later (an open below configures again); a
// link's target changing is not followed.
func lookIn(dirs []string) map[string]bool {
	out := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		held := true
		if _, err := os.Lstat(filepath.Join(dir, ".editorconfig")); errors.Is(err, fs.ErrNotExist) {
			info, err := os.Stat(dir)
			held = err != nil || !info.IsDir()
		}
		out[dir] = held
	}
	return out
}

// lookHeld looks in dirs, held by formatRead under formatEpoch epoch until
// looked in, and records those holding none. A look the epoch moved past
// is done again (a few times: then they stay held, a delete of one
// configuring again needlessly at worst).
func (s *Server) lookHeld(dirs []string, epoch uint64) {
	for range lookTries {
		if len(dirs) == 0 {
			return
		}
		looked := lookFolders(dirs)
		s.mu.Lock()
		if s.formatEpoch == epoch {
			for dir, held := range looked {
				if _, read := s.formatRead[dir]; read && !held {
					s.formatRead[dir] = false
				}
			}
			s.mu.Unlock()
			return
		}
		// Still held (read again since maybe, by a configuration): looked
		// in again.
		epoch = s.formatEpoch
		dirs = slices.DeleteFunc(dirs, func(dir string) bool { return !s.formatRead[dir] })
		s.mu.Unlock()
	}
}

// lookTries bounds the looks lookHeld does again.
const lookTries = 3

// formatStaleAbove reports whether a folder above path is in formatStale;
// s.mu is held.
func (s *Server) formatStaleAbove(path string) bool {
	for dir := filepath.Dir(path); len(s.formatStale) > 0; {
		if s.formatStale[dir] {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
	return false
}

func isPHP(td textDocumentItem) bool {
	return td.LanguageID == "php" || strings.HasSuffix(strings.ToLower(td.URI), ".php") || td.LanguageID == ""
}

func (s *Server) change(p didChangeParams) {
	s.mu.Lock()
	d, ok := s.docs[p.TextDocument.URI]
	if !ok {
		s.mu.Unlock()
		return
	}
	for _, ch := range p.ContentChanges {
		if ch.Range == nil {
			d.text = []byte(ch.Text)
		} else {
			start := d.lines.OffsetUTF16(ch.Range.Start.Line, ch.Range.Start.Character)
			end := d.lines.OffsetUTF16(ch.Range.End.Line, ch.Range.End.Character)
			if end < start {
				start, end = end, start
			}
			buf := make([]byte, 0, len(d.text)-int(end-start)+len(ch.Text))
			buf = append(buf, d.text[:start]...)
			buf = append(buf, ch.Text...)
			buf = append(buf, d.text[end:]...)
			d.text = buf
		}
		d.lines = syntax.NewLineIndex(d.text)
	}
	d.revision++
	d.analyzed = -1
	d.version = p.TextDocument.Version
	s.touch(d)
	if d.timer != nil {
		d.timer.Stop()
	}
	uri := d.uri
	d.timer = s.afterFunc(Debounce, func() { s.analyzeChanged(uri) })
	s.mu.Unlock()
}

func (s *Server) close(uri string) {
	var typed []typedState
	d := func() *document {
		// An install of the buffer in progress ends first (see
		// installBuffer): none follows.
		s.installMu.Lock()
		defer s.installMu.Unlock()
		s.mu.Lock()
		defer s.mu.Unlock()
		d, ok := s.docs[uri]
		delete(s.docs, uri)
		if ok {
			if d.timer != nil {
				d.timer.Stop()
			}
			// What the path's buffer was read as stays while another URI
			// holds it open.
			if _, open := s.openBuffer(d.path); !open {
				typed = s.flowTypedStates[d.path]
				delete(s.flowTypedStates, d.path)
				delete(s.flowSince, d.path)
				delete(s.flowEdited, d.path)
			}
		}
		_ = s.c.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{URI: uri, Diagnostics: []protocolDiagnostic{}})
		return d
	}()
	// The index held the buffer, which nothing tells an update was closed
	// when the file is not named .php: disk events do not read it. Its saved
	// file is read with no lock held. A PHP file is indexed again as a disk
	// change, ordered with the others: its saved file, or its buffer when
	// the document opened again before that change applies.
	if d != nil && !strings.HasSuffix(strings.ToLower(d.path), ".php") {
		if s.flowEnabled() {
			s.closeUnwatched(uri, d.path, d.text, d.revision, typed)
		} else {
			s.closeUnsummarized(d.path)
		}
		return
	}
	// Indexed again after the file events queued before it (see installChange).
	s.queueFileChanges([]fileChange{{URI: uri, Type: 2, closed: true}})
}

// closeUnsummarized puts back the saved declarations of a document closed
// whose file no disk event reads, while no rule reads summaries, when the
// index holds others for it (its buffer, or a file changed on disk while
// open), and analyzes the open documents against them; still open under
// another URI, that buffer is indexed instead. A file the index does not
// hold stays out.
func (s *Server) closeUnsummarized(path string) {
	s.mu.Lock()
	ix, cfg := s.index, s.cfg
	s.mu.Unlock()
	if ix == nil {
		return
	}
	saved, err := readSaved(path)
	indexed := err == nil && indexScope(cfg).Holds(path)
	// Settled against, and compared with, the index as no install changes
	// it until the saved file is put back.
	changed := false
	s.installing(func() {
		held := ix.Symbols(path)
		if held == nil {
			return
		}
		s.mu.Lock()
		// Still open under another URI: its buffer stays indexed.
		buffer, open := s.openBuffer(path)
		s.mu.Unlock()
		var target *index.FileSymbols
		resettled := false
		if open {
			target = addKept(ix, cfg, path, buffer)
			resettled = s.resettle(ix, cfg, [2]*index.FileSymbols{held, target})
		} else if target = savedSymbols(ix, cfg, path, saved, indexed); index.Fingerprint(held) != index.Fingerprint(target) {
			resettled = s.putSymbols(ix, cfg, target, indexed)
		}
		changed = resettled || index.Fingerprint(held) != index.Fingerprint(target)
	})
	// No summaries: analyzing every document again is enough.
	if changed {
		s.queueRefresh(false)
	}
}

// indexScope reports which files the index build of cfg reads (see
// project.IndexScope).
func indexScope(cfg *config.Config) *project.Scope {
	paths := make([]string, 0, len(cfg.Paths))
	for _, p := range cfg.Paths {
		paths = append(paths, filepath.Join(cfg.Root, p))
	}
	return project.IndexScope(cfg.Root, paths, cfg.Exclude)
}

// savedSymbols is the declarations of saved for path when ok, none
// otherwise, as addSource would index them.
func savedSymbols(ix *index.Index, cfg *config.Config, path string, saved []byte, ok bool) *index.FileSymbols {
	if !ok {
		return &index.FileSymbols{Path: path}
	}
	fs := extractKept(cfg, path, saved)
	ix.Settle(fs)
	return fs
}

// putSymbols indexes fs (from savedSymbols) when its file was saved (ok),
// nothing for its path otherwise, then the files resting on the change
// (see resettle, which reports whether there were any); installMu held.
func (s *Server) putSymbols(ix *index.Index, cfg *config.Config, fs *index.FileSymbols, ok bool) (resettled bool) {
	before := ix.Symbols(fs.Path)
	if ok {
		ix.Add(fs)
	} else {
		ix.Remove(fs.Path)
	}
	var after *index.FileSymbols
	if ok {
		after = fs
	}
	return s.resettle(ix, cfg, [2]*index.FileSymbols{before, after})
}

// closeUnwatched puts back into the index the saved declarations of a
// document closed whose file no disk event reads again (none when not
// saved), and builds and analyzes everything again (see restoreClosed)
// unless nothing built may rest on the buffer: never edited, or edited and
// saved with the summaries and the complexity view last reading the saved
// text and no update of it owed or queued, it holds its saved file (or,
// never saved, declares nothing and no build holds it), and the index, the
// summaries and every state typed since the last pause hold the saved
// declarations. Summaries read bodies too, which
// declarations do not tell.
func (s *Server) closeUnwatched(uri, path string, text []byte, revision uint64, typed []typedState) {
	s.mu.Lock()
	ix, cfg, build, built, refreshing := s.index, s.cfg, s.flowBuild, s.flowSymbols[path], s.flowRefreshing > 0
	// An update in progress or queued for the document (a pause pending, or
	// one queued after a build of all files) may read an older buffer.
	running := refreshing || s.reflowing || s.flowPending[uri] || s.flowAfter[uri] || s.reflowQueue[uri]
	indexing := s.indexing
	needsFlow := s.engine != nil && s.engine.NeedsFlow()
	needsComplexity := s.engine != nil && s.engine.NeedsComplexity()
	var costs []byte
	costsRead := false
	if s.complexityBuilt != nil {
		costs, costsRead = s.complexityBuilt.sources[path]
	}
	s.mu.Unlock()
	if ix == nil {
		// No index: only the complexity view may have read the buffer.
		// An index build in progress analyzes every document once it ends.
		if needsComplexity && costsRead && !indexing {
			if saved, err := readSaved(path); err != nil || !bytes.Equal(costs, saved) {
				s.queueRefresh(false) // builds the view again first
			}
		}
		return
	}
	saved, err := readSaved(path)
	// A file the index build never reads (a template) leaves it.
	inScope := indexScope(cfg).Holds(path)
	indexed := err == nil && inScope
	// What the index holds, the saved file settled against it, and the
	// install below are one step: no install lands between them.
	inert := false
	s.installing(func() {
		s.mu.Lock()
		// Still open under another URI: its buffer stays indexed, and what
		// was built on the closed one is built again.
		buffer, open := s.openBuffer(path)
		s.mu.Unlock()
		if open {
			held := ix.Symbols(path)
			s.resettle(ix, cfg, [2]*index.FileSymbols{held, addKept(ix, cfg, path, buffer)})
			return
		}
		target := savedSymbols(ix, cfg, path, saved, indexed)
		print := index.Fingerprint(target)
		held := ix.Symbols(path)
		if held == nil {
			held = &index.FileSymbols{Path: path}
		}
		// Edited, then saved: nothing built rests on the edits when what the
		// summaries and the complexity view last read is the file saved, and
		// no update reading an older buffer is in progress.
		savedRead := err == nil && bytes.Equal(saved, text) && !running &&
			(!needsFlow || build != nil && !build.Owes(path) && readSavedBy(build, path, saved)) &&
			(!needsComplexity || costsRead && bytes.Equal(costs, saved))
		declared := !slices.ContainsFunc(typed, func(st typedState) bool { return st.print != print }) && index.Fingerprint(held) == print &&
			(built == nil || index.Fingerprint(built) == print)
		// A file the index build never reads, declaring nothing whatever its
		// text: no other file read anything of it.
		template := !inScope && print == index.Fingerprint(&index.FileSymbols{Path: path})
		inert = declared && (template || (revision == 0 || savedRead) &&
			(err == nil && bytes.Equal(saved, text) || err != nil && !refreshing && (build == nil || !build.Has(path))))
		// Inert, what a build may have read of the buffer is what it reads
		// now; the index holds these declarations already, so no other file
		// rests on a change.
		s.putSymbols(ix, cfg, target, indexed)
	})
	if !inert {
		s.restoreClosed()
	}
}

// readSavedBy reports whether build read the file saved at path: the
// buffer it was given is that text, or, given none, it read the file from
// disk (a change on disk since moves the epoch, see watchedFilesChanged).
func readSavedBy(build *project.FlowBuild, path string, saved []byte) bool {
	if src, ok := build.Source(path); ok {
		return bytes.Equal(src, saved)
	}
	return build.Has(path)
}

// restoreClosed, once the declarations of the saved file of a document
// closed are back in the index (see closeUnwatched), builds the flow summaries
// and the complexity view again, as a disk change would, and analyzes the
// open documents against them.
func (s *Server) restoreClosed() {
	// Once the index holds it: a build that read part of it is not
	// published.
	s.mu.Lock()
	s.flowEpoch++
	s.mu.Unlock()
	s.queueRefresh(true) // the complexity view is built again first
}

// complexityEnabled reports, under the server lock, whether rules read the
// project complexity view.
func (s *Server) complexityEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine != nil && s.engine.NeedsComplexity()
}

// flowEnabled reads the project-summary contracts under the server lock.
func (s *Server) flowEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine != nil && (s.engine.NeedsFlow() || s.engine.NeedsComplexity())
}

// analyzeChanged publishes the diagnostics of a changed document against the
// summaries of the other files, then has its own updated (see reflowLater):
// updating them may take seconds when the document lies on a cycle of
// calls, during which no declaration another file sees has changed. The
// project complexity view is rebuilt then too, not before these
// diagnostics: on a large project it takes seconds, and meanwhile the
// edited document's scan facts come from its own text.
func (s *Server) analyzeChanged(uri string) {
	if !s.flowEnabled() {
		// The index alone serves the semantic rules: the buffer replaces
		// the file there, with no summary to update.
		changed, seq := s.indexPlain(uri)
		snapshot := s.analyzeNow(uri) // first: the document edited
		if changed {
			s.queueRefreshAfter(seq, uri, snapshot) // the others read its declarations
		}
		return
	}
	s.indexDoc(uri)
	s.analyzeNow(uri)
	s.reflowLater(uri)
}

// reflowLater updates the flow summaries of uri's buffer once editing
// pauses for FlowDelay, with those of every document edited meanwhile: an
// update within a recursion keeps cores busy for seconds, which a pause
// after each keystroke would repeat.
func (s *Server) reflowLater(uri string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flowPending == nil {
		s.flowPending = map[string]bool{}
	}
	s.flowPending[uri] = true
	if s.flowTimer != nil {
		s.flowTimer.Stop()
	}
	s.flowTimer = s.afterFunc(FlowDelay, s.reflowPending)
}

// reflowPending updates the flow summaries of the documents reflowLater
// queued.
func (s *Server) reflowPending() {
	s.mu.Lock()
	uris := slices.Sorted(maps.Keys(s.flowPending))
	clear(s.flowPending)
	s.mu.Unlock()
	s.reflow(uris...)
}

// reflow updates the flow summaries of the buffers of uris (see
// reindexDoc), one update at a time: a document changed while one runs is
// queued, and its latest text summarized once that update ends. Open
// documents are analyzed again when a summary changed.
func (s *Server) reflow(uris ...string) {
	s.mu.Lock()
	if s.reflowQueue == nil {
		s.reflowQueue = map[string]bool{}
	}
	for _, uri := range uris {
		s.reflowQueue[uri] = true
	}
	if s.reflowing {
		s.mu.Unlock()
		return
	}
	s.reflowing = true
	s.mu.Unlock()
	defer s.guard("flow update", nil)
	defer func() {
		s.mu.Lock()
		s.reflowing = false
		s.mu.Unlock()
	}()
	changed := false
	for {
		s.mu.Lock()
		uris := slices.Sorted(maps.Keys(s.reflowQueue))
		clear(s.reflowQueue)
		s.mu.Unlock()
		if len(uris) == 0 {
			break
		}
		for _, u := range uris {
			changed = s.reindexDoc(u) || changed
		}
	}
	// One complexity view for every document updated, once their buffers
	// are all indexed.
	if s.refreshComplexity() {
		changed = true
	}
	if changed {
		s.reanalyzeAll()
	}
}
