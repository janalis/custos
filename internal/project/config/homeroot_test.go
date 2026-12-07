package config

import (
	"os"
	"path/filepath"
	"testing"
)

// A composer.json in the home folder, or above it, makes no project root
// for a search starting below it; one starting there finds it.
func TestRootSearchStopsBelowTheHomeFolder(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	proj := filepath.Join(home, "proj", "src")
	marked := filepath.Join(home, "marked", "src")
	for _, dir := range []string{proj, marked} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{filepath.Join(base, FileName), filepath.Join(home, "composer.json"), filepath.Join(home, "marked", "composer.json")} {
		if err := os.WriteFile(f, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for start, want := range map[string]string{proj: proj, marked: filepath.Dir(marked), home: home} {
		if got, err := findRoot(start); err != nil || got != want {
			t.Errorf("from %s: root %s, %v; want %s", start, got, err, want)
		}
	}
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if got, _ := findRoot(proj); got != home {
		t.Errorf("no home folder: root %s, want %s", got, home)
	}
	// No home folder, no marker: up to the filesystem root, then the start.
	bare := t.TempDir()
	if got, _ := findRoot(bare); got != bare {
		t.Errorf("no marker: root %s, want %s", got, bare)
	}
}
