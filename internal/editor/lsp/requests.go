package lsp

import (
	"context"
	"encoding/json"
	"runtime"
	"sync"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project/baseline"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/index"
)

// answer computes the result of a request; it may stop early once ctx is
// done, its result then unused.
type answer func(ctx context.Context) (any, *rpcError)

// requests are the requests being answered, off the goroutine that reads
// messages so that a long one delays neither edits nor other requests.
type requests struct {
	mu      sync.Mutex
	cancels map[string]context.CancelFunc // by request ID as written
	running sync.WaitGroup
	// slow and quick bound the requests answered at once: those running
	// rules or the formatter on a document never delay a hover.
	slow, quick chan struct{}
}

func newRequests() *requests {
	n := runtime.GOMAXPROCS(0)
	return &requests{cancels: map[string]context.CancelFunc{}, slow: make(chan struct{}, max(1, n/2)), quick: make(chan struct{}, n)}
}

// cancel stops the request id names, if it is still running.
func (r *requests) cancel(id json.RawMessage) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if stop := r.cancels[string(id)]; stop != nil {
		stop()
	}
}

// start answers m off the calling goroutine; a request canceled meanwhile
// gets an error saying so.
func (s *Server) start(ctx context.Context, m *message, slot chan struct{}, run answer) {
	ctx, stop := context.WithCancel(ctx)
	r := s.requests
	id := ""
	if m.ID != nil {
		id = string(*m.ID)
	}
	r.mu.Lock()
	r.cancels[id] = stop
	r.mu.Unlock()
	r.running.Go(func() {
		defer stop()
		result, rerr := s.guarded(ctx, m.Method, slot, run)
		r.mu.Lock()
		delete(r.cancels, id)
		r.mu.Unlock()
		if ctx.Err() != nil {
			result, rerr = nil, &rpcError{Code: codeRequestCanceled, Message: "request canceled"}
		}
		if m.ID != nil {
			_ = s.c.reply(m.ID, result, rerr) // a closed stream ends the reading loop
		}
	})
}

// guarded runs an answer once a slot is free, a crash answered as an error.
func (s *Server) guarded(ctx context.Context, method string, slot chan struct{}, run answer) (result any, rerr *rpcError) {
	defer s.guard("handling "+method, func() { result, rerr = nil, crashed(method) })
	select {
	case slot <- struct{}{}:
		defer func() { <-slot }()
		return run(ctx)
	case <-ctx.Done():
		return nil, nil
	}
}

// crashed is the error answering a request whose handling panicked: a
// crashing rule must never take the server down, nor give a null success.
func crashed(method string) *rpcError {
	return &rpcError{Code: codeInternalError, Message: "custos crashed handling " + method}
}

// params decodes the parameters of m.
func params[T any](m *message) (p T, rerr *rpcError) {
	if err := json.Unmarshal(m.Params, &p); err != nil {
		return p, &rpcError{Code: codeInvalidParams, Message: err.Error()}
	}
	return p, nil
}

// prepare returns what answers a request that only reads the documents, and
// the slots it runs in; nil for any other message. It reads the document
// now, on the goroutine applying edits, so that the answer is about the
// text the client asked it for.
func (s *Server) prepare(m *message) (slot chan struct{}, run answer) {
	refuse := func(rerr *rpcError) (chan struct{}, answer) {
		return s.requests.quick, func(context.Context) (any, *rpcError) { return nil, rerr }
	}
	switch m.Method {
	case "textDocument/codeAction":
		p, rerr := params[codeActionParams](m)
		if rerr != nil {
			return refuse(rerr)
		}
		v := s.view(p.TextDocument.URI)
		return s.requests.slow, func(ctx context.Context) (any, *rpcError) { return s.codeActions(ctx, v, p), nil }
	case "codeAction/resolve":
		a, rerr := params[codeAction](m)
		if rerr != nil {
			return refuse(rerr)
		}
		return s.requests.slow, func(ctx context.Context) (any, *rpcError) { return s.resolveAction(ctx, a) }
	case "textDocument/formatting", "textDocument/rangeFormatting":
		p, rerr := params[formattingParams](m)
		if rerr == nil && m.Method == "textDocument/rangeFormatting" && p.Range == nil {
			rerr = &rpcError{Code: codeInvalidParams, Message: "rangeFormatting needs a range"}
		}
		if rerr != nil {
			return refuse(rerr)
		}
		v := s.view(p.TextDocument.URI)
		return s.requests.slow, func(context.Context) (any, *rpcError) { return s.formatting(v, p), nil }
	case "textDocument/hover", "textDocument/definition":
		p, rerr := params[positionParams](m)
		if rerr != nil {
			return refuse(rerr)
		}
		v := s.view(p.TextDocument.URI)
		return s.requests.quick, func(context.Context) (any, *rpcError) {
			// A typed nil would encode as a result, not as null.
			if m.Method == "textDocument/hover" {
				if h := s.hover(v, p.Position); h != nil {
					return h, nil
				}
				return nil, nil
			}
			if l := s.definition(v, p.Position); l != nil {
				return l, nil
			}
			return nil, nil
		}
	case "workspace/symbol":
		p, rerr := params[struct {
			Query string `json:"query"`
		}](m)
		if rerr != nil {
			return refuse(rerr)
		}
		return s.requests.quick, func(context.Context) (any, *rpcError) { return s.workspaceSymbols(p.Query), nil }
	case "workspace/executeCommand":
		p, rerr := params[executeCommandParams](m)
		if rerr != nil {
			return refuse(rerr)
		}
		return s.requests.slow, func(ctx context.Context) (any, *rpcError) { return s.executeCommand(ctx, p) }
	}
	return nil, nil
}

// view is an open document and the configuration reading it, as they were
// at one moment: an edit replaces the text, its line index and the
// findings, never modifies them.
type view struct {
	uri string
	// doc is nil when the document is not open.
	doc               *document
	path              string
	text              []byte
	lines             *syntax.LineIndex
	findings          []diagnostic.Finding
	version, analyzed int
	snapshot          uint64
	revision          uint64
	analysisEngine    *analysis.Engine
	engine            *analysis.Engine
	cfg               *config.Config
	baseline          *baseline.Baseline
	index             *index.Index
	hoverMarkdown     bool
}

// view reads the document uri names.
func (s *Server) view(uri string) view {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := view{uri: uri, engine: s.engine, cfg: s.cfg, baseline: s.baseline, index: s.index, hoverMarkdown: s.hoverMarkdown}
	if d := s.docs[uri]; d != nil {
		v.doc, v.path, v.text, v.lines, v.findings = d, d.path, d.text, d.lines, d.findings
		v.version, v.analyzed, v.snapshot, v.revision, v.analysisEngine = d.version, d.analyzed, d.snapshot, d.revision, d.analysisEngine
	}
	return v
}

// fresh reports whether the findings are those of the text and the engine.
func (v view) fresh() bool {
	return v.doc != nil && v.engine != nil && v.analyzed == v.version && v.analysisEngine == v.engine
}

// current reports whether the document still has the text of v, read by the
// same configuration; s.mu held.
func (s *Server) current(v view) bool {
	d := s.docs[v.uri]
	return d != nil && d == v.doc && d.version == v.version && d.revision == v.revision && s.engine == v.engine && s.baseline == v.baseline
}
