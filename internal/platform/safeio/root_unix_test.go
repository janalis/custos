//go:build !windows

package safeio

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// A FIFO is refused, not waited for, even one swapped in just before the
// file is opened.
func TestReadFileRefusesFIFO(t *testing.T) {
	refused := func(path string) {
		t.Helper()
		done := make(chan error, 1)
		go func() { _, err := ReadFile(path, 100); done <- err }()
		select {
		case err := <-done:
			if !errors.Is(err, ErrNotRegular) {
				t.Fatalf("%s: %v", path, err)
			}
		case <-time.After(testbudget.Of(5 * time.Second)):
			t.Fatalf("%s: reading a FIFO blocked", path)
		}
	}
	dir := t.TempDir()
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o644); err != nil {
		t.Fatal(err)
	}
	refused(fifo)
	regular := filepath.Join(dir, "regular")
	if err := os.WriteFile(regular, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	beforeOpen = func(path string) {
		_ = os.Remove(path)
		_ = syscall.Mkfifo(path, 0o644)
	}
	t.Cleanup(func() { beforeOpen = nil })
	refused(regular)
}

func TestRootFIFOAndPrivacy(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !PrivateDirectory(dir, st) {
		t.Fatal("private directory rejected")
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	st, err = os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if PrivateDirectory(dir, st) {
		t.Fatal("public directory accepted")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRootFile(root, "pipe", 100); err == nil {
		t.Fatal("FIFO accepted")
	}
	if err := root.WriteFile("regular", []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	beforeRootOpen = func(root *os.Root, name string) {
		_ = root.Remove(name)
		if err := syscall.Mkfifo(filepath.Join(dir, name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { beforeRootOpen = nil })
	if _, err := ReadRootFile(root, "regular", 100); err == nil {
		t.Fatal("swapped FIFO accepted")
	}
}

// TestSwappedPath swaps the path between the check and the open, as a
// concurrent writer could: a vanished file fails the open; a directory fails
// the descriptor re-check, as a FIFO does (TestReadFileRefusesFIFO).
func TestSwappedPath(t *testing.T) {
	defer func() { beforeOpen = nil }()
	dir := t.TempDir()
	p := filepath.Join(dir, "f")
	write := func() {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write()
	beforeOpen = func(path string) { os.Remove(path) }
	if _, err := ReadFile(p, 10); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("vanished: %v", err)
	}
	write()
	beforeOpen = func(path string) {
		_ = os.Remove(path)
		_ = os.Mkdir(path, 0o755)
	}
	if _, err := ReadFile(p, 10); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("swapped for a directory: %v", err)
	}
}
