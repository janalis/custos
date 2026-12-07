package project

import (
	"os"
	"path/filepath"
	"testing"
)

// The editor's project paths take no root from a composer.json in the
// home folder either.
func TestProjectRootsIgnoreTheHomeFolder(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")
	ws := filepath.Join(home, "ws")
	if err := os.MkdirAll(filepath.Join(ws, "src"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "composer.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	r := NewProjectRoots(func(name string) bool { _, err := os.Stat(name); return err == nil }, ws)
	if got := r.Path(filepath.Join(ws, "src", "a.php")); got != "src/a.php" {
		t.Errorf("path %q", got)
	}
}
