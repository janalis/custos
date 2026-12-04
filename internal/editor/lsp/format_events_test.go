package lsp

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/janalis/custos/internal/format"
	"github.com/janalis/custos/internal/inspection/rules/formatting"
)

// How the server follows format settings across file events and reopens.

// engineIndent returns the indent size the analysis engine gives path (the
// settings the Formatting rule reads), -1 when the file is not formatted.
func engineIndent(t *testing.T, s *Server, path string) int {
	t.Helper()
	s.mu.Lock()
	e := s.engine
	s.mu.Unlock()
	v, ok := e.Config().Format(path)
	if !ok {
		return -1
	}
	return v.(*format.Settings).IndentSize
}

func openDoc(s *Server, path string) string {
	uri := "file://" + path
	s.open(didOpenParams{TextDocument: textDocumentItem{URI: uri, LanguageID: "php", Version: 1, Text: "<?php\n"}})
	return uri
}

func currentCfg(s *Server) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// A folder holding an .editorconfig deleted as one event: the settings of
// the documents under it drop it, as a delete of the file itself does.
func TestDeletedFolderDropsItsEditorConfig(t *testing.T) {
	for _, tc := range []struct{ name, event string }{
		{"file event (control)", "styled/.editorconfig"},
		{"folder event", "styled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, map[string]string{
				"composer.json":        "{}",
				".editorconfig":        "root = true\n",
				"styled/.editorconfig": "[*.php]\nindent_size = 2\n",
				"styled/a.php":         "<?php\n",
			})
			s := whiteBox(t, root, io.Discard, formatting.New())
			doc := filepath.Join(root, "styled", "a.php")
			openDoc(s, doc)
			if got := engineIndent(t, s, doc); got != 2 {
				t.Fatalf("before: indent %d, want 2", got)
			}
			if tc.event == "styled" {
				if err := os.RemoveAll(filepath.Join(root, "styled")); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(filepath.Join(root, "styled", ".editorconfig")); err != nil {
				t.Fatal(err)
			}
			s.queueFileChanges([]fileChange{{URI: "file://" + filepath.Join(root, tc.event), Type: 3}})
			waitFileChanges(t, s)
			if got := engineIndent(t, s, doc); got != 4 {
				t.Fatalf("after deleting %s: indent %d, want 4 (the deleted .editorconfig still applies)", tc.event, got)
			}
		})
	}
}

// An .editorconfig changed while its document is closed: reopened, the
// document takes the new settings, in the project paths or not.
func TestReopenTakesEditorConfigChangedWhileClosed(t *testing.T) {
	for _, tc := range []struct{ name, dir string }{
		{"in project paths", "src"},
		{"outside project paths", "tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, map[string]string{
				"composer.json":           "{}",
				"custos.json":             `{"paths":["src"]}`,
				".editorconfig":           "root = true\n",
				"src/x.php":               "<?php\n",
				tc.dir + "/.editorconfig": "[*.php]\nindent_size = 2\n",
				tc.dir + "/a.php":         "<?php\n",
			})
			s := whiteBox(t, root, io.Discard, formatting.New())
			doc := filepath.Join(root, tc.dir, "a.php")
			uri := openDoc(s, doc)
			if got := engineIndent(t, s, doc); got != 2 {
				t.Fatalf("before: indent %d, want 2", got)
			}
			s.close(uri)
			waitFileChanges(t, s)
			ec := filepath.Join(root, tc.dir, ".editorconfig")
			if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
			waitFileChanges(t, s)
			uri = openDoc(s, doc)
			if got := engineIndent(t, s, doc); got != 3 {
				t.Fatalf("reopened: indent %d, want 3 (stale settings)", got)
			}
			// Configured again, the settings are fresh: another open keeps it.
			configured := currentCfg(s)
			s.close(uri)
			waitFileChanges(t, s)
			openDoc(s, doc)
			if currentCfg(s) != configured {
				t.Error("a document opened again reconfigured with nothing changed")
			}
		})
	}
}

// With format.editorconfig false, an .editorconfig change neither
// reconfigures nor analyzes again.
func TestEditorConfigDisabledIgnoresItsChanges(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json": "{}",
		"custos.json":   `{"format":{"editorconfig":false}}`,
		".editorconfig": "root = true\n",
	})
	s := whiteBox(t, root, io.Discard, formatting.New())
	doc := filepath.Join(root, "a.php")
	openDoc(s, doc)
	before := currentCfg(s)
	slot := acquireSlot
	t.Cleanup(func() { acquireSlot = slot })
	var analyses atomic.Int32
	acquireSlot = func(s *Server) { analyses.Add(1); slot(s) }
	ec := filepath.Join(root, ".editorconfig")
	if err := os.WriteFile(ec, []byte("root = true\n[*.php]\nindent_size = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	reconfigured := currentCfg(s) != before
	if reconfigured || analyses.Load() != 0 {
		t.Fatalf("editorconfig disabled: reconfigured %v, %d analyses (want false, 0)", reconfigured, analyses.Load())
	}
}

// A document opened below an .editorconfig changed unread, with the
// configuration broken meanwhile: the error is logged and the document
// analyzed with the configuration in use.
func TestReopenWithStaleEditorConfigAndBrokenConfiguration(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":       "{}",
		"custos.json":         `{"paths":["src"]}`,
		"src/x.php":           "<?php\n",
		"tests/.editorconfig": "[*.php]\nindent_size = 2\n",
		"tests/a.php":         "<?php\n",
	})
	var log bytes.Buffer // conn writes lock
	s := whiteBox(t, root, &log, formatting.New())
	ec := filepath.Join(root, "tests", ".editorconfig")
	if err := os.WriteFile(ec, []byte("[*.php]\nindent_size = 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.queueFileChanges([]fileChange{{URI: "file://" + ec, Type: 2}})
	waitFileChanges(t, s)
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := currentCfg(s)
	doc := filepath.Join(root, "tests", "a.php")
	uri := openDoc(s, doc)
	if !strings.Contains(log.String(), "configuration:") {
		t.Errorf("the configuration error was not logged: %q", log.String())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg != before || s.docs[uri].analyzed != 1 {
		t.Errorf("configuration replaced %v, analyzed version %d", s.cfg != before, s.docs[uri].analyzed)
	}
}
