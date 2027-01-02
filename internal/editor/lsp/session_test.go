package lsp

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

// TestSessionLife: requests outside initialize … shutdown are refused.
func TestSessionLife(t *testing.T) {
	cl := startServer(t)
	hover := map[string]any{"textDocument": map[string]any{"uri": "file:///tmp/a.php"}, "position": position{}}
	refused := func(when string, res *message, code int) {
		t.Helper()
		if res.Error == nil || res.Error.Code != code {
			t.Errorf("%s: %s %+v", when, res.Result, res.Error)
		}
	}
	refused("before initialize", cl.call(1, "textDocument/hover", hover), codeNotInitialized)
	cl.initialize(map[string]any{"rootUri": pathURI(t.TempDir())})
	refused("second initialize", cl.call(2, "initialize", map[string]any{"rootUri": pathURI(t.TempDir())}), codeInvalidRequest)
	if res := cl.call(3, "textDocument/hover", hover); res.Error != nil {
		t.Errorf("hover: %+v", res.Error)
	}
	if res := cl.call(4, "shutdown", nil); res.Error != nil {
		t.Errorf("shutdown: %+v", res.Error)
	}
	_ = cl.c.notify("$/setTrace", nil)
	refused("after shutdown", cl.call(5, "textDocument/hover", hover), codeInvalidRequest)
}

// TestRefusalToAClosedOutput ends the server, as any failed answer.
func TestRefusalToAClosedOutput(t *testing.T) {
	pr, pw := io.Pipe()
	pr.Close()
	if err := Serve(context.Background(), strings.NewReader(frame(`{"jsonrpc":"2.0","id":1,"method":"textDocument/hover"}`)), pw); err == nil {
		t.Error("the server went on")
	}
}

// TestUnreadableMessageHasNullID: the answer names no request.
func TestUnreadableMessageHasNullID(t *testing.T) {
	var out strings.Builder
	if err := Serve(context.Background(), strings.NewReader(frame(`{nope`)), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"id":null`) || !strings.Contains(out.String(), "-32700") {
		t.Errorf("got %s", out.String())
	}
}

// TestPlainEdits: a client that takes no versioned edits gets `changes`.
func TestPlainEdits(t *testing.T) {
	cl := startServer(t)
	cl.initialize(map[string]any{"rootUri": pathURI(t.TempDir()), "capabilities": map[string]any{"workspace": map[string]any{"workspaceEdit": map[string]any{}}}})
	uri := "file:///tmp/plain.php"
	cl.open(uri, "<?php\n;\n")
	cl.diagsFor(uri)
	res := cl.call(2, "textDocument/codeAction", map[string]any{"textDocument": map[string]any{"uri": uri}, "range": zeroRange, "context": map[string]any{"only": []string{kindFixAll}}})
	var actions []codeAction
	_ = json.Unmarshal(res.Result, &actions)
	if len(actions) != 1 || len(actions[0].Edit.Changes[uri]) != 1 || actions[0].Edit.DocumentChanges != nil {
		t.Errorf("got %s", res.Result)
	}
}
