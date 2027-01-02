package safeio

import (
	"os"
	"path/filepath"
	"testing"
)

// A name need not be UTF-8 on Linux.
func TestReplaceFileOfAnyName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "caf\xe9.php")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceFile(path, []byte("old"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "new" {
		t.Fatal(string(b), err)
	}
}
