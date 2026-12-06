package lsp

import (
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/janalis/custos/internal/testing/testbudget"
)

// A rule reading the project index enabled in custos.json, none needed
// before: the index is built.
func TestEnablingAnIndexRuleBuildsTheIndex(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": false}}}`})
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if s.needsIndex() {
		t.Fatal("the rule disabled, an index needed: not the case tested")
	}
	writeTree(t, dir, map[string]string{"custos.json": `{"rules": {"UnnecessarySemicolon": {"enabled": true}}}`})
	s.watchedFilesChanged([]fileChange{{URI: "file://" + filepath.Join(dir, "custos.json"), Type: 2}})
	deadline := time.Now().Add(testbudget.Of(5 * time.Second))
	for {
		s.mu.Lock()
		busy, ix, starts := s.indexing, s.index, s.indexStarts
		s.mu.Unlock()
		if !busy && ix != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d builds begun, index %v: none built", starts, ix != nil)
		}
		time.Sleep(time.Millisecond)
	}
}
