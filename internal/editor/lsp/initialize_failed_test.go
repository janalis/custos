package lsp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
// error, answers the requests a document gets without analyzing it, shows
// a reload failing again, and analyzes once the file is fixed.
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
	notify(cl, "initialized", map[string]any{})
	uri := "file://" + filepath.Join(dir, "a.php")
	openVersion(cl, uri, -1, "<?php\n$x = 1;;\n") // -1: as a document never analyzed
	whole := map[string]any{"start": map[string]any{"line": 0, "character": 0}, "end": map[string]any{"line": 1, "character": 0}}
	doc := map[string]any{"uri": uri}
	options := map[string]any{"tabSize": 4, "insertSpaces": true}
	for i, req := range []struct {
		method string
		params map[string]any
		fails  bool
	}{
		{"textDocument/formatting", map[string]any{"textDocument": doc, "options": options}, false},
		{"textDocument/rangeFormatting", map[string]any{"textDocument": doc, "options": options, "range": whole}, false},
		{"textDocument/codeAction", map[string]any{"textDocument": doc, "range": whole, "context": map[string]any{"diagnostics": []any{}}}, false},
		{"workspace/executeCommand", map[string]any{"command": cmdFixFile, "arguments": []any{uri}}, true},
		{"workspace/executeCommand", map[string]any{"command": cmdFixRule, "arguments": []any{uri, "UnnecessarySemicolon"}}, true},
		{"codeAction/resolve", map[string]any{"title": "fix", "data": map[string]any{"uri": uri, "version": -1, "snapshot": 0, "all": true}}, true},
	} {
		res := cl.call(10+i, req.method, req.params)
		if req.fails != (res.Error != nil) || res.Error != nil && res.Error.Code != codeRequestFailed {
			t.Fatalf("%s: error %+v", req.method, res.Error)
		}
	}
	// Another file changed: tried again, the same error not shown again;
	// edited into another invalid state: shown.
	notify(cl, "workspace/didChangeWatchedFiles", map[string]any{"changes": []any{map[string]any{"uri": uri, "type": 2}}})
	cl.logContaining("configuration") // tried again and logged (shown after, were it shown)
	if err := os.WriteFile(cfgPath, []byte(`{"php":"5.2"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	notify(cl, "workspace/didChangeWatchedFiles", map[string]any{"changes": []any{map[string]any{"uri": "file://" + cfgPath, "type": 2}}})
	var again struct{ Message string }
	_ = json.Unmarshal(cl.wait("window/showMessage").Params, &again)
	if again.Message == shown || !strings.Contains(again.Message, "5.2") {
		t.Fatalf("shown %q after %q", again.Message, shown)
	}
	// Saved again, still failing the same way: shown again, as an answer
	// to the save.
	notify(cl, "workspace/didChangeWatchedFiles", map[string]any{"changes": []any{map[string]any{"uri": "file://" + cfgPath, "type": 2}}})
	var same struct{ Message string }
	_ = json.Unmarshal(cl.wait("window/showMessage").Params, &same)
	if same.Message != again.Message {
		t.Fatalf("shown %q after %q", same.Message, again.Message)
	}
	// The editor's settings changed: shown again too.
	notify(cl, "workspace/didChangeConfiguration", map[string]any{"settings": map[string]any{"exclude": []string{"tmp"}}})
	same.Message = ""
	_ = json.Unmarshal(cl.wait("window/showMessage").Params, &same)
	if same.Message != again.Message {
		t.Fatalf("shown %q after %q", same.Message, again.Message)
	}
	if err := os.WriteFile(cfgPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	notify(cl, "workspace/didChangeWatchedFiles", map[string]any{"changes": []any{map[string]any{"uri": "file://" + cfgPath, "type": 2}}})
	cl.diagsN(uri, 1)
}

// A custom rule file invalid as the editor starts, then fixed: the server
// analyzes, though it knew no input to watch for.
func TestFailedCustomRuleFileAtStartFixedLater(t *testing.T) {
	dir := t.TempDir()
	rules := filepath.Join(dir, "rules.json")
	writeTree(t, dir, map[string]string{config.FileName: `{"customRuleFiles":["rules.json"]}`, "rules.json": "["})
	cl := startServer(t)
	if shown, res := initializeShowing(cl, map[string]any{"rootUri": "file://" + dir, "capabilities": map[string]any{}}); res.Error != nil || shown == "" {
		t.Fatalf("initialize: %+v, shown %q", res.Error, shown)
	}
	notify(cl, "initialized", map[string]any{})
	uri := "file://" + filepath.Join(dir, "a.php")
	cl.open(uri, "<?php\n$x = 1;;\n")
	if err := os.WriteFile(rules, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	notify(cl, "workspace/didChangeWatchedFiles", map[string]any{"changes": []any{map[string]any{"uri": "file://" + rules, "type": 2}}})
	cl.diagsN(uri, 1)
}

// notify sends a notification to the server.
func notify(cl *client, method string, params any) {
	cl.t.Helper()
	b, _ := json.Marshal(params)
	if err := cl.c.write(&message{Method: method, Params: b}); err != nil {
		cl.t.Fatal(err)
	}
}

// openVersion opens a document at a version.
func openVersion(cl *client, uri string, version int, text string) {
	cl.t.Helper()
	notify(cl, "textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "php", "version": version, "text": text}})
}
