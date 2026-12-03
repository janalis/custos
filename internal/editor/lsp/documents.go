package lsp

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"time"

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
	s.mu.Lock()
	s.docs[d.uri] = d
	s.mu.Unlock()
	s.analyzeChanged(d.uri)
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
	if d.timer != nil {
		d.timer.Stop()
	}
	uri := d.uri
	d.timer = time.AfterFunc(Debounce, func() { s.analyzeChanged(uri) })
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
		if ok {
			if d.timer != nil {
				d.timer.Stop()
			}
			typed = s.flowTypedStates[d.path]
			delete(s.flowTypedStates, d.path)
			delete(s.flowSince, d.path)
			delete(s.flowEdited, d.path)
		}
		delete(s.docs, uri)
		_ = s.c.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{URI: uri, Diagnostics: []protocolDiagnostic{}})
		return d
	}()
	if !s.flowEnabled() {
		// Nothing summarized the buffer: the index takes the saved file
		// back, which no disk event reads again.
		if d != nil {
			s.mu.Lock()
			ix, cfg := s.index, s.cfg
			s.mu.Unlock()
			if ix != nil {
				putSaved(ix, cfg, d.path)
			}
		}
		return
	}
	// The index held the buffer, which nothing tells an update was closed
	// when the file is not named .php: it is not read again from disk. Its
	// saved file is read with no lock held.
	if d != nil && !strings.HasSuffix(strings.ToLower(d.path), ".php") {
		s.closeUnwatched(d.path, d.text, typed)
	}
	s.watchedFilesChanged([]fileChange{{URI: uri, Type: 2}})
}

// putSaved indexes the declarations of the saved file at path in place of
// those indexed for it, none when it cannot be read.
func putSaved(ix *index.Index, cfg *config.Config, path string) {
	saved, err := readSaved(path)
	putSource(ix, cfg, path, saved, err == nil)
}

// putSource indexes saved for path when ok, nothing otherwise.
func putSource(ix *index.Index, cfg *config.Config, path string, saved []byte, ok bool) {
	if ok {
		addSource(ix, cfg, path, saved)
	} else {
		ix.Remove(path)
	}
}

// closeUnwatched puts back into the index the saved declarations of a
// document closed whose file no disk event reads again (none when not
// saved). Unless nothing built may rest on the buffer of text (its saved
// file holds the same text, or none is saved and the flow build does not
// hold it; no state typed since the last pause, nor the declarations the
// summaries were made with, differs), everything is built and analyzed
// again (see restoreClosed): summaries read bodies too.
func (s *Server) closeUnwatched(path string, text []byte, typed []typedState) {
	s.mu.Lock()
	ix, cfg, build, built := s.index, s.cfg, s.flowBuild, s.flowSymbols[path]
	s.mu.Unlock()
	if ix == nil {
		return
	}
	saved, err := readSaved(path)
	target := &index.FileSymbols{Path: path}
	if err == nil {
		target = extractSource(cfg, path, saved)
	}
	print := index.Fingerprint(target)
	same := err == nil && bytes.Equal(saved, text) || err != nil && (build == nil || !slices.Contains(build.Files(), path))
	if !same || built != nil && index.Fingerprint(built) != print || slices.ContainsFunc(typed, func(st typedState) bool { return st.print != print }) {
		s.restoreClosed(ix, cfg, path, saved, err == nil)
		return
	}
	// Nothing rests on what changes.
	putSource(ix, cfg, path, saved, err == nil)
}

// restoreClosed puts back into the index the declarations of the saved
// file of a document closed (none when not saved), as a disk change would,
// then builds the flow summaries and the complexity view again and
// analyzes the open documents against them.
func (s *Server) restoreClosed(ix *index.Index, cfg *config.Config, path string, saved []byte, ok bool) {
	putSource(ix, cfg, path, saved, ok)
	// Once the index holds it: a build that read part of it is not
	// published.
	s.mu.Lock()
	s.flowEpoch++
	s.mu.Unlock()
	s.refreshFlow()
	s.refreshComplexity()
	s.reanalyzeAll()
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
		s.analyzeNow(uri)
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
	s.flowTimer = time.AfterFunc(FlowDelay, s.reflowPending)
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
