package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/catalogue"
)

// TestCheckpointListsIncompleteAnalysis: a checkpoint is incomplete, with
// the places listed, wherever the CLI's report says the analysis is.
func TestCheckpointListsIncompleteAnalysis(t *testing.T) {
	root, storage := t.TempDir(), t.TempDir()
	if err := os.Chmod(storage, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "custos.json"), `{"php":"8.2"}`)
	src := "<?php\nfunction f($name, $x) { eval($x); return $name($x); }\n"
	for _, name := range []string{"a.php", "b.php"} {
		writeFile(t, filepath.Join(root, name), src)
	}
	s, err := New(Options{Default: "default", Storage: storage, Workspaces: []Workspace{{ID: "default", Root: root, Readers: []string{"local"}, Writers: []string{"local"}}}}, catalogue.All())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	_, ctx, _ := fixture(t)
	out := invoke(ctx, t, s, "analyze", Input{})
	issues, _ := out["incomplete"].([]diagnostic.AnalysisLocation)
	if out["complete"] != false || len(issues) == 0 || issues[0].Path != "a.php" || issues[0].Reason != "dynamic-code" || out["incompleteTotal"] != len(issues) {
		t.Fatal(out)
	}
	defer func(n int) { maxIncomplete = n }(maxIncomplete)
	maxIncomplete = 1
	if out := invoke(ctx, t, s, "analyze", Input{}); len(out["incomplete"].([]diagnostic.AnalysisLocation)) != 1 || out["incompleteTotal"].(int) < 2 {
		t.Fatal(out)
	}
}
