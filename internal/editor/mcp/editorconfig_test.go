package mcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/rules/formatting"
)

// A buffer checkpoint checked without its snapshot (dropped) follows the
// .editorconfig files above the buffer: unchanged, it holds; edited, it is
// stale.
func TestBufferCheckpointFollowsItsEditorConfigWithoutASnapshot(t *testing.T) {
	root := t.TempDir()
	storage := t.TempDir()
	if err := os.Chmod(storage, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"custos.json":         `{"rules": {"Formatting": {"enabled": true}}}`,
		".editorconfig":       "root = true\n[*]\nindent_size = 4\n",
		"src/a.php":           "<?php\n",
		"tests/.editorconfig": "[*]\nindent_size = 2\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, name), text)
	}
	s, err := New(Options{Default: "default", Storage: storage, Workspaces: []Workspace{{ID: "default", Root: root, Readers: []string{"local"}, Writers: []string{"local"}}}}, []analysis.Rule{formatting.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.WithValue(context.WithValue(context.Background(), identityKey{}, "local"), writeScopeKey{}, true)
	buffer := "<?php\n"
	cp := invoke(ctx, t, s, "analyze", Input{Buffer: &buffer, Path: "tests/FooTest.php", Paths: []string{"src"}})["checkpointId"].(string)
	delete(s.snapshots, cp)
	invoke(ctx, t, s, "findings", Input{CheckpointID: cp})
	writeFile(t, filepath.Join(root, "tests/.editorconfig"), "[*]\nindent_size = 8\n")
	if _, err := s.call(ctx, "findings", Input{CheckpointID: cp}); err == nil || !strings.Contains(err.Error(), "(tests/.editorconfig)") {
		t.Fatal(err)
	}
}
