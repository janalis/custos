package lsp

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"
	"github.com/janalis/custos/internal/testing/testbudget"
)

// A file deleted during an index build, then created again while a new
// configuration restarts it: the changes apply in the order they came,
// whenever they come, and the file stays indexed.
func TestConfigureKeepsTheOrderOfFileChanges(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json": "{}",
		"custos.json":   `{"paths":["src"]}`,
		"src/a.php":     "<?php class A {}\n",
	})
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	a := filepath.Join(root, "src", "a.php")
	if !s.beginIndexing() { // a build in progress: changes held
		t.Fatal("index not requested")
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	s.watchedFilesChanged([]fileChange{{URI: "file://" + a, Type: 3}})
	old := configured
	t.Cleanup(func() { configured = old })
	configured = func() {
		configured = func() {}
		writeTree(t, root, map[string]string{"src/a.php": "<?php class Again {}\n"})
		s.watchedFilesChanged([]fileChange{{URI: "file://" + a, Type: 1}})
	}
	if err := s.configure(); err != nil {
		t.Fatal(err)
	}
	waitBuilt(t, s)
	s.mu.Lock()
	ix := s.index
	s.mu.Unlock()
	if ix == nil || ix.Symbols(a) == nil {
		t.Fatal("a file created again after its deletion dropped from the index")
	}
}

// waitBuilt waits for the index build to end and its held changes to be
// replayed (under diskMu), and the file event worker to be idle.
func waitBuilt(t testing.TB, s *Server) {
	t.Helper()
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy := s.indexing
		s.mu.Unlock()
		if !busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the build never ended")
		}
		time.Sleep(time.Millisecond)
	}
	func() { // waits for the replay
		s.diskMu.Lock()
		defer s.diskMu.Unlock()
	}()
	waitFileChanges(t, s)
}

// A panic between the configuration installed and its index build begun
// leaves no build owed: it begins all the same, and file changes are
// applied after it.
func TestConfigurePanickingBeginsTheBuild(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json": "{}",
		"custos.json":   `{"paths":["src"]}`,
		"src/a.php":     "<?php class A {}\n",
	})
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() { // in progress: the configuration restarts it
		t.Fatal("index not requested")
	}
	old := configured
	t.Cleanup(func() { configured = old })
	configured = func() { panic("between") }
	func() {
		defer func() { _ = recover() }()
		_ = s.configure()
	}()
	configured = old
	waitBuilt(t, s)
	b := filepath.Join(root, "src", "b.php")
	writeTree(t, root, map[string]string{"src/b.php": "<?php class B {}\n"})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + b, Type: 1}})
	s.mu.Lock()
	ix := s.index
	s.mu.Unlock()
	if ix == nil || ix.Symbols(b) == nil {
		t.Fatal("file changes held after a configuration that panicked")
	}
}
