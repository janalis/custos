//go:build unix

package project

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// An installed.json that is no regular file (a FIFO no one writes to)
// stamps as unreadable, without blocking: a read of it would never end.
func TestInstalledStampOfAFIFO(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "vendor", "composer"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "vendor", "composer", "installed.json"), 0o644); err != nil {
		t.Skip(err)
	}
	done := make(chan string, 1)
	go func() { done <- InstalledStamp(root) }()
	select {
	case stamp := <-done:
		if stamp != "" {
			t.Fatal("a FIFO stamped as a file")
		}
	case <-time.After(testbudget.Of(5 * time.Second)):
		t.Fatal("stamping a FIFO blocked")
	}
}
