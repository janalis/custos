//go:build windows

package safeio

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A directory of the user's profile is private, also when an elevated
// process made the administrators its owner; one everybody may read is not.
func TestPrivateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "storage")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !PrivateDirectory(dir, st) {
		t.Error("private directory rejected")
	}
	if out, err := exec.Command("icacls", dir, "/grant", "*S-1-1-0:(R)").CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v %s", err, out)
	}
	if PrivateDirectory(dir, st) {
		t.Error("directory readable by everybody accepted")
	}
}
