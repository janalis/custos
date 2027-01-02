package lsp

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// The handlers on the document as it is now.

func (s *Server) hoverNow(p positionParams) *hoverResult {
	return s.hover(s.view(p.TextDocument.URI), p.Position)
}

func (s *Server) definitionNow(p positionParams) *location {
	return s.definition(s.view(p.TextDocument.URI), p.Position)
}

func (s *Server) actionsNow(p codeActionParams) []codeAction {
	return s.codeActions(context.Background(), s.view(p.TextDocument.URI), p)
}

// send writes a request without waiting for its answer.
func (cl *client) send(id, method string, p any) {
	cl.t.Helper()
	raw := json.RawMessage(id)
	if err := cl.c.write(&message{ID: &raw, Method: method, Params: mustJSON(p)}); err != nil {
		cl.t.Fatal(err)
	}
}

// answered waits for the answer to the request id names.
func (cl *client) answered(id string) *message {
	cl.t.Helper()
	timeout := testbudget.After(5 * time.Second)
	for {
		select {
		case m, ok := <-cl.out:
			if !ok {
				cl.t.Fatal("connection closed")
			}
			if m.ID != nil && string(*m.ID) == id && m.Method == "" {
				return m
			}
		case <-timeout:
			cl.t.Fatalf("no answer to %s", id)
		}
	}
}

func wholeFile(uri string) map[string]any {
	return map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"range":        map[string]any{"start": position{}, "end": position{Line: 9999}},
		"context":      map[string]any{"diagnostics": []any{}},
	}
}

// TestHoverDuringCodeAction: a code action whose checks take long delays
// neither a hover nor its own cancellation.
func TestHoverDuringCodeAction(t *testing.T) {
	rule := newFreshnessGate()
	useRules(t, rule)
	cl, uri := openWith(t, true, suppressSrc)
	rule.armed.Store(true)
	cl.send(`"slow"`, "textDocument/codeAction", wholeFile(uri))
	waitFreshness(t, rule.started)
	cl.send("8", "textDocument/hover", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": position{1, 0}})
	if res := cl.answered("8"); res.Error != nil || !strings.Contains(string(res.Result), "int") {
		t.Fatalf("hover: %s %+v", res.Result, res.Error)
	}
	_ = cl.c.notify("$/cancelRequest", map[string]any{"id": "other"})
	_ = cl.c.notify("$/cancelRequest", map[string]any{"id": "slow"})
	// A request read after the cancellation shows it was applied.
	cl.send("9", "textDocument/hover", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": position{1, 0}})
	cl.answered("9")
	close(rule.release)
	if res := cl.answered(`"slow"`); res.Error == nil || res.Error.Code != codeRequestCanceled {
		t.Fatalf("canceled: %s %+v", res.Result, res.Error)
	}
}

// TestRequestReadsTheTextItWasSentFor: an edit read after a request does
// not change its answer.
func TestRequestReadsTheTextItWasSentFor(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, testRule{})
	s.requests = newRequests()
	uri := "file:///tmp/order.php"
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php\n$a = 1;\n"}})
	_, run := s.prepare(&message{Method: "textDocument/hover", Params: mustJSON(positionOf(t, uri, "<?php\n$a = 1;\n", "$a", 0, 0))})
	s.change(fullChange(uri, 2, "<?php\n$a = 'x';\n"))
	got, rerr := run(t.Context())
	if h, ok := got.(*hoverResult); !ok || rerr != nil || !strings.Contains(h.Contents.Value, "int") {
		t.Fatalf("hover: %+v %+v", got, rerr)
	}
}

// TestRequestWaitsForASlot: a request canceled before one is free ends.
func TestRequestWaitsForASlot(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, testRule{})
	full := make(chan struct{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	ran := false
	if result, rerr := s.guarded(ctx, "x", full, func(context.Context) (any, *rpcError) { ran = true; return 1, nil }); ran || result != nil || rerr != nil {
		t.Errorf("ran %v: %v %v", ran, result, rerr)
	}
	slot := make(chan struct{}, 1)
	if _, rerr := s.guarded(t.Context(), "x", slot, func(context.Context) (any, *rpcError) { panic("boom") }); rerr == nil || rerr.Code != codeInternalError || len(slot) != 0 {
		t.Errorf("crash: %+v, %d slots held", rerr, len(slot))
	}
}

// TestExitCancelsRequests: the server ends without finishing them.
func TestExitCancelsRequests(t *testing.T) {
	rule := newFreshnessGate()
	useRules(t, rule)
	cl, uri := openWith(t, true, suppressSrc)
	rule.armed.Store(true)
	cl.send("7", "textDocument/codeAction", wholeFile(uri))
	waitFreshness(t, rule.started)
	_ = cl.c.notify("exit", nil)
	<-cl.srv.ctx.Done()
	close(rule.release)
	if res := cl.answered("7"); res.Error == nil || res.Error.Code != codeRequestCanceled {
		t.Fatalf("got %s %+v", res.Result, res.Error)
	}
}

// TestSuppressionsAreCapped: a selection of many findings is offered a
// bounded number of suppressions, and every quick-fix.
func TestSuppressionsAreCapped(t *testing.T) {
	var src strings.Builder
	src.WriteString("<?php\n$a = 1;\n")
	for range maxSuppressions + 10 {
		src.WriteString("function () {\n    ;\n};\n")
	}
	s := whiteBox(t, t.TempDir(), io.Discard, testRule{})
	uri := "file:///tmp/many.php"
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: src.String()}})
	s.resolve = true
	s.analyzeNow(uri)
	p, _ := params[codeActionParams](&message{Params: mustJSON(wholeFile(uri))})
	fixes, suppressions := 0, 0
	for _, a := range s.actionsNow(p) {
		switch {
		case strings.HasPrefix(a.Title, "Suppress "):
			suppressions++
		case a.Kind == "quickfix":
			fixes++
		}
	}
	if suppressions != maxSuppressions || fixes != maxSuppressions+10 {
		t.Errorf("%d suppressions, %d fixes", suppressions, fixes)
	}
}

// TestCanceledCodeActions: a request canceled before its findings are gone
// through computes no action for them.
func TestCanceledCodeActions(t *testing.T) {
	s := whiteBox(t, t.TempDir(), io.Discard, testRule{})
	uri := "file:///tmp/canceled.php"
	openFresh(s, uri, "<?php ;")
	var p codeActionParams
	if err := json.Unmarshal(mustJSON(wholeFile(uri)), &p); err != nil {
		t.Fatal(err)
	}
	if got := s.actionsNow(p); len(got) == 0 {
		t.Fatal("no action to cancel")
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if got := s.codeActions(canceled, s.view(uri), p); got != nil {
		t.Errorf("actions: %+v", got)
	}
}
