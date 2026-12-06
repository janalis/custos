package lsp

import (
	"encoding/json"
)

func (s *Server) handle(m *message) (result any, rerr *rpcError) {
	// A crashing rule must never take the server down; a request that
	// crashed gets an error, not a null success.
	defer s.guard("handling "+m.Method, func() {
		result, rerr = nil, &rpcError{Code: codeInternalError, Message: "custos crashed handling " + m.Method}
	})
	switch m.Method {
	case "initialize":
		return s.initialize(m.Params)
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
	case "$/cancelRequest", "$/setTrace":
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
		if len(p.Settings) > 0 && string(p.Settings) != "null" {
			s.mu.Lock()
			s.initOpts = p.Settings
			s.mu.Unlock()
		}
		s.mu.Lock()
		starts := s.indexStarts
		s.mu.Unlock()
		reflow, err := s.reconfigure()
		if err != nil {
			s.logf("configuration: %v", err)
		}
		s.mu.Lock()
		// A build began and a flow rule has no summaries: analyzed by the
		// build, with them, once done (now, without, then again).
		wait := s.indexStarts != starts && s.engine != nil && s.engine.NeedsFlow() && s.flow == nil
		s.mu.Unlock()
		switch {
		case wait:
		case reflow:
			s.queueRefresh(true) // the summaries first, off this goroutine
		default:
			s.reanalyzeAll()
		}
		return nil, nil
	case "textDocument/codeAction":
		var p codeActionParams
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		return s.codeActions(p), nil
	case "codeAction/resolve":
		var a codeAction
		if err := json.Unmarshal(m.Params, &a); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		return s.resolveAction(a)
	case "textDocument/formatting", "textDocument/rangeFormatting":
		var p formattingParams
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		if m.Method == "textDocument/rangeFormatting" && p.Range == nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "rangeFormatting needs a range"}
		}
		return s.formatting(p), nil
	case "workspace/executeCommand":
		var p executeCommandParams
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
		}
		return s.executeCommand(p)
	}
	if m.ID != nil {
		return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + m.Method}
	}
	return nil, nil
}
