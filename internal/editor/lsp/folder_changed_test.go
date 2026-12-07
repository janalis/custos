package lsp

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/janalis/custos/internal/inspection/rules/abstractclassinstantiation"
)

// A folder replaced, which a watcher may report as one change of the
// folder: the files gone from it leave the index, those new come in.
func TestFolderReportedChangedFollowsItsFiles(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"composer.json":    "{}",
		"custos.json":      `{"paths":["src"]}`,
		"src/sub/old.php":  "<?php class Old {}\n",
		"src/sub/kept.php": "<?php class Kept {}\n",
		"src/other.php":    "<?php\n",
	})
	s := whiteBox(t, root, io.Discard, abstractclassinstantiation.New())
	if !s.beginIndexing() {
		t.Fatal("index not requested")
	}
	s.buildIndex()
	waitFileChanges(t, s)
	sub := filepath.Join(root, "src", "sub")
	if err := os.RemoveAll(sub); err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, map[string]string{"src/sub/new.php": "<?php class Fresh {}\n", "src/sub/kept.php": "<?php class Kept {}\n"})
	s.queueFileChanges([]fileChange{{URI: "file://" + sub, Type: 2}})
	waitFileChanges(t, s)
	s.mu.Lock()
	ix := s.index
	s.mu.Unlock()
	if ix.Symbols(filepath.Join(sub, "old.php")) != nil {
		t.Error("a file gone from the folder still indexed")
	}
	if ix.Symbols(filepath.Join(sub, "new.php")) == nil {
		t.Error("a file new in the folder not indexed")
	}
	if ix.Symbols(filepath.Join(sub, "kept.php")) == nil {
		t.Error("a file kept in the folder dropped")
	}
}
