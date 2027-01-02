package lsp

import (
	"bytes"
	"encoding/json"
)

// handle applies a message that changes the server's state, in the order
// received; prepare takes the requests that only read it.
func (s *Server) handle(m *message) (result any, rerr *rpcError) {
	defer s.guard("handling "+m.Method, func() { result, rerr = nil, crashed(m.Method) })
	switch m.Method {
	case "initialize":
		result, rerr = s.initialize(m.Params)
		s.configured = rerr == nil
		return result, rerr
	case "initialized":
		s.mu.Lock()
		s.initialized = true
		s.mu.Unlock()
		if s.watchDynamic {
			s.registerWatchers()
		}
		if s.beginIndexing() {
			go s.buildIndex()
		}
		return nil, nil
	case "workspace/didChangeWatchedFiles":
		var p struct {
			Changes []fileChange `json:"changes"`
		}
		_ = json.Unmarshal(m.Params, &p)
		s.queueFileChanges(p.Changes)
		return nil, nil
	case "textDocument/didSave":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		_ = json.Unmarshal(m.Params, &p)
		go func() {
			defer s.guard("save", nil)
			// The saved file's symbols may change what other open documents
			// report (e.g. a method added or removed), so they are re-analyzed.
			s.reflow(p.TextDocument.URI)
		}()
		return nil, nil
	case "$/cancelRequest":
		var p struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.Unmarshal(m.Params, &p)
		s.requests.cancel(p.ID)
		return nil, nil
	case "$/setTrace":
		return nil, nil
	case "shutdown":
		s.shutdown = true
		return nil, nil
	case "textDocument/didOpen":
		var p didOpenParams
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		s.open(p)
		return nil, nil
	case "textDocument/didChange":
		var p didChangeParams
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		s.change(p)
		return nil, nil
	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		_ = json.Unmarshal(m.Params, &p)
		s.close(p.TextDocument.URI)
		return nil, nil
	case "workspace/didChangeConfiguration":
		var p struct {
			Settings json.RawMessage `json:"settings"`
		}
		_ = json.Unmarshal(m.Params, &p)
		s.mu.Lock()
		if len(p.Settings) > 0 && string(p.Settings) != "null" {
			if !bytes.Equal(p.Settings, s.initOpts) {
				s.shownFailure = "" // settings changed: their error is shown again
			}
			s.initOpts = p.Settings
		}
		s.mu.Unlock()
		reflow, err := s.reconfigure()
		if err != nil {
			s.configurationFailed(err)
		}
		if reflow {
			// The documents analyzed before the summary build too (see
			// refreshAfter), off this goroutine.
			s.queueConfiguredRefresh()
		} else {
			// With a build begun, analyzed now as well (a rule disabled
			// shows at once), and again once it is done.
			s.reanalyzeAll()
		}
		return nil, nil
	}
	if m.ID != nil {
		return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + m.Method}
	}
	return nil, nil
}
