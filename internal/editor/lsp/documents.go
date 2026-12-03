package lsp

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"time"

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
			delete(s.flowTypedStates, d.path)
			delete(s.flowSince, d.path)
			delete(s.flowEdited, d.path)
		}
		delete(s.docs, uri)
		_ = s.c.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{URI: uri, Diagnostics: []protocolDiagnostic{}})
		return d
	}()
	if !s.flowEnabled() {
		return
	}
	// The index held the buffer, which nothing tells an update was closed
	// when the file is not named .php: it is not read again from disk. Its
	// saved file is read with no lock held.
	if d != nil && !strings.HasSuffix(strings.ToLower(d.path), ".php") && (d.revision > 0 || !savedAs(d.path, d.text)) {
		s.mu.Lock()
		ix, cfg := s.index, s.cfg
		s.mu.Unlock()
		// The index takes the saved file back, as a disk change would.
		if ix != nil {
			if saved, err := readSaved(d.path); err == nil {
				addSource(ix, cfg, d.path, saved)
			} else {
				ix.Remove(d.path)
			}
		}
		s.mu.Lock()
		s.flowEpoch++
		s.mu.Unlock()
		s.refreshFlow()
	}
	s.watchedFilesChanged([]fileChange{{URI: uri, Type: 2}})
}

// savedAs reports whether the file at path holds text.
func savedAs(path string, text []byte) bool {
	saved, err := readSaved(path)
	return err == nil && bytes.Equal(saved, text)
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
