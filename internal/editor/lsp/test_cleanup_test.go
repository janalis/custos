package lsp

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/janalis/custos/internal/inspection/rules/repeatedunicodeprefixscan"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/complexity"
	"github.com/janalis/custos/internal/semantic/index"
)

// A server a test leaves behind does no more work once the test ends: an
// update pending on a timer would read the seams a later test swaps (a
// data race under -race).
func TestServerQuietAfterItsTest(t *testing.T) {
	defer func(d time.Duration) { FlowDelay = d }(FlowDelay)
	FlowDelay = 20 * time.Millisecond
	builds := 0
	t.Run("leaves an update pending", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte(`{"php":"8.4","rules":{"RepeatedUnicodePrefixScan":{"enabled":true}}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		s := whiteBox(t, root, io.Discard, repeatedunicodeprefixscan.New())
		if !s.beginIndexing() {
			t.Fatal("index not requested")
		}
		s.buildIndex()
		s.open(didOpenParams{TextDocument: textDocumentItem{URI: "file://" + filepath.Join(root, "a.php"), LanguageID: "php", Version: 1, Text: "<?php function a(){}"}})
	})
	t.Run("swaps a seam", func(t *testing.T) {
		original := buildScanCosts
		t.Cleanup(func() { buildScanCosts = original })
		buildScanCosts = func(prev *complexity.ScanSnapshot, scope, exclude []string, sources map[string][]byte, opt syntax.Options, ix *index.Index, php phpversion.Version) *complexity.ScanSnapshot {
			builds++
			return original(prev, scope, exclude, sources, opt, ix, php)
		}
		time.Sleep(10 * FlowDelay)
	})
	if builds != 0 {
		t.Fatalf("a server of an ended test built %d views", builds)
	}
}
