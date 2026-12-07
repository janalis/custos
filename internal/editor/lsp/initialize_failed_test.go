package lsp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// initializeShowing sends initialize and returns the message shown before
// its response (empty for none), and the response.
func initializeShowing(cl *client, params map[string]any) (shown string, res *message) {
	cl.t.Helper()
	raw := json.RawMessage("1")
	b, _ := json.Marshal(params)
	if err := cl.c.write(&message{ID: &raw, Method: "initialize", Params: b}); err != nil {
		cl.t.Fatal(err)
	}
	timeout := time.After(testbudget.Of(5 * time.Second))
	for {
		select {
		case m, ok := <-cl.out:
			if !ok {
				cl.t.Fatal("connection closed")
			}
			if m.Method == "window/showMessage" {
				var p struct{ Message string }
				_ = json.Unmarshal(m.Params, &p)
				shown = p.Message
			}
			if m.ID != nil && string(*m.ID) == "1" && m.Method == "" {
				return shown, m
			}
		case <-timeout:
			cl.t.Fatal("no initialize response")
		}
	}
}

// custos.json invalid as the editor starts: the server starts, shows the
// error, serves the requests a document gets without analyzing it, and
// analyzes once the file is fixed.
func TestFailedConfigurationAtStartFixedLater(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, config.FileName)
	if err := os.WriteFile(cfgPath, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	cl := startServer(t)
	shown, res := initializeShowing(cl, map[string]any{"rootUri": "file://" + dir, "capabilities": map[string]any{}})
	if res.Error != nil || shown == "" {
		t.Fatalf("initialize: %+v, shown %q", res.Error, shown)
	}
	if err := cl.c.write(&message{Method: "initialized", Params: json.RawMessage("{}")}); err != nil {
		t.Fatal(err)
	}
	uri := "file://" + filepath.Join(dir, "a.php")
	cl.open(uri, "<?php\n$x = 1;;\n")
	for _, method := range []string{"textDocument/formatting", "textDocument/codeAction"} {
		params := map[string]any{
			"textDocument": map[string]any{"uri": uri}, "options": map[string]any{"tabSize": 4, "insertSpaces": true},
			"range": map[string]any{"start": map[string]any{"line": 0, "character": 0}, "end": map[string]any{"line": 1, "character": 0}}, "context": map[string]any{"diagnostics": []any{}},
		}
		if res := cl.call(2, method, params); res == nil {
			t.Fatalf("%s: no response", method)
		}
	}
	if err := os.WriteFile(cfgPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(map[string]any{"changes": []any{map[string]any{"uri": "file://" + cfgPath, "type": 2}}})
	if err := cl.c.write(&message{Method: "workspace/didChangeWatchedFiles", Params: b}); err != nil {
		t.Fatal(err)
	}
	cl.diagsN(uri, 1)
}
